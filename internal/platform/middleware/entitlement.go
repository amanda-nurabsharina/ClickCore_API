package middleware

import (
	"time"

	"clickcore-api/internal/platform/tenant"
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// RequireEntitlement verifies that the active tenant has an active subscription/entitlement for the given product.
func RequireEntitlement(db *gorm.DB, product string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims := GetClaims(c)
		if claims != nil && claims.IsPlatformAdmin {
			return c.Next()
		}

		info, ok := tenant.FromContext(c.UserContext())
		if !ok || info.ID == 0 {
			return response.Error(c, fiber.StatusForbidden, "forbidden: missing tenant context")
		}
		if db == nil {
			return response.Error(c, fiber.StatusServiceUnavailable, "database unavailable")
		}

		var count int64
		err := db.WithContext(c.UserContext()).
			Table("tenant_entitlements").
			Where("tenant_id = ? AND product = ? AND (expires_at IS NULL OR expires_at > ?)", info.ID, product, time.Now().UTC()).
			Count(&count).Error
		if err != nil || count == 0 {
			return response.Error(c, fiber.StatusForbidden, "forbidden: tenant does not have active entitlement for "+product)
		}

		return c.Next()
	}
}
