package member

import (
	"strconv"
	"time"

	"clickcore-api/internal/modules/core"
	"clickcore-api/internal/platform/tenant"
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type ClubMember struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	TenantID     uint64    `gorm:"index;not null" json:"tenant_id"`
	AthleteID    *uint64   `json:"athlete_id,omitempty"`
	UserID       *uint64   `json:"user_id,omitempty"`
	MemberNumber string    `gorm:"size:100;not null" json:"member_number"`
	FullName     string    `gorm:"size:255;not null" json:"full_name"`
	Nickname     string    `gorm:"size:100" json:"nickname"`
	Gender       string    `gorm:"size:20;not null" json:"gender"`
	BirthPlace   string    `gorm:"size:150" json:"birth_place"`
	BirthDate    *string   `gorm:"type:date" json:"birth_date,omitempty"`
	Phone        string    `gorm:"size:50" json:"phone"`
	ParentName   string    `gorm:"size:150" json:"parent_name"`
	ParentPhone  string    `gorm:"size:50" json:"parent_phone"`
	Email        string    `gorm:"size:150" json:"email"`
	Address      string    `gorm:"type:text" json:"address"`
	School       string    `gorm:"size:200" json:"school"`
	JoinDate     *string   `gorm:"type:date" json:"join_date,omitempty"`
	Status       string    `gorm:"size:30;default:'active'" json:"status"`
	PhotoURL     string    `gorm:"type:text" json:"photo_url"`
	DocumentURL  string    `gorm:"type:text" json:"document_url"`
	Notes        string    `gorm:"type:text" json:"notes"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (ClubMember) TableName() string { return "club_members" }

type Handler struct {
	db *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }

func (h *Handler) List(c *fiber.Ctx) error {
	ctx := c.UserContext()
	q := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx))
	if status := c.Query("status"); status != "" {
		q = q.Where("status = ?", status)
	}
	if search := c.Query("q"); search != "" {
		like := "%" + search + "%"
		q = q.Where("full_name ILIKE ? OR member_number ILIKE ?", like, like)
	}
	var list []ClubMember
	if err := q.Order("id DESC").Find(&list).Error; err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list)
}

func (h *Handler) Get(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	ctx := c.UserContext()
	var m ClubMember
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).First(&m, id).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "member not found")
	}
	return response.OK(c, m)
}

func (h *Handler) Create(c *fiber.Ctx) error {
	ctx := c.UserContext()
	info, ok := tenant.FromContext(ctx)
	if !ok {
		return response.Error(c, fiber.StatusForbidden, "missing tenant context")
	}
	var m ClubMember
	if err := c.BodyParser(&m); err != nil || m.FullName == "" || m.MemberNumber == "" {
		return response.Error(c, fiber.StatusBadRequest, "full_name and member_number are required")
	}
	if err := core.CheckTenantMemberLimit(ctx, h.db, info.ID); err != nil {
		return response.Error(c, fiber.StatusForbidden, err.Error())
	}
	m.ID = 0
	m.TenantID = info.ID
	if err := h.db.WithContext(ctx).Create(&m).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.Created(c, m)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	ctx := c.UserContext()
	var existing ClubMember
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).First(&existing, id).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "member not found")
	}
	var req ClubMember
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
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
	res := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Delete(&ClubMember{}, id)
	if res.Error != nil {
		return response.Error(c, fiber.StatusBadRequest, res.Error.Error())
	}
	if res.RowsAffected == 0 {
		return response.Error(c, fiber.StatusNotFound, "member not found")
	}
	return response.OK(c, nil, "member deleted")
}

func (h *Handler) SpeedHistory(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	ctx := c.UserContext()
	var m ClubMember
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).First(&m, id).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "member not found")
	}

	var rows []map[string]any
	h.db.WithContext(ctx).
		Table("time_trial_lanes AS l").
		Select("l.id, l.result_time, l.result_time_ms, l.status, l.rank, h.heat_number, s.title AS session_title, s.date AS session_date, s.pool_length, st.name AS stroke_name, st.distance, st.stroke").
		Joins("JOIN time_trial_heats h ON h.id = l.heat_id").
		Joins("JOIN time_trial_sessions s ON s.id = h.session_id").
		Joins("JOIN time_trial_strokes st ON st.id = h.stroke_id").
		Where("l.tenant_id = ? AND l.member_id = ?", m.TenantID, m.ID).
		Order("s.date DESC, l.id DESC").
		Find(&rows)

	return response.OK(c, rows)
}

func (h *Handler) BulkImport(c *fiber.Ctx) error {
	ctx := c.UserContext()
	info, ok := tenant.FromContext(ctx)
	if !ok {
		return response.Error(c, fiber.StatusForbidden, "missing tenant context")
	}
	var req struct {
		Members []ClubMember `json:"members"`
	}
	if err := c.BodyParser(&req); err != nil || len(req.Members) == 0 {
		return response.Error(c, fiber.StatusBadRequest, "members array is required")
	}

	inserted := 0
	skipped := 0
	for _, m := range req.Members {
		if err := core.CheckTenantMemberLimit(ctx, h.db, info.ID); err != nil {
			return response.Error(c, fiber.StatusForbidden, err.Error())
		}
		if m.FullName == "" || m.MemberNumber == "" {
			skipped++
			continue
		}
		if m.Gender != "PUTRA" && m.Gender != "PUTRI" {
			m.Gender = "PUTRA"
		}
		if m.Status == "" {
			m.Status = "active"
		}
		m.ID = 0
		m.TenantID = info.ID
		var existing int64
		h.db.WithContext(ctx).Model(&ClubMember{}).
			Where("tenant_id = ? AND member_number = ?", info.ID, m.MemberNumber).
			Count(&existing)
		if existing > 0 {
			skipped++
			continue
		}
		if err := h.db.WithContext(ctx).Create(&m).Error; err != nil {
			skipped++
			continue
		}
		inserted++
	}

	return response.OK(c, fiber.Map{
		"inserted": inserted,
		"skipped":  skipped,
	}, "bulk import completed")
}
