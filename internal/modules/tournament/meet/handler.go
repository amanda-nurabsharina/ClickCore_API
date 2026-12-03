package meet

import (
	"strconv"
	"strings"
	"time"

	"clickcore-api/internal/platform/middleware"
	"clickcore-api/internal/platform/tenant"
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type Tournament struct {
	ID                    uint64     `gorm:"primaryKey" json:"id"`
	TenantID              uint64     `gorm:"index;not null" json:"tenant_id"`
	Slug                  string     `gorm:"size:160;uniqueIndex;not null" json:"slug"`
	Name                  string     `gorm:"size:255;not null" json:"name"`
	Description           string     `gorm:"type:text" json:"description"`
	Location              string     `gorm:"size:255" json:"location"`
	PoolLength            string     `gorm:"size:20;default:'50M'" json:"pool_length"`
	MaxLanes              int        `gorm:"default:8" json:"max_lanes"`
	RegistrationStartDate *string    `gorm:"type:date" json:"registration_start_date,omitempty"`
	RegistrationEndDate   *string    `gorm:"type:date" json:"registration_end_date,omitempty"`
	EventStartDate        *string    `gorm:"type:date" json:"event_start_date,omitempty"`
	EventEndDate          *string    `gorm:"type:date" json:"event_end_date,omitempty"`
	ApprovalStatus        string     `gorm:"size:30;default:'draft'" json:"approval_status"`
	ApprovalNotes         string     `gorm:"type:text" json:"approval_notes"`
	ApprovedBy            *uint64    `json:"approved_by,omitempty"`
	ApprovedAt            *time.Time `json:"approved_at,omitempty"`
	IsActive              bool       `gorm:"default:true" json:"is_active"`
	IsBukuAcaraLocked     bool       `gorm:"default:false" json:"is_buku_acara_locked"`
	IsBukuAcaraPublished  bool       `gorm:"default:false" json:"is_buku_acara_published"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}

func (Tournament) TableName() string { return "tournaments" }

type Handler struct {
	db *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }

func (h *Handler) List(c *fiber.Ctx) error {
	ctx := c.UserContext()
	var list []Tournament
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Order("id DESC").Find(&list).Error; err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list)
}

func (h *Handler) Save(c *fiber.Ctx) error {
	ctx := c.UserContext()
	info, _ := tenant.FromContext(ctx)
	var req Tournament
	if err := c.BodyParser(&req); err != nil || req.Name == "" || req.Slug == "" {
		return response.Error(c, fiber.StatusBadRequest, "name and slug are required")
	}
	req.Slug = strings.ToLower(strings.TrimSpace(req.Slug))
	req.TenantID = info.ID
	if req.ID == 0 {
		req.ApprovalStatus = "draft"
		if err := h.db.WithContext(ctx).Create(&req).Error; err != nil {
			return response.Error(c, fiber.StatusBadRequest, err.Error())
		}
		return response.Created(c, req)
	}
	var existing Tournament
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).First(&existing, req.ID).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "tournament not found")
	}
	req.ApprovalStatus = existing.ApprovalStatus
	req.ApprovedBy = existing.ApprovedBy
	req.ApprovedAt = existing.ApprovedAt
	req.CreatedAt = existing.CreatedAt
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Save(&req).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, req)
}

func (h *Handler) Submit(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	ctx := c.UserContext()
	var t Tournament
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).First(&t, id).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "tournament not found")
	}
	if t.ApprovalStatus != "draft" && t.ApprovalStatus != "rejected" {
		return response.Error(c, fiber.StatusBadRequest, "only draft or rejected tournaments can be submitted")
	}
	t.ApprovalStatus = "submitted"
	t.ApprovalNotes = ""
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Save(&t).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, t, "tournament submitted for Console approval")
}

func (h *Handler) ToggleLockBukuAcara(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	var body struct {
		Locked bool `json:"locked"`
	}
	_ = c.BodyParser(&body)
	ctx := c.UserContext()
	res := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Model(&Tournament{}).Where("id = ?", id).
		Update("is_buku_acara_locked", body.Locked)
	if res.Error != nil || res.RowsAffected == 0 {
		return response.Error(c, fiber.StatusNotFound, "tournament not found")
	}
	return response.OK(c, fiber.Map{"is_buku_acara_locked": body.Locked})
}

func (h *Handler) TogglePublishBukuAcara(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	var body struct {
		Published bool `json:"published"`
	}
	_ = c.BodyParser(&body)
	ctx := c.UserContext()
	res := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Model(&Tournament{}).Where("id = ?", id).
		Update("is_buku_acara_published", body.Published)
	if res.Error != nil || res.RowsAffected == 0 {
		return response.Error(c, fiber.StatusNotFound, "tournament not found")
	}
	return response.OK(c, fiber.Map{"is_buku_acara_published": body.Published})
}

// --- Console Approval Endpoints (Platform Admin) ---

func (h *Handler) ConsoleListPending(c *fiber.Ctx) error {
	status := c.Query("status", "submitted")
	var list []Tournament
	if err := h.db.WithContext(c.UserContext()).Where("approval_status = ?", status).Order("updated_at ASC").Find(&list).Error; err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list)
}

func (h *Handler) ConsoleApprove(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	claims := middleware.GetClaims(c)
	now := time.Now().UTC()
	var t Tournament
	if err := h.db.WithContext(c.UserContext()).First(&t, id).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "tournament not found")
	}
	t.ApprovalStatus = "published"
	t.ApprovalNotes = ""
	t.ApprovedAt = &now
	if claims != nil {
		t.ApprovedBy = &claims.UserID
	}
	if err := h.db.WithContext(c.UserContext()).Save(&t).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, t, "tournament approved and published to ClickCore Hub")
}

func (h *Handler) ConsoleReject(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	var body struct {
		Notes string `json:"notes"`
	}
	_ = c.BodyParser(&body)
	var t Tournament
	if err := h.db.WithContext(c.UserContext()).First(&t, id).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "tournament not found")
	}
	t.ApprovalStatus = "rejected"
	t.ApprovalNotes = body.Notes
	if err := h.db.WithContext(c.UserContext()).Save(&t).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, t, "tournament rejected")
}

// --- Meet Page CMS (owner_type = 'tournament', displayed on ClickCore Hub) ---

func (h *Handler) GetMeetCMS(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	ctx := c.UserContext()
	var t Tournament
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).First(&t, id).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "tournament not found")
	}
	var site map[string]any
	h.db.WithContext(ctx).Table("cms_sites").Where("owner_type = ? AND owner_id = ?", "tournament", t.ID).Take(&site)
	return response.OK(c, fiber.Map{"tournament": t, "cms": site})
}

func (h *Handler) SaveMeetCMS(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	ctx := c.UserContext()
	var t Tournament
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).First(&t, id).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "tournament not found")
	}
	var body struct {
		AppName           string `json:"app_name"`
		AppTagline        string `json:"app_tagline"`
		LogoURL           string `json:"logo_url"`
		WANumber          string `json:"wa_number"`
		Email             string `json:"email"`
		Address           string `json:"address"`
		FooterDescription string `json:"footer_description"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid body")
	}
	err = h.db.WithContext(ctx).Exec(`
		INSERT INTO cms_sites (owner_type, owner_id, app_name, app_tagline, logo_url, wa_number, email, address, footer_description, updated_at)
		VALUES ('tournament', ?, ?, ?, ?, ?, ?, ?, ?, NOW())
		ON CONFLICT (owner_type, owner_id) DO UPDATE SET
			app_name = EXCLUDED.app_name,
			app_tagline = EXCLUDED.app_tagline,
			logo_url = EXCLUDED.logo_url,
			wa_number = EXCLUDED.wa_number,
			email = EXCLUDED.email,
			address = EXCLUDED.address,
			footer_description = EXCLUDED.footer_description,
			updated_at = NOW()
	`, t.ID, body.AppName, body.AppTagline, body.LogoURL, body.WANumber, body.Email, body.Address, body.FooterDescription).Error
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, body, "meet page CMS saved")
}
