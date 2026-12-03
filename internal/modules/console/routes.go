package console

import (
	"clickcore-api/internal/modules/core"
	"clickcore-api/internal/platform/config"
	"clickcore-api/internal/platform/middleware"
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(v1 fiber.Router, coreSvc *core.Service, coreRepo *core.Repository, cfg *config.Config) {
	h := NewHandler(coreSvc, coreRepo)

	g := v1.Group("/console")
	g.Get("/health", func(c *fiber.Ctx) error {
		return response.OK(c, fiber.Map{"module": "console", "status": "ready"})
	})

	protected := g.Group("",
		middleware.RequireAuth(cfg.JWTAccessSecret),
		middleware.RequirePlatformAdmin(),
	)
	protected.Get("/stats", h.Stats)
	protected.Get("/tenants", h.ListTenants)
	protected.Post("/tenants", h.CreateTenant)
	protected.Get("/tenants/:id", h.GetTenant)
	protected.Patch("/tenants/:id", h.UpdateTenant)
	protected.Post("/tenants/:id/domains", h.AddDomain)
	protected.Put("/tenants/:id/subdomain", h.UpdateTenantSubdomain)
	protected.Post("/tenants/:id/entitlements", h.UpsertEntitlement)
	protected.Get("/domains/config", h.GetDomainConfig)
	protected.Put("/domains/config", h.UpdateDomainConfig)
}
