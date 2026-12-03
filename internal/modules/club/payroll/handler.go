package payroll

import (
	"fmt"
	"strconv"
	"time"

	"clickcore-api/internal/modules/club/finance"
	"clickcore-api/internal/platform/middleware"
	"clickcore-api/internal/platform/tenant"
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type CoachPayroll struct {
	ID            uint64     `gorm:"primaryKey" json:"id"`
	TenantID      uint64     `gorm:"index;not null" json:"tenant_id"`
	CoachID       uint64     `gorm:"index;not null" json:"coach_id"`
	PeriodTitle   string     `gorm:"size:100;not null" json:"period_title"`
	StartDate     string     `gorm:"size:20" json:"start_date"`
	EndDate       string     `gorm:"size:20" json:"end_date"`
	TotalHours    float64    `gorm:"default:0" json:"total_hours"`
	HourlyRate    float64    `gorm:"default:0" json:"hourly_rate"`
	BaseSalary    float64    `gorm:"default:0" json:"base_salary"`
	Bonus         float64    `gorm:"default:0" json:"bonus"`
	Deduction     float64    `gorm:"default:0" json:"deduction"`
	TotalAmount   float64    `gorm:"not null" json:"total_amount"`
	Status        string     `gorm:"size:30;default:'DRAFT'" json:"status"`
	PaidAt        *time.Time `json:"paid_at,omitempty"`
	PaymentMethod string     `gorm:"size:50;default:'TRANSFER'" json:"payment_method"`
	Notes         string     `gorm:"type:text" json:"notes"`
	FinanceTxID   *uint64    `json:"finance_tx_id,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

func (CoachPayroll) TableName() string { return "club_coach_payrolls" }

type Handler struct {
	db *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }

func (h *Handler) List(c *fiber.Ctx) error {
	ctx := c.UserContext()
	var list []CoachPayroll
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Order("id DESC").Find(&list).Error; err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list)
}

func (h *Handler) Create(c *fiber.Ctx) error {
	ctx := c.UserContext()
	info, _ := tenant.FromContext(ctx)
	var p CoachPayroll
	if err := c.BodyParser(&p); err != nil || p.CoachID == 0 || p.PeriodTitle == "" {
		return response.Error(c, fiber.StatusBadRequest, "coach_id and period_title are required")
	}
	p.ID = 0
	p.TenantID = info.ID
	p.Status = "DRAFT"
	if p.TotalAmount == 0 {
		p.TotalAmount = p.BaseSalary + (p.TotalHours * p.HourlyRate) + p.Bonus - p.Deduction
	}
	if err := h.db.WithContext(ctx).Create(&p).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.Created(c, p)
}

func (h *Handler) Pay(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	ctx := c.UserContext()
	claims := middleware.GetClaims(c)
	recorder := "Admin"
	if claims != nil {
		recorder = claims.FullName
	}

	var updated CoachPayroll
	err = h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Scopes(tenant.Scope(ctx)).First(&updated, id).Error; err != nil {
			return err
		}
		if updated.Status == "PAID" {
			return fmt.Errorf("payroll already paid")
		}
		now := time.Now().UTC()
		fin := finance.Transaction{
			TenantID:        updated.TenantID,
			TransactionType: "OUT",
			Category:        "Gaji Pelatih",
			Amount:          updated.TotalAmount,
			TransactionDate: now.Format("2006-01-02"),
			Title:           fmt.Sprintf("Payroll Pelatih #%d (%s)", updated.CoachID, updated.PeriodTitle),
			PaymentMethod:   updated.PaymentMethod,
			CoachPayrollID:  &updated.ID,
			RecordedBy:      recorder,
		}
		if err := tx.Create(&fin).Error; err != nil {
			return err
		}
		updated.Status = "PAID"
		updated.PaidAt = &now
		updated.FinanceTxID = &fin.ID
		return tx.Scopes(tenant.Scope(ctx)).Save(&updated).Error
	})
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, updated, "payroll marked as paid & recorded in club finance")
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	ctx := c.UserContext()
	res := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Where("status = ?", "DRAFT").Delete(&CoachPayroll{}, id)
	if res.Error != nil || res.RowsAffected == 0 {
		return response.Error(c, fiber.StatusBadRequest, "payroll not found or already paid")
	}
	return response.OK(c, nil, "payroll deleted")
}
