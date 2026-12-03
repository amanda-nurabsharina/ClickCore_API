package cms

import (
	"strconv"
	"strings"

	"clickcore-api/internal/modules/core"
	"clickcore-api/internal/platform/tenant"
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	repo     *Repository
	coreRepo *core.Repository
}

func NewHandler(repo *Repository, coreRepo *core.Repository) *Handler {
	return &Handler{repo: repo, coreRepo: coreRepo}
}

func (h *Handler) GetSite(c *fiber.Ctx) error {
	info, _ := tenant.FromContext(c.UserContext())
	s, err := h.repo.GetSite(c.UserContext(), "tenant", info.ID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, s)
}

func (h *Handler) SaveSite(c *fiber.Ctx) error {
	info, _ := tenant.FromContext(c.UserContext())
	var req Site
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	req.OwnerType = "tenant"
	req.OwnerID = info.ID
	if err := h.repo.SaveSite(c.UserContext(), &req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, req, "site config saved")
}

func (h *Handler) ListBanners(c *fiber.Ctx) error {
	info, _ := tenant.FromContext(c.UserContext())
	list, err := h.repo.ListBanners(c.UserContext(), "tenant", info.ID, false)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list)
}

func (h *Handler) SaveBanner(c *fiber.Ctx) error {
	info, _ := tenant.FromContext(c.UserContext())
	var req Banner
	if err := c.BodyParser(&req); err != nil || req.Title == "" || req.ImageURL == "" {
		return response.Error(c, fiber.StatusBadRequest, "title and image_url are required")
	}
	req.OwnerType = "tenant"
	req.OwnerID = info.ID
	if err := h.repo.SaveBanner(c.UserContext(), &req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, req, "banner saved")
}

func (h *Handler) DeleteBanner(c *fiber.Ctx) error {
	info, _ := tenant.FromContext(c.UserContext())
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	if err := h.repo.DeleteBanner(c.UserContext(), "tenant", info.ID, id); err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, nil, "banner deleted")
}

func (h *Handler) ListSections(c *fiber.Ctx) error {
	info, _ := tenant.FromContext(c.UserContext())
	list, err := h.repo.ListSections(c.UserContext(), "tenant", info.ID, c.Query("page_slug"), false)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list)
}

func (h *Handler) SaveSection(c *fiber.Ctx) error {
	info, _ := tenant.FromContext(c.UserContext())
	var req Section
	if err := c.BodyParser(&req); err != nil || req.SectionCode == "" || req.Title == "" {
		return response.Error(c, fiber.StatusBadRequest, "section_code and title are required")
	}
	req.OwnerType = "tenant"
	req.OwnerID = info.ID
	if err := h.repo.SaveSection(c.UserContext(), &req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, req, "section saved")
}

func (h *Handler) BatchSaveSections(c *fiber.Ctx) error {
	info, _ := tenant.FromContext(c.UserContext())
	var items []Section
	if err := c.BodyParser(&items); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	for i := range items {
		items[i].OwnerType = "tenant"
		items[i].OwnerID = info.ID
		if err := h.repo.SaveSection(c.UserContext(), &items[i]); err != nil {
			return response.Error(c, fiber.StatusBadRequest, err.Error())
		}
	}
	return response.OK(c, items, "sections saved")
}

func (h *Handler) ListMenus(c *fiber.Ctx) error {
	info, _ := tenant.FromContext(c.UserContext())
	list, err := h.repo.ListMenus(c.UserContext(), "tenant", info.ID, false)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list)
}

func (h *Handler) SaveMenu(c *fiber.Ctx) error {
	info, _ := tenant.FromContext(c.UserContext())
	var req Menu
	if err := c.BodyParser(&req); err != nil || req.Name == "" || req.Slug == "" {
		return response.Error(c, fiber.StatusBadRequest, "name and slug are required")
	}
	req.OwnerType = "tenant"
	req.OwnerID = info.ID
	if err := h.repo.SaveMenu(c.UserContext(), &req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, req, "menu saved")
}

func (h *Handler) DeleteMenu(c *fiber.Ctx) error {
	info, _ := tenant.FromContext(c.UserContext())
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	if err := h.repo.DeleteMenu(c.UserContext(), "tenant", info.ID, id); err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, nil, "menu deleted")
}

// GetPublicSiteData serves the full landing page payload for a club-site resolved by host.
func (h *Handler) GetPublicSiteData(c *fiber.Ctx) error {
	host := strings.Split(strings.ToLower(strings.TrimSpace(c.Get("X-Tenant-Host", c.Query("host", c.Hostname())))), ":")[0]
	t, err := h.coreRepo.FindTenantByHost(c.UserContext(), host)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "site not found")
	}
	if t.Status == "suspended" || t.Status == "archived" {
		return response.Error(c, fiber.StatusForbidden, "site unavailable")
	}

	ctx := c.UserContext()
	site, _ := h.repo.GetSite(ctx, "tenant", t.ID)
	menus, _ := h.repo.ListMenus(ctx, "tenant", t.ID, true)
	banners, _ := h.repo.ListBanners(ctx, "tenant", t.ID, true)
	sections, _ := h.repo.ListSections(ctx, "tenant", t.ID, "homepage", true)

	// Load club landing entities scoped to t.ID
	db := h.coreRepo.DB()
	var programs, coaches, facilities, achievements, testimonials []map[string]any
	db.WithContext(ctx).Table("club_training_programs").Where("tenant_id = ? AND is_active = true", t.ID).Order("sort_order ASC, id ASC").Find(&programs)
	db.WithContext(ctx).Table("club_coaches").Where("tenant_id = ? AND is_active = true", t.ID).Order("sort_order ASC, id ASC").Find(&coaches)
	db.WithContext(ctx).Table("club_facilities").Where("tenant_id = ? AND is_active = true", t.ID).Order("sort_order ASC, id ASC").Find(&facilities)
	db.WithContext(ctx).Table("club_achievements").Where("tenant_id = ? AND is_active = true", t.ID).Order("sort_order ASC, id ASC").Find(&achievements)
	db.WithContext(ctx).Table("club_testimonials").Where("tenant_id = ? AND is_active = true", t.ID).Order("sort_order ASC, id ASC").Find(&testimonials)

	return response.OK(c, fiber.Map{
		"tenant":       t,
		"site":         site,
		"menus":        menus,
		"banners":      banners,
		"sections":     sections,
		"programs":     programs,
		"coaches":      coaches,
		"facilities":   facilities,
		"achievements": achievements,
		"testimonials": testimonials,
	})
}
