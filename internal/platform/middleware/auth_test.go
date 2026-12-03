package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"clickcore-api/internal/platform/auth"
	"clickcore-api/internal/platform/tenant"

	"github.com/gofiber/fiber/v2"
)

const testSecret = "unit-test-secret-key"

func TestAuthAndTenantIsolationMiddleware(t *testing.T) {
	app := fiber.New()
	app.Get("/tenant-data",
		RequireAuth(testSecret),
		RequireTenant(),
		RequirePermission("club.member.read"),
		func(c *fiber.Ctx) error {
			info, ok := tenant.FromContext(c.UserContext())
			if !ok {
				return c.SendStatus(fiber.StatusInternalServerError)
			}
			return c.JSON(fiber.Map{"tenant_id": info.ID})
		},
	)
	app.Get("/console-only",
		RequireAuth(testSecret),
		RequirePlatformAdmin(),
		func(c *fiber.Ctx) error {
			return c.SendStatus(fiber.StatusOK)
		},
	)

	// 1. Missing token -> 401
	req := httptest.NewRequest(http.MethodGet, "/tenant-data", nil)
	resp, _ := app.Test(req)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for missing token, got %d", resp.StatusCode)
	}

	// 2. Token without tenant -> 403 on RequireTenant
	noTenantTok, _ := auth.GenerateAccessToken(testSecret, 15, auth.Claims{
		UserID:      1,
		Permissions: []string{"*"},
	})
	req = httptest.NewRequest(http.MethodGet, "/tenant-data", nil)
	req.Header.Set("Authorization", "Bearer "+noTenantTok)
	resp, _ = app.Test(req)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for token without tenant, got %d", resp.StatusCode)
	}

	// 3. Token with wrong permission -> 403
	wrongPermTok, _ := auth.GenerateAccessToken(testSecret, 15, auth.Claims{
		UserID:      2,
		TenantID:    10,
		Permissions: []string{"club.finance.read"},
	})
	req = httptest.NewRequest(http.MethodGet, "/tenant-data", nil)
	req.Header.Set("Authorization", "Bearer "+wrongPermTok)
	resp, _ = app.Test(req)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for missing permission, got %d", resp.StatusCode)
	}

	// 4. Token with matching permission -> 200
	okTok, _ := auth.GenerateAccessToken(testSecret, 15, auth.Claims{
		UserID:      2,
		TenantID:    10,
		Permissions: []string{"club.member.read"},
	})
	req = httptest.NewRequest(http.MethodGet, "/tenant-data", nil)
	req.Header.Set("Authorization", "Bearer "+okTok)
	resp, _ = app.Test(req)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for valid tenant+permission, got %d", resp.StatusCode)
	}

	// 5. Tenant admin cannot access console -> 403
	tenantAdminTok, _ := auth.GenerateAccessToken(testSecret, 15, auth.Claims{
		UserID:      3,
		TenantID:    10,
		Permissions: []string{"*"},
	})
	req = httptest.NewRequest(http.MethodGet, "/console-only", nil)
	req.Header.Set("Authorization", "Bearer "+tenantAdminTok)
	resp, _ = app.Test(req)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for non-platform-admin on console, got %d", resp.StatusCode)
	}

	// 6. Platform admin can access console -> 200
	platTok, _ := auth.GenerateAccessToken(testSecret, 15, auth.Claims{
		UserID:          99,
		IsPlatformAdmin: true,
	})
	req = httptest.NewRequest(http.MethodGet, "/console-only", nil)
	req.Header.Set("Authorization", "Bearer "+platTok)
	resp, _ = app.Test(req)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for platform admin on console, got %d", resp.StatusCode)
	}
}
