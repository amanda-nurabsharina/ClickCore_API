package cms

import (
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(v1 fiber.Router) {
	g := v1.Group("/cms")
	g.Get("/health", func(c *fiber.Ctx) error {
		return response.OK(c, fiber.Map{"module": "cms", "status": "ready"})
	})

	pub := v1.Group("/public/site")
	pub.Get("/health", func(c *fiber.Ctx) error {
		return response.OK(c, fiber.Map{
			"module":      "cms/public-site",
			"tenant_host": c.Get("X-Tenant-Host", c.Hostname()),
		})
	})
}
