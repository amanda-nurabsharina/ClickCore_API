package hub

import (
	"clickcore-api/internal/modules/hub/athlete"
	"clickcore-api/internal/modules/hub/content"
	"clickcore-api/internal/modules/hub/directory"
	"clickcore-api/internal/modules/hub/ranking"
	"clickcore-api/internal/platform/config"
	"clickcore-api/internal/platform/middleware"
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

func RegisterRoutes(v1 fiber.Router, db *gorm.DB, cfg *config.Config) {
	athH := athlete.NewHandler(db)
	rankH := ranking.NewHandler(db)
	dirH := directory.NewHandler(db)
	cntH := content.NewHandler(db)

	g := v1.Group("/public/hub")
	g.Get("/health", func(c *fiber.Ctx) error {
		return response.OK(c, fiber.Map{"module": "hub", "status": "ready"})
	})
	g.Get("/home", cntH.PublicHome)
	g.Get("/meets", dirH.PublicMeets)
	g.Get("/clubs", dirH.PublicClubs)
	g.Get("/athletes", athH.PublicList)
	g.Get("/athletes/:slug", athH.PublicProfile)
	g.Get("/rankings", rankH.PublicRankings)
	g.Get("/records", rankH.PublicRecords)

	// Organizer triggers publishing tournament results to Hub global swim_results
	tourPub := v1.Group("/tournament",
		middleware.RequireAuth(cfg.JWTAccessSecret),
		middleware.RequireTenant(),
		middleware.RequireEntitlement(db, "tournament"),
	)
	tourPub.Post("/meets/:id/publish-results", middleware.RequirePermission("tournament.result.write"), athH.SyncTournamentResults)

	// Console Hub CMS & Athlete Merge
	conHub := v1.Group("/console/hub",
		middleware.RequireAuth(cfg.JWTAccessSecret),
		middleware.RequirePlatformAdmin(),
	)
	conHub.Get("/cms", cntH.ConsoleGetCMS)
	conHub.Post("/cms/site", cntH.ConsoleSaveSite)
	conHub.Post("/posts", cntH.ConsoleSavePost)

	conAth := v1.Group("/console/athletes",
		middleware.RequireAuth(cfg.JWTAccessSecret),
		middleware.RequirePlatformAdmin(),
	)
	conAth.Post("/merge", athH.ConsoleMerge)
}
