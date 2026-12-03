package middleware

import (
	"strings"

	"clickcore-api/internal/platform/auth"
	"clickcore-api/internal/platform/tenant"
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
)

const (
	LocalClaimsKey     = "auth_claims"
	AccessCookieName   = "clickcore_access"
	RefreshCookieName  = "clickcore_refresh"
)

// RequireAuth validates the JWT from Authorization: Bearer or httpOnly cookie.
// If the token carries a TenantID, it also attaches tenant.Info to the request context.
func RequireAuth(accessSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		tokenStr := extractToken(c)
		if tokenStr == "" {
			return response.Error(c, fiber.StatusUnauthorized, "unauthorized: missing token")
		}

		claims, err := auth.ParseAccessToken(accessSecret, tokenStr)
		if err != nil {
			return response.Error(c, fiber.StatusUnauthorized, "unauthorized: invalid or expired token")
		}

		c.Locals(LocalClaimsKey, claims)

		if claims.TenantID > 0 {
			ctx := tenant.WithContext(c.UserContext(), tenant.Info{
				ID:   claims.TenantID,
				Slug: claims.TenantSlug,
				Type: claims.TenantType,
			})
			c.SetUserContext(ctx)
		}

		return c.Next()
	}
}

// RequireTenant ensures an active tenant context is present on the request.
func RequireTenant() fiber.Handler {
	return func(c *fiber.Ctx) error {
		info, ok := tenant.FromContext(c.UserContext())
		if !ok || info.ID == 0 {
			return response.Error(c, fiber.StatusForbidden, "forbidden: no active tenant selected")
		}
		return c.Next()
	}
}

// RequirePlatformAdmin ensures the caller is an internal ClickCore platform admin.
func RequirePlatformAdmin() fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims := GetClaims(c)
		if claims == nil || !claims.IsPlatformAdmin {
			return response.Error(c, fiber.StatusForbidden, "forbidden: platform admin access required")
		}
		return c.Next()
	}
}

// RequirePermission enforces RBAC permissions on tenant routes.
func RequirePermission(perm string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims := GetClaims(c)
		if claims == nil {
			return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
		}
		if claims.IsPlatformAdmin {
			return c.Next()
		}
		for _, p := range claims.Permissions {
			if p == "*" || p == perm {
				return c.Next()
			}
		}
		return response.Error(c, fiber.StatusForbidden, "forbidden: missing permission "+perm)
	}
}

func GetClaims(c *fiber.Ctx) *auth.Claims {
	v, _ := c.Locals(LocalClaimsKey).(*auth.Claims)
	return v
}

func extractToken(c *fiber.Ctx) string {
	header := c.Get("Authorization")
	if strings.HasPrefix(strings.ToLower(header), "bearer ") {
		return strings.TrimSpace(header[7:])
	}
	if cookie := c.Cookies(AccessCookieName); cookie != "" {
		return cookie
	}
	return ""
}
