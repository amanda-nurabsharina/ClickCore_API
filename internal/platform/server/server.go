package server

import (
	"time"

	"clickcore-api/internal/modules/club"
	"clickcore-api/internal/modules/cms"
	"clickcore-api/internal/modules/console"
	"clickcore-api/internal/modules/core"
	"clickcore-api/internal/modules/hub"
	"clickcore-api/internal/modules/tournament"
	"clickcore-api/internal/platform/config"
	"clickcore-api/internal/platform/middleware"
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"gorm.io/gorm"
)

func New(cfg *config.Config, db *gorm.DB) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:      "ClickCore Platform API",
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
	})

	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(logger.New())
	app.Use(middleware.SecurityHeaders())
	app.Use(middleware.CORS(cfg.AllowedOrigins, cfg.BaseDomain))
	app.Use(middleware.RateLimiter(240, time.Minute))

	app.Get("/health", func(c *fiber.Ctx) error {
		dbStatus := "disconnected"
		if db != nil {
			if sqlDB, err := db.DB(); err == nil && sqlDB.Ping() == nil {
				dbStatus = "connected"
			}
		}
		return response.OK(c, fiber.Map{
			"service": "clickcore-api",
			"env":     cfg.AppEnv,
			"db":      dbStatus,
			"time":    time.Now().UTC().Format(time.RFC3339),
		})
	})

	coreRepo := core.NewRepository(db)
	coreSvc := core.NewService(coreRepo, cfg)

	v1 := app.Group("/api/v1")
	core.RegisterRoutes(v1, coreSvc, cfg)
	cms.RegisterRoutes(v1, db, coreRepo, cfg)
	club.RegisterRoutes(v1, db, cfg)
	tournament.RegisterRoutes(v1, db, cfg)
	hub.RegisterRoutes(v1, db, cfg)
	console.RegisterRoutes(v1, coreSvc, coreRepo, cfg)

	return app
}
