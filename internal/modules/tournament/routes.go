package tournament

import (
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(v1 fiber.Router) {
	g := v1.Group("/tournament")
	g.Get("/health", func(c *fiber.Ctx) error {
		return response.OK(c, fiber.Map{"module": "tournament", "status": "ready"})
	})
}
