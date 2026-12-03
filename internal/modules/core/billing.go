package core

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"clickcore-api/internal/platform/middleware"
	"clickcore-api/internal/platform/tenant"
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type Plan struct {
	ID           uint64          `gorm:"primaryKey" json:"id"`
	Code         string          `gorm:"size:50;uniqueIndex;not null" json:"code"`
	Name         string          `gorm:"size:120;not null" json:"name"`
	Product      string          `gorm:"size:30;not null" json:"product"`
	PriceIDR     int64           `gorm:"column:price_idr;not null" json:"price_idr"`
	BillingCycle string          `gorm:"size:20;not null" json:"billing_cycle"`
	LimitsJSON   json.RawMessage `gorm:"type:jsonb;default:'{}'" json:"limits_json"`
	IsActive     bool            `gorm:"default:true" json:"is_active"`
	CreatedAt    time.Time       `json:"created_at"`
}

type Subscription struct {
	ID                 uint64     `gorm:"primaryKey" json:"id"`
	TenantID           uint64     `gorm:"index;not null" json:"tenant_id"`
	PlanID             uint64     `gorm:"not null" json:"plan_id"`
	Plan               *Plan      `gorm:"foreignKey:PlanID" json:"plan,omitempty"`
	Status             string     `gorm:"size:20;default:'trial'" json:"status"`
	TrialEndsAt        *time.Time `json:"trial_ends_at,omitempty"`
	CurrentPeriodStart *time.Time `json:"current_period_start,omitempty"`
	CurrentPeriodEnd   *time.Time `json:"current_period_end,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type Invoice struct {
	ID              uint64     `gorm:"primaryKey" json:"id"`
	InvoiceNumber   string     `gorm:"size:60;uniqueIndex;not null" json:"invoice_number"`
	TenantID        uint64     `gorm:"index;not null" json:"tenant_id"`
	Tenant          *Tenant    `gorm:"foreignKey:TenantID" json:"tenant,omitempty"`
	SubscriptionID  *uint64    `json:"subscription_id,omitempty"`
	PlanID          uint64     `gorm:"not null" json:"plan_id"`
	Plan            *Plan      `gorm:"foreignKey:PlanID" json:"plan,omitempty"`
	AmountIDR       int64      `gorm:"column:amount_idr;not null" json:"amount_idr"`
	Status          string     `gorm:"size:30;default:'unpaid'" json:"status"`
	PaymentProvider string     `gorm:"size:40;default:'manual_transfer'" json:"payment_provider"`
	SenderBankOwner string     `gorm:"size:255" json:"sender_bank_owner"`
	PaymentProofURL string     `gorm:"type:text" json:"payment_proof_url"`
	PaidAt          *time.Time `json:"paid_at,omitempty"`
	VerifiedBy      *uint64    `json:"verified_by,omitempty"`
	Notes           string     `gorm:"type:text" json:"notes"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// PaymentProvider abstracts manual bank transfer now and Midtrans/Xendit in Fase 8.
type PaymentProvider interface {
	Name() string
	PrepareInvoice(inv *Invoice) error
}

type ManualTransferProvider struct{}

func (ManualTransferProvider) Name() string { return "manual_transfer" }
func (ManualTransferProvider) PrepareInvoice(inv *Invoice) error {
	inv.PaymentProvider = "manual_transfer"
	inv.Status = "unpaid"
	return nil
}

type BillingHandler struct {
	db       *gorm.DB
	coreSvc  *Service
	coreH    *Handler
	provider PaymentProvider
}

func NewBillingHandler(db *gorm.DB, coreSvc *Service, coreH *Handler) *BillingHandler {
	return &BillingHandler{
		db:       db,
		coreSvc:  coreSvc,
		coreH:    coreH,
		provider: ManualTransferProvider{},
	}
}

func (h *BillingHandler) PublicListPlans(c *fiber.Ctx) error {
	var plans []Plan
	if err := h.db.WithContext(c.UserContext()).Where("is_active = true").Order("price_idr ASC").Find(&plans).Error; err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, plans)
}

// PublicSignup creates a new tenant with a 14-day trial and auto-logs in the initial admin.
func (h *BillingHandler) PublicSignup(c *fiber.Ctx) error {
	var req struct {
		Type          string `json:"type"` // club | organizer
		Name          string `json:"name"`
		Slug          string `json:"slug"`
		City          string `json:"city"`
		Province      string `json:"province"`
		PlanCode      string `json:"plan_code"`
		AdminName     string `json:"admin_name"`
		AdminEmail    string `json:"admin_email"`
		AdminPassword string `json:"admin_password"`
	}
	if err := c.BodyParser(&req); err != nil || req.Name == "" || req.Slug == "" || req.AdminEmail == "" || req.AdminPassword == "" {
		return response.Error(c, fiber.StatusBadRequest, "name, slug, admin_email, and admin_password are required")
	}
	if req.Type == "" {
		req.Type = "club"
	}

	var plan Plan
	if req.PlanCode != "" {
		_ = h.db.WithContext(c.UserContext()).Where("code = ? AND is_active = true", req.PlanCode).First(&plan).Error
	}
	if plan.ID == 0 {
		_ = h.db.WithContext(c.UserContext()).Where("product = ? AND is_active = true", req.Type).Order("price_idr ASC").First(&plan).Error
	}

	t, err := h.coreSvc.CreateTenant(c.UserContext(), CreateTenantRequest{
		Type:          req.Type,
		Slug:          req.Slug,
		Name:          req.Name,
		City:          req.City,
		Province:      req.Province,
		Status:        "trial",
		Products:      []string{req.Type},
		AdminName:     req.AdminName,
		AdminEmail:    req.AdminEmail,
		AdminPassword: req.AdminPassword,
	})
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}

	trialEnd := time.Now().UTC().Add(14 * 24 * time.Hour)
	if plan.ID > 0 {
		h.db.WithContext(c.UserContext()).Create(&Subscription{
			TenantID:    t.ID,
			PlanID:      plan.ID,
			Status:      "trial",
			TrialEndsAt: &trialEnd,
		})
		h.db.WithContext(c.UserContext()).Table("tenant_entitlements").
			Where("tenant_id = ? AND product = ?", t.ID, plan.Product).
			Update("expires_at", trialEnd)
	}

	authRes, rawRefresh, err := h.coreSvc.Login(c.UserContext(), LoginRequest{
		Identifier: req.AdminEmail,
		Password:   req.AdminPassword,
		TenantID:   t.ID,
	})
	if err == nil {
		h.coreH.setAuthCookies(c, authRes.AccessToken, rawRefresh)
		return response.Created(c, authRes, "tenant trial created (14 days)")
	}
	return response.Created(c, fiber.Map{"tenant": t, "trial_ends_at": trialEnd}, "tenant trial created")
}

// GetTenantBilling returns current subscription & invoices for the active tenant.
func (h *BillingHandler) GetTenantBilling(c *fiber.Ctx) error {
	ctx := c.UserContext()
	info, _ := tenant.FromContext(ctx)

	var sub Subscription
	h.db.WithContext(ctx).Preload("Plan").Where("tenant_id = ?", info.ID).Order("id DESC").First(&sub)

	var invoices []Invoice
	h.db.WithContext(ctx).Preload("Plan").Where("tenant_id = ?", info.ID).Order("id DESC").Find(&invoices)

	return response.OK(c, fiber.Map{
		"subscription": sub,
		"invoices":     invoices,
	})
}

// CreateUpgradeInvoice creates an unpaid invoice for a chosen plan.
func (h *BillingHandler) CreateUpgradeInvoice(c *fiber.Ctx) error {
	ctx := c.UserContext()
	info, _ := tenant.FromContext(ctx)
	var req struct {
		PlanCode string `json:"plan_code"`
	}
	if err := c.BodyParser(&req); err != nil || req.PlanCode == "" {
		return response.Error(c, fiber.StatusBadRequest, "plan_code is required")
	}
	var plan Plan
	if err := h.db.WithContext(ctx).Where("code = ? AND is_active = true", req.PlanCode).First(&plan).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "plan not found")
	}

	inv := Invoice{
		InvoiceNumber: fmt.Sprintf("INV-CC-%s-%04d", time.Now().Format("20060102"), rand.Intn(9000)+1000),
		TenantID:      info.ID,
		PlanID:        plan.ID,
		AmountIDR:     plan.PriceIDR,
	}
	if err := h.provider.PrepareInvoice(&inv); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	if err := h.db.WithContext(ctx).Create(&inv).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.Created(c, inv, "invoice created")
}

// SubmitManualProof lets a tenant submit manual transfer proof for an unpaid invoice.
func (h *BillingHandler) SubmitManualProof(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid invoice id")
	}
	ctx := c.UserContext()
	info, _ := tenant.FromContext(ctx)
	var req struct {
		SenderBankOwner string `json:"sender_bank_owner"`
		PaymentProofURL string `json:"payment_proof_url"`
	}
	if err := c.BodyParser(&req); err != nil || req.SenderBankOwner == "" {
		return response.Error(c, fiber.StatusBadRequest, "sender_bank_owner is required")
	}

	var inv Invoice
	if err := h.db.WithContext(ctx).Where("id = ? AND tenant_id = ?", id, info.ID).First(&inv).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "invoice not found")
	}
	inv.SenderBankOwner = req.SenderBankOwner
	inv.PaymentProofURL = req.PaymentProofURL
	inv.Status = "pending_verification"
	if err := h.db.WithContext(ctx).Save(&inv).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, inv, "payment proof submitted for Console verification")
}

// --- Console Billing Endpoints (Platform Admin) ---

func (h *BillingHandler) ConsoleListInvoices(c *fiber.Ctx) error {
	q := h.db.WithContext(c.UserContext()).Preload("Tenant").Preload("Plan")
	if st := c.Query("status"); st != "" {
		q = q.Where("status = ?", st)
	}
	var list []Invoice
	if err := q.Order("id DESC").Find(&list).Error; err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list)
}

func (h *BillingHandler) ConsoleApproveInvoice(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid invoice id")
	}
	claims := middleware.GetClaims(c)
	ctx := c.UserContext()

	var inv Invoice
	err = h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Preload("Plan").First(&inv, id).Error; err != nil {
			return err
		}
		now := time.Now().UTC()
		inv.Status = "paid"
		inv.PaidAt = &now
		if claims != nil {
			inv.VerifiedBy = &claims.UserID
		}
		if err := tx.Save(&inv).Error; err != nil {
			return err
		}

		// Extend subscription & entitlement
		days := 30
		if inv.Plan != nil && inv.Plan.BillingCycle == "yearly" {
			days = 365
		}
		periodEnd := now.Add(time.Duration(days) * 24 * time.Hour)

		var sub Subscription
		if err := tx.Where("tenant_id = ?", inv.TenantID).Order("id DESC").First(&sub).Error; err == nil {
			sub.PlanID = inv.PlanID
			sub.Status = "active"
			sub.CurrentPeriodStart = &now
			sub.CurrentPeriodEnd = &periodEnd
			tx.Save(&sub)
		} else {
			tx.Create(&Subscription{
				TenantID:           inv.TenantID,
				PlanID:             inv.PlanID,
				Status:             "active",
				CurrentPeriodStart: &now,
				CurrentPeriodEnd:   &periodEnd,
			})
		}

		tx.Table("tenants").Where("id = ?", inv.TenantID).Update("status", "active")
		if inv.Plan != nil {
			tx.Exec(`
				INSERT INTO tenant_entitlements (tenant_id, product, expires_at)
				VALUES (?, ?, ?)
				ON CONFLICT (tenant_id, product) DO UPDATE SET expires_at = EXCLUDED.expires_at, updated_at = NOW()
			`, inv.TenantID, inv.Plan.Product, periodEnd)
		}
		return nil
	})
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, inv, "invoice approved & tenant activated")
}

func (h *BillingHandler) ConsoleRejectInvoice(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid invoice id")
	}
	var body struct {
		Notes string `json:"notes"`
	}
	_ = c.BodyParser(&body)
	var inv Invoice
	if err := h.db.WithContext(c.UserContext()).First(&inv, id).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "invoice not found")
	}
	inv.Status = "rejected"
	inv.Notes = strings.TrimSpace(body.Notes)
	if err := h.db.WithContext(c.UserContext()).Save(&inv).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, inv, "invoice rejected")
}

// CheckTenantMemberLimit verifies whether the tenant has reached its plan's max_members limit.
func CheckTenantMemberLimit(ctx context.Context, db *gorm.DB, tenantID uint64) error {
	var limitsRaw json.RawMessage
	err := db.WithContext(ctx).Raw(`
		SELECT p.limits_json
		FROM subscriptions s
		JOIN plans p ON p.id = s.plan_id
		WHERE s.tenant_id = ? AND s.status IN ('trial', 'active')
		ORDER BY s.id DESC
		LIMIT 1
	`, tenantID).Scan(&limitsRaw).Error
	if err != nil || len(limitsRaw) == 0 {
		return nil
	}
	var limits struct {
		MaxMembers int64 `json:"max_members"`
	}
	if err := json.Unmarshal(limitsRaw, &limits); err != nil || limits.MaxMembers <= 0 {
		return nil
	}
	var count int64
	db.WithContext(ctx).Table("club_members").Where("tenant_id = ? AND status = 'active'", tenantID).Count(&count)
	if count >= limits.MaxMembers {
		return fmt.Errorf("batas paket tercapai (%d/%d member). Silakan upgrade ke Club Pro", count, limits.MaxMembers)
	}
	return nil
}
