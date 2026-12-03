package finance

import (
	"strconv"
	"time"

	"clickcore-api/internal/platform/tenant"
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type Transaction struct {
	ID              uint64    `gorm:"primaryKey" json:"id"`
	TenantID        uint64    `gorm:"index;not null" json:"tenant_id"`
	TransactionType string    `gorm:"size:10;not null" json:"transaction_type"` // IN | OUT
	Category        string    `gorm:"size:100;not null" json:"category"`
	Amount          float64   `gorm:"not null" json:"amount"`
	TransactionDate string    `gorm:"type:date;not null" json:"transaction_date"`
	Title           string    `gorm:"size:255;not null" json:"title"`
	Description     string    `gorm:"type:text" json:"description"`
	PaymentMethod   string    `gorm:"size:50;default:'TRANSFER'" json:"payment_method"`
	ReferenceNumber string    `gorm:"size:100" json:"reference_number"`
	AttachmentURL   string    `gorm:"type:text" json:"attachment_url"`
	CoachPayrollID  *uint64   `json:"coach_payroll_id,omitempty"`
	RecordedBy      string    `gorm:"size:100" json:"recorded_by"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (Transaction) TableName() string { return "club_finance_transactions" }

type Handler struct {
	db *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }

func (h *Handler) Summary(c *fiber.Ctx) error {
	ctx := c.UserContext()
	info, _ := tenant.FromContext(ctx)

	var totalIn, totalOut float64
	h.db.WithContext(ctx).Model(&Transaction{}).
		Where("tenant_id = ? AND transaction_type = ?", info.ID, "IN").
		Select("COALESCE(SUM(amount), 0)").Scan(&totalIn)
	h.db.WithContext(ctx).Model(&Transaction{}).
		Where("tenant_id = ? AND transaction_type = ?", info.ID, "OUT").
		Select("COALESCE(SUM(amount), 0)").Scan(&totalOut)

	return response.OK(c, fiber.Map{
		"total_in":  totalIn,
		"total_out": totalOut,
		"balance":   totalIn - totalOut,
	})
}

func (h *Handler) List(c *fiber.Ctx) error {
	ctx := c.UserContext()
	q := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx))
	if t := c.Query("type"); t != "" {
		q = q.Where("transaction_type = ?", t)
	}
	var list []Transaction
	if err := q.Order("transaction_date DESC, id DESC").Find(&list).Error; err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list)
}

func (h *Handler) Create(c *fiber.Ctx) error {
	ctx := c.UserContext()
	info, _ := tenant.FromContext(ctx)
	var tx Transaction
	if err := c.BodyParser(&tx); err != nil || tx.Title == "" || tx.Amount <= 0 {
		return response.Error(c, fiber.StatusBadRequest, "title and positive amount are required")
	}
	tx.ID = 0
	tx.TenantID = info.ID
	tx.CoachPayrollID = nil
	if err := h.db.WithContext(ctx).Create(&tx).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.Created(c, tx)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	ctx := c.UserContext()
	var existing Transaction
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).First(&existing, id).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "transaction not found")
	}
	if existing.CoachPayrollID != nil {
		return response.Error(c, fiber.StatusForbidden, "transaction linked to coach payroll is locked")
	}
	var req Transaction
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid body")
	}
	req.ID = existing.ID
	req.TenantID = existing.TenantID
	req.CreatedAt = existing.CreatedAt
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Save(&req).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, req)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	ctx := c.UserContext()
	var existing Transaction
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).First(&existing, id).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "transaction not found")
	}
	if existing.CoachPayrollID != nil {
		return response.Error(c, fiber.StatusForbidden, "transaction linked to coach payroll is locked")
	}
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Delete(&existing).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, nil, "transaction deleted")
}
