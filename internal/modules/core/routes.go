package core

import (
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(v1 fiber.Router) {
	auth := v1.Group("/auth")
	auth.Get("/health", func(c *fiber.Ctx) error {
		return response.OK(c, fiber.Map{"module": "core/auth", "status": "ready"})
	})
}
