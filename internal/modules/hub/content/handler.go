package content

import (
	"time"

	"clickcore-api/internal/modules/cms"
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type HubPost struct {
	ID          uint64     `gorm:"primaryKey" json:"id"`
	Slug        string     `gorm:"size:160;uniqueIndex;not null" json:"slug"`
	Title       string     `gorm:"size:255;not null" json:"title"`
	Category    string     `gorm:"size:60;default:'Berita'" json:"category"`
	Summary     string     `gorm:"type:text" json:"summary"`
	Body        string     `gorm:"type:text;not null" json:"body"`
	CoverURL    string     `gorm:"type:text" json:"cover_url"`
	IsPublished bool       `gorm:"default:true" json:"is_published"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (HubPost) TableName() string { return "hub_posts" }

type Handler struct {
	db      *gorm.DB
	cmsRepo *cms.Repository
}

func NewHandler(db *gorm.DB) *Handler {
	return &Handler{db: db, cmsRepo: cms.NewRepository(db)}
}

func (h *Handler) PublicHome(c *fiber.Ctx) error {
	ctx := c.UserContext()
	site, _ := h.cmsRepo.GetSite(ctx, "platform", 0)
	banners, _ := h.cmsRepo.ListBanners(ctx, "platform", 0, true)
	sections, _ := h.cmsRepo.ListSections(ctx, "platform", 0, "homepage", true)

	var meets []map[string]any
	h.db.WithContext(ctx).Table("tournaments").
		Select("id, slug, name, location, pool_length, event_start_date, event_end_date").
		Where("approval_status = ? AND is_active = true", "published").
		Order("event_start_date DESC, id DESC").
		Limit(6).
		Find(&meets)

	var clubsCount, athletesCount, meetsCount int64
	h.db.WithContext(ctx).Table("tenants").Where("type = ? AND status IN ?", "club", []string{"active", "trial"}).Count(&clubsCount)
	h.db.WithContext(ctx).Table("athletes").Where("merged_into_id IS NULL").Count(&athletesCount)
	h.db.WithContext(ctx).Table("tournaments").Where("approval_status = ?", "published").Count(&meetsCount)

	var posts []HubPost
	h.db.WithContext(ctx).Where("is_published = true").Order("id DESC").Limit(4).Find(&posts)

	return response.OK(c, fiber.Map{
		"site":           site,
		"banners":        banners,
		"sections":       sections,
		"featured_meets": meets,
		"posts":          posts,
		"stats": fiber.Map{
			"clubs":    clubsCount,
			"athletes": athletesCount,
			"meets":    meetsCount,
		},
	})
}

func (h *Handler) ConsoleGetCMS(c *fiber.Ctx) error {
	ctx := c.UserContext()
	site, _ := h.cmsRepo.GetSite(ctx, "platform", 0)
	banners, _ := h.cmsRepo.ListBanners(ctx, "platform", 0, false)
	sections, _ := h.cmsRepo.ListSections(ctx, "platform", 0, "", false)
	var posts []HubPost
	h.db.WithContext(ctx).Order("id DESC").Find(&posts)
	return response.OK(c, fiber.Map{"site": site, "banners": banners, "sections": sections, "posts": posts})
}

func (h *Handler) ConsoleSaveSite(c *fiber.Ctx) error {
	var s cms.Site
	if err := c.BodyParser(&s); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid body")
	}
	s.OwnerType = "platform"
	s.OwnerID = 0
	if err := h.cmsRepo.SaveSite(c.UserContext(), &s); err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, s)
}

func (h *Handler) ConsoleSavePost(c *fiber.Ctx) error {
	var p HubPost
	if err := c.BodyParser(&p); err != nil || p.Title == "" || p.Slug == "" {
		return response.Error(c, fiber.StatusBadRequest, "title and slug required")
	}
	now := time.Now().UTC()
	p.PublishedAt = &now
	if p.ID == 0 {
		if err := h.db.WithContext(c.UserContext()).Create(&p).Error; err != nil {
			return response.Error(c, fiber.StatusBadRequest, err.Error())
		}
		return response.Created(c, p)
	}
	if err := h.db.WithContext(c.UserContext()).Save(&p).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, p)
}
