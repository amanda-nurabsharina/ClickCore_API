package core

import (
	"errors"
	"strconv"
	"time"

	"clickcore-api/internal/platform/audit"
	"clickcore-api/internal/platform/config"
	"clickcore-api/internal/platform/middleware"
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	svc *Service
	cfg *config.Config
}

func NewHandler(svc *Service, cfg *config.Config) *Handler {
	return &Handler{svc: svc, cfg: cfg}
}

func (h *Handler) Login(c *fiber.Ctx) error {
	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	res, rawRefresh, err := h.svc.Login(c.UserContext(), req)
	if err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			return response.Error(c, fiber.StatusUnauthorized, err.Error())
		}
		if errors.Is(err, ErrForbiddenTenant) {
			return response.Error(c, fiber.StatusForbidden, err.Error())
		}
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}

	h.setAuthCookies(c, res.AccessToken, rawRefresh)
	audit.Record(c.UserContext(), h.svc.repo.DB(), audit.Entry{
		ActorUserID: &res.User.ID,
		Action:      "LOGIN",
		Entity:      "user",
		EntityID:    strconv.FormatUint(res.User.ID, 10),
		IPAddress:   c.IP(),
		UserAgent:   c.Get("User-Agent"),
	})
	return response.OK(c, res, "login successful")
}

func (h *Handler) Refresh(c *fiber.Ctx) error {
	var req RefreshRequest
	_ = c.BodyParser(&req)
	rawRefresh := c.Cookies(middleware.RefreshCookieName)
	if rawRefresh == "" {
		rawRefresh = req.RefreshToken
	}

	res, newRefresh, err := h.svc.Refresh(c.UserContext(), rawRefresh)
	if err != nil {
		h.clearAuthCookies(c)
		return response.Error(c, fiber.StatusUnauthorized, "invalid or expired refresh token")
	}
	h.setAuthCookies(c, res.AccessToken, newRefresh)
	return response.OK(c, res, "token refreshed")
}

func (h *Handler) Logout(c *fiber.Ctx) error {
	rawRefresh := c.Cookies(middleware.RefreshCookieName)
	h.svc.Logout(c.UserContext(), rawRefresh)
	h.clearAuthCookies(c)
	return response.OK(c, nil, "logged out")
}

func (h *Handler) SwitchTenant(c *fiber.Ctx) error {
	claims := middleware.GetClaims(c)
	if claims == nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	var req SwitchTenantRequest
	if err := c.BodyParser(&req); err != nil || req.TenantID == 0 {
		return response.Error(c, fiber.StatusBadRequest, "tenant_id is required")
	}
	res, newRefresh, err := h.svc.SwitchTenant(c.UserContext(), claims.UserID, req.TenantID)
	if err != nil {
		if errors.Is(err, ErrForbiddenTenant) {
			return response.Error(c, fiber.StatusForbidden, err.Error())
		}
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	h.setAuthCookies(c, res.AccessToken, newRefresh)
	return response.OK(c, res, "tenant switched")
}

func (h *Handler) Me(c *fiber.Ctx) error {
	claims := middleware.GetClaims(c)
	if claims == nil {
		return response.Error(c, fiber.StatusUnauthorized, "unauthorized")
	}
	user, mems, err := h.svc.Me(c.UserContext(), claims.UserID)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "user not found")
	}
	return response.OK(c, fiber.Map{
		"user":        user,
		"claims":      claims,
		"memberships": mems,
	})
}

func (h *Handler) ResolvePublicSite(c *fiber.Ctx) error {
	host := c.Get("X-Tenant-Host")
	if host == "" {
		host = c.Query("host", c.Hostname())
	}
	t, err := h.svc.ResolveTenantByHost(c.UserContext(), host)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "site not found for host: "+host)
	}
	if t.Status == "suspended" || t.Status == "archived" {
		return response.Error(c, fiber.StatusForbidden, "site is currently unavailable")
	}
	return response.OK(c, fiber.Map{
		"id":         t.ID,
		"type":       t.Type,
		"slug":       t.Slug,
		"name":       t.Name,
		"logo_url":   t.LogoURL,
		"theme_json": t.ThemeJSON,
		"province":   t.Province,
		"city":       t.City,
	})
}

func (h *Handler) ListRoles(c *fiber.Ctx) error {
	roles, err := h.svc.ListRoles(c.UserContext())
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, roles)
}

func (h *Handler) CreateRole(c *fiber.Ctx) error {
	var req SaveRoleRequest
	if err := c.BodyParser(&req); err != nil || req.Name == "" {
		return response.Error(c, fiber.StatusBadRequest, "name is required")
	}
	role, err := h.svc.SaveRole(c.UserContext(), 0, req)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.Created(c, role)
}

func (h *Handler) UpdateRole(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid role id")
	}
	var req SaveRoleRequest
	if err := c.BodyParser(&req); err != nil || req.Name == "" {
		return response.Error(c, fiber.StatusBadRequest, "name is required")
	}
	role, err := h.svc.SaveRole(c.UserContext(), id, req)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, err.Error())
	}
	return response.OK(c, role)
}

func (h *Handler) DeleteRole(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid role id")
	}
	if err := h.svc.DeleteRole(c.UserContext(), id); err != nil {
		return response.Error(c, fiber.StatusNotFound, "role not found or protected system role")
	}
	return response.OK(c, nil, "role deleted")
}

func (h *Handler) ListMemberships(c *fiber.Ctx) error {
	list, err := h.svc.ListTenantMemberships(c.UserContext())
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list)
}

func (h *Handler) setAuthCookies(c *fiber.Ctx, accessToken, refreshToken string) {
	isProd := h.cfg.AppEnv == "production"
	domain := ""
	if isProd && h.cfg.BaseDomain != "" {
		domain = "." + h.cfg.BaseDomain
	}

	c.Cookie(&fiber.Cookie{
		Name:     middleware.AccessCookieName,
		Value:    accessToken,
		Path:     "/",
		Domain:   domain,
		HTTPOnly: true,
		Secure:   isProd,
		SameSite: "Lax",
		Expires:  time.Now().UTC().Add(time.Duration(h.cfg.JWTAccessTTLMin) * time.Minute),
	})
	if refreshToken != "" {
		c.Cookie(&fiber.Cookie{
			Name:     middleware.RefreshCookieName,
			Value:    refreshToken,
			Path:     "/api/v1/auth",
			Domain:   domain,
			HTTPOnly: true,
			Secure:   isProd,
			SameSite: "Lax",
			Expires:  time.Now().UTC().Add(time.Duration(h.cfg.JWTRefreshTTLMin) * time.Minute),
		})
	}
}

func (h *Handler) clearAuthCookies(c *fiber.Ctx) {
	isProd := h.cfg.AppEnv == "production"
	domain := ""
	if isProd && h.cfg.BaseDomain != "" {
		domain = "." + h.cfg.BaseDomain
	}
	c.Cookie(&fiber.Cookie{
		Name:     middleware.AccessCookieName,
		Value:    "",
		Path:     "/",
		Domain:   domain,
		HTTPOnly: true,
		Secure:   isProd,
		Expires:  time.Unix(0, 0),
	})
	c.Cookie(&fiber.Cookie{
		Name:     middleware.RefreshCookieName,
		Value:    "",
		Path:     "/api/v1/auth",
		Domain:   domain,
		HTTPOnly: true,
		Secure:   isProd,
		Expires:  time.Unix(0, 0),
	})
}
