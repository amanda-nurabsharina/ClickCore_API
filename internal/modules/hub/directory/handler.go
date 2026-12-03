package directory

import (
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type Handler struct {
	db *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }

func (h *Handler) PublicMeets(c *fiber.Ctx) error {
	ctx := c.UserContext()
	q := h.db.WithContext(ctx).
		Table("tournaments t").
		Select("t.id, t.slug, t.name, t.description, t.location, t.pool_length, t.max_lanes, t.event_start_date, t.event_end_date, t.registration_start_date, t.registration_end_date, ten.name AS organizer_name").
		Joins("JOIN tenants ten ON ten.id = t.tenant_id").
		Where("t.approval_status = ? AND t.is_active = true", "published")
	if s := c.Query("q"); s != "" {
		like := "%" + s + "%"
		q = q.Where("t.name ILIKE ? OR t.location ILIKE ?", like, like)
	}
	var list []map[string]any
	if err := q.Order("t.event_start_date DESC, t.id DESC").Find(&list).Error; err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list)
}

func (h *Handler) PublicClubs(c *fiber.Ctx) error {
	ctx := c.UserContext()
	q := h.db.WithContext(ctx).
		Table("tenants t").
		Select("t.id, t.slug, t.name, t.logo_url, t.province, t.city, d.host AS primary_host").
		Joins("LEFT JOIN tenant_domains d ON d.tenant_id = t.id AND d.is_primary = true").
		Where("t.type = ? AND t.status IN ?", "club", []string{"active", "trial"})
	if s := c.Query("q"); s != "" {
		like := "%" + s + "%"
		q = q.Where("t.name ILIKE ? OR t.city ILIKE ?", like, like)
	}
	var list []map[string]any
	if err := q.Order("t.name ASC").Find(&list).Error; err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list)
}
