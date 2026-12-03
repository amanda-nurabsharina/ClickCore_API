package tournament

import (
	"clickcore-api/internal/modules/tournament/event"
	"clickcore-api/internal/modules/tournament/heatsheet"
	"clickcore-api/internal/modules/tournament/meet"
	"clickcore-api/internal/modules/tournament/registration"
	"clickcore-api/internal/modules/tournament/result"
	"clickcore-api/internal/platform/config"
	"clickcore-api/internal/platform/middleware"
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RegisterRoutes(v1 fiber.Router, db *gorm.DB, cfg *config.Config) {
	meetH := meet.NewHandler(db)
	evH := event.NewHandler(db)
	regH := registration.NewHandler(db)
	heatH := heatsheet.NewHandler(db)
	resH := result.NewHandler(db)

	g := v1.Group("/tournament")
	g.Get("/health", func(c *fiber.Ctx) error {
		return response.OK(c, fiber.Map{"module": "tournament", "status": "ready"})
	})

	protected := g.Group("",
		middleware.RequireAuth(cfg.JWTAccessSecret),
		middleware.RequireTenant(),
		middleware.RequireEntitlement(db, "tournament"),
	)

	// Meet master & submit for approval
	protected.Get("/meets", middleware.RequirePermission("tournament.meet.read"), meetH.List)
	protected.Post("/meets", middleware.RequirePermission("tournament.meet.write"), meetH.Save)
	protected.Post("/meets/:id/submit", middleware.RequirePermission("tournament.meet.write"), meetH.Submit)
	protected.Get("/meets/:id/cms", middleware.RequirePermission("tournament.meet.read"), meetH.GetMeetCMS)
	protected.Post("/meets/:id/cms", middleware.RequirePermission("tournament.meet.write"), meetH.SaveMeetCMS)
	protected.Put("/meets/:id/lock-buku-acara", middleware.RequirePermission("tournament.heatsheet.write"), meetH.ToggleLockBukuAcara)
	protected.Put("/meets/:id/publish-buku-acara", middleware.RequirePermission("tournament.heatsheet.write"), meetH.TogglePublishBukuAcara)

	// Events
	protected.Get("/events", middleware.RequirePermission("tournament.meet.read"), evH.List)
	protected.Post("/events", middleware.RequirePermission("tournament.meet.write"), evH.Save)
	protected.Delete("/events/:id", middleware.RequirePermission("tournament.meet.write"), evH.Delete)

	// Registrations
	protected.Get("/registrations", middleware.RequirePermission("tournament.registration.read"), regH.List)
	protected.Put("/registrations/:id/verify", middleware.RequirePermission("tournament.registration.write"), regH.VerifyPayment)
	protected.Delete("/registrations/:id", middleware.RequirePermission("tournament.registration.write"), regH.SetActive(false))
	protected.Put("/registrations/:id/restore", middleware.RequirePermission("tournament.registration.write"), regH.SetActive(true))

	// Heatsheet / Buku Acara
	protected.Get("/buku-acara", middleware.RequirePermission("tournament.heatsheet.read"), heatH.View)
	protected.Post("/buku-acara/generate", middleware.RequirePermission("tournament.heatsheet.write"), heatH.Generate)
	protected.Put("/registrations/:id/heat-line", middleware.RequirePermission("tournament.heatsheet.write"), heatH.SwapHeatLine)

	// Race Results & Audit Logs
	protected.Put("/registrations/:id/result", middleware.RequirePermission("tournament.result.write"), resH.Record)
	protected.Get("/race-results/logs", middleware.RequirePermission("tournament.result.read"), resH.Logs)

	// Public registration & Hub meet endpoints
	pubReg := v1.Group("/public/register")
	pubReg.Post("/:slug", regH.PublicRegister)
	pubReg.Get("/status/:code", regH.CheckStatus)

	pubHub := v1.Group("/public/hub")
	pubHub.Get("/meets/:slug", resH.PublicMeetDetail)
	pubHub.Get("/meets/:slug/live-stream", resH.LiveStreamSSE)

	// Console tournament approval endpoints (Platform Admin only)
	con := v1.Group("/console",
		middleware.RequireAuth(cfg.JWTAccessSecret),
		middleware.RequirePlatformAdmin(),
	)
	con.Get("/tournaments/pending", meetH.ConsoleListPending)
	con.Post("/tournaments/:id/approve", meetH.ConsoleApprove)
	con.Post("/tournaments/:id/reject", meetH.ConsoleReject)
}
