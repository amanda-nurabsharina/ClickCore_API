package heatsheet

import (
	"sort"
	"strconv"

	"clickcore-api/internal/modules/tournament/event"
	"clickcore-api/internal/modules/tournament/meet"
	"clickcore-api/internal/modules/tournament/registration"
	"clickcore-api/internal/platform/tenant"
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type Handler struct {
	db *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }

func (h *Handler) Generate(c *fiber.Ctx) error {
	var body struct {
		TournamentID uint64 `json:"tournament_id"`
	}
	if err := c.BodyParser(&body); err != nil || body.TournamentID == 0 {
		return response.Error(c, fiber.StatusBadRequest, "tournament_id is required")
	}
	ctx := c.UserContext()
	var t meet.Tournament
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).First(&t, body.TournamentID).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "tournament not found")
	}
	if t.IsBukuAcaraLocked {
		return response.Error(c, fiber.StatusForbidden, "buku acara is locked")
	}
	maxLanes := t.MaxLanes
	if maxLanes <= 0 {
		maxLanes = 8
	}

	var events []event.SwimmingEvent
	h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Where("tournament_id = ? AND is_active = true", t.ID).Order("event_code ASC").Find(&events)

	totalAssigned := 0
	for _, ev := range events {
		var regs []registration.Registration
		h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).
			Where("swimming_event_id = ? AND payment_status = ? AND is_active = true", ev.ID, "verified").
			Find(&regs)

		// Sort slowest to fastest (NT / 0 goes first into earliest heats, fastest in final heat)
		sort.Slice(regs, func(i, j int) bool {
			ai, aj := regs[i].TimeSeedMS, regs[j].TimeSeedMS
			if ai == 0 && aj == 0 {
				return regs[i].ID < regs[j].ID
			}
			if ai == 0 {
				return true
			}
			if aj == 0 {
				return false
			}
			return ai > aj
		})

		for idx := range regs {
			heat := (idx / maxLanes) + 1
			line := (idx % maxLanes) + 1
			h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Model(&registration.Registration{}).
				Where("id = ?", regs[idx].ID).
				Updates(map[string]any{"heat_number": heat, "line_number": line})
			totalAssigned++
		}
	}

	return response.OK(c, fiber.Map{"assigned_count": totalAssigned}, "buku acara generated")
}

func (h *Handler) SwapHeatLine(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	var body struct {
		HeatNumber int `json:"heat_number"`
		LineNumber int `json:"line_number"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid body")
	}
	ctx := c.UserContext()
	res := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Model(&registration.Registration{}).
		Where("id = ?", id).
		Updates(map[string]any{"heat_number": body.HeatNumber, "line_number": body.LineNumber})
	if res.Error != nil || res.RowsAffected == 0 {
		return response.Error(c, fiber.StatusNotFound, "registration not found")
	}
	return response.OK(c, nil, "heat/line updated")
}

func (h *Handler) View(c *fiber.Ctx) error {
	ctx := c.UserContext()
	q := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).
		Preload("Participant").
		Preload("SwimmingEvent").
		Where("is_active = true AND heat_number > 0")
	if tid := c.Query("tournament_id"); tid != "" {
		q = q.Where("tournament_id = ?", tid)
	}
	var regs []registration.Registration
	if err := q.Order("swimming_event_id ASC, heat_number ASC, line_number ASC").Find(&regs).Error; err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, regs)
}
