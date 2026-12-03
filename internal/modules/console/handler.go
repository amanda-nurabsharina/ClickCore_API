package console

import (
	"errors"
	"strconv"

	"clickcore-api/internal/modules/core"
	"clickcore-api/internal/platform/audit"
	"clickcore-api/internal/platform/middleware"
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	coreSvc *core.Service
	repo    *core.Repository
}

func NewHandler(coreSvc *core.Service, repo *core.Repository) *Handler {
	return &Handler{coreSvc: coreSvc, repo: repo}
}

func (h *Handler) Stats(c *fiber.Ctx) error {
	stats, err := h.coreSvc.ConsoleStats(c.UserContext())
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, stats)
}

func (h *Handler) ListTenants(c *fiber.Ctx) error {
	list, err := h.coreSvc.ListTenants(c.UserContext())
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list)
}

func (h *Handler) GetTenant(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid tenant id")
	}
	t, err := h.coreSvc.GetTenant(c.UserContext(), id)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "tenant not found")
	}
	return response.OK(c, t)
}

func (h *Handler) CreateTenant(c *fiber.Ctx) error {
	var req core.CreateTenantRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	if req.Name == "" || req.Slug == "" {
		return response.Error(c, fiber.StatusBadRequest, "name and slug are required")
	}
	t, err := h.coreSvc.CreateTenant(c.UserContext(), req)
	if err != nil {
		if errors.Is(err, core.ErrInvalidSlug) {
			return response.Error(c, fiber.StatusBadRequest, err.Error())
		}
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}

	claims := middleware.GetClaims(c)
	var actorID *uint64
	if claims != nil {
		actorID = &claims.UserID
	}
	audit.Record(c.UserContext(), h.repo.DB(), audit.Entry{
		TenantID:    &t.ID,
		ActorUserID: actorID,
		Action:      "CREATE_TENANT",
		Entity:      "tenant",
		EntityID:    strconv.FormatUint(t.ID, 10),
		NewValues:   t,
		IPAddress:   c.IP(),
		UserAgent:   c.Get("User-Agent"),
	})

	return response.Created(c, t, "tenant created")
}

func (h *Handler) UpdateTenant(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid tenant id")
	}
	var req core.UpdateTenantRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid request body")
	}
	t, err := h.coreSvc.UpdateTenant(c.UserContext(), id, req)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, err.Error())
	}
	return response.OK(c, t, "tenant updated")
}

func (h *Handler) AddDomain(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid tenant id")
	}
	var req core.AddDomainRequest
	if err := c.BodyParser(&req); err != nil || req.Host == "" {
		return response.Error(c, fiber.StatusBadRequest, "host is required")
	}
	dom, err := h.coreSvc.AddDomain(c.UserContext(), id, req)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.Created(c, dom, "domain added")
}

func (h *Handler) UpsertEntitlement(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid tenant id")
	}
	var req core.UpsertEntitlementRequest
	if err := c.BodyParser(&req); err != nil || (req.Product != "club" && req.Product != "tournament") {
		return response.Error(c, fiber.StatusBadRequest, "product must be 'club' or 'tournament'")
	}
	ent, err := h.coreSvc.UpsertEntitlement(c.UserContext(), id, req)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, ent, "entitlement saved")
}

func (h *Handler) GetDomainConfig(c *fiber.Ctx) error {
	ctx := c.UserContext()
	baseDomain := h.coreSvc.GetClubBaseDomain(ctx)
	clubs, err := h.coreSvc.ListClubDomains(ctx)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, fiber.Map{
		"club_base_domain": baseDomain,
		"wildcard_pattern": "*." + baseDomain,
		"reserved_slugs":   core.ReservedSlugsList(),
		"clubs":            clubs,
	})
}

func (h *Handler) UpdateDomainConfig(c *fiber.Ctx) error {
	var body struct {
		ClubBaseDomain string `json:"club_base_domain"`
		SyncExisting   bool   `json:"sync_existing"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid body")
	}
	domain, synced, err := h.coreSvc.UpdateClubBaseDomain(c.UserContext(), body.ClubBaseDomain, body.SyncExisting)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, fiber.Map{
		"club_base_domain": domain,
		"synced_tenants":   synced,
	}, "domain config updated")
}

func (h *Handler) UpdateTenantSubdomain(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid tenant id")
	}
	var body struct {
		Slug string `json:"slug"`
	}
	if err := c.BodyParser(&body); err != nil || body.Slug == "" {
		return response.Error(c, fiber.StatusBadRequest, "slug is required")
	}
	row, err := h.coreSvc.UpdateTenantSubdomain(c.UserContext(), id, body.Slug)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, row, "subdomain updated")
}
