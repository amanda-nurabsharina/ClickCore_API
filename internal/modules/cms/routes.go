package cms

import (
	"clickcore-api/internal/modules/core"
	"clickcore-api/internal/platform/config"
	"clickcore-api/internal/platform/middleware"
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RegisterRoutes(v1 fiber.Router, db *gorm.DB, coreRepo *core.Repository, cfg *config.Config) {
	repo := NewRepository(db)
	h := NewHandler(repo, coreRepo)

	g := v1.Group("/cms",
		middleware.RequireAuth(cfg.JWTAccessSecret),
		middleware.RequireTenant(),
	)
	g.Get("/health", func(c *fiber.Ctx) error {
		return response.OK(c, fiber.Map{"module": "cms", "status": "ready"})
	})
	g.Get("/site", middleware.RequirePermission("cms.read"), h.GetSite)
	g.Post("/site", middleware.RequirePermission("cms.write"), h.SaveSite)
	g.Get("/banners", middleware.RequirePermission("cms.read"), h.ListBanners)
	g.Post("/banners", middleware.RequirePermission("cms.write"), h.SaveBanner)
	g.Delete("/banners/:id", middleware.RequirePermission("cms.write"), h.DeleteBanner)
	g.Get("/sections", middleware.RequirePermission("cms.read"), h.ListSections)
	g.Post("/sections", middleware.RequirePermission("cms.write"), h.SaveSection)
	g.Post("/sections/batch", middleware.RequirePermission("cms.write"), h.BatchSaveSections)
	g.Get("/menus", middleware.RequirePermission("cms.read"), h.ListMenus)
	g.Post("/menus", middleware.RequirePermission("cms.write"), h.SaveMenu)
	g.Delete("/menus/:id", middleware.RequirePermission("cms.write"), h.DeleteMenu)

	pub := v1.Group("/public/site")
	pub.Get("/health", func(c *fiber.Ctx) error {
		return response.OK(c, fiber.Map{
			"module":      "cms/public-site",
			"tenant_host": c.Get("X-Tenant-Host", c.Hostname()),
		})
	})
	pub.Get("/data", h.GetPublicSiteData)
}
