package core

import (
	"clickcore-api/internal/platform/config"
	"clickcore-api/internal/platform/middleware"
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(v1 fiber.Router, svc *Service, cfg *config.Config) {
	h := NewHandler(svc, cfg)

	auth := v1.Group("/auth")
	auth.Get("/health", func(c *fiber.Ctx) error {
		return response.OK(c, fiber.Map{"module": "core/auth", "status": "ready"})
	})
	auth.Post("/login", h.Login)
	auth.Post("/refresh", h.Refresh)
	auth.Post("/logout", h.Logout)
	auth.Post("/switch-tenant", middleware.RequireAuth(cfg.JWTAccessSecret), h.SwitchTenant)
	auth.Get("/me", middleware.RequireAuth(cfg.JWTAccessSecret), h.Me)

	// Tenant-scoped RBAC & Membership management
	coreGroup := v1.Group("/core",
		middleware.RequireAuth(cfg.JWTAccessSecret),
		middleware.RequireTenant(),
	)
	coreGroup.Get("/roles", middleware.RequirePermission("core.role.read"), h.ListRoles)
	coreGroup.Post("/roles", middleware.RequirePermission("core.role.write"), h.CreateRole)
	coreGroup.Put("/roles/:id", middleware.RequirePermission("core.role.write"), h.UpdateRole)
	coreGroup.Delete("/roles/:id", middleware.RequirePermission("core.role.write"), h.DeleteRole)
	coreGroup.Get("/memberships", middleware.RequirePermission("core.user.read"), h.ListMemberships)

	// Billing & Manual Subscription
	bh := NewBillingHandler(svc.repo.DB(), svc, h)
	coreGroup.Get("/billing", bh.GetTenantBilling)
	coreGroup.Post("/billing/upgrade", bh.CreateUpgradeInvoice)
	coreGroup.Post("/billing/invoices/:id/confirm", bh.SubmitManualProof)

	// Public SaaS plans & self-serve signup (14-day trial)
	v1.Get("/public/hub/plans", bh.PublicListPlans)
	v1.Post("/public/signup", bh.PublicSignup)

	// Console Billing Approval (Platform Admin)
	conBilling := v1.Group("/console/billing",
		middleware.RequireAuth(cfg.JWTAccessSecret),
		middleware.RequirePlatformAdmin(),
	)
	conBilling.Get("/invoices", bh.ConsoleListInvoices)
	conBilling.Post("/invoices/:id/approve", bh.ConsoleApproveInvoice)
	conBilling.Post("/invoices/:id/reject", bh.ConsoleRejectInvoice)

	// Public host resolver for club-site
	pubSite := v1.Group("/public/site")
	pubSite.Get("/resolve", h.ResolvePublicSite)
}
