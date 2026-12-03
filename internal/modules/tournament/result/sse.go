package result

import (
	"bufio"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"clickcore-api/internal/modules/tournament/event"
	"clickcore-api/internal/modules/tournament/meet"
	"clickcore-api/internal/modules/tournament/registration"
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
)

// PublicMeetDetail returns a published tournament with its events and published buku acara/results for ClickCore Hub.
func (h *Handler) PublicMeetDetail(c *fiber.Ctx) error {
	slug := strings.ToLower(strings.TrimSpace(c.Params("slug")))
	var t meet.Tournament
	if err := h.db.WithContext(c.UserContext()).Where("slug = ? AND approval_status = ?", slug, "published").First(&t).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "published tournament not found")
	}

	var events []event.SwimmingEvent
	h.db.WithContext(c.UserContext()).Where("tournament_id = ? AND is_active = true", t.ID).Order("event_code ASC").Find(&events)

	var regs []registration.Registration
	h.db.WithContext(c.UserContext()).
		Preload("Participant").
		Preload("SwimmingEvent").
		Where("tournament_id = ? AND is_active = true AND payment_status = ?", t.ID, "verified").
		Order("swimming_event_id ASC, heat_number ASC, line_number ASC").
		Find(&regs)

	var cmsSite map[string]any
	h.db.WithContext(c.UserContext()).Table("cms_sites").Where("owner_type = ? AND owner_id = ?", "tournament", t.ID).Take(&cmsSite)

	return response.OK(c, fiber.Map{
		"tournament":    t,
		"cms":           cmsSite,
		"events":        events,
		"registrations": regs,
	})
}

// LiveStreamSSE streams latest race results for a published tournament via Server-Sent Events (SSE).
func (h *Handler) LiveStreamSSE(c *fiber.Ctx) error {
	slug := strings.ToLower(strings.TrimSpace(c.Params("slug")))
	var t meet.Tournament
	if err := h.db.WithContext(c.UserContext()).Where("slug = ? AND approval_status = ?", slug, "published").First(&t).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "published tournament not found")
	}

	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("Transfer-Encoding", "chunked")

	db := h.db
	tournamentID := t.ID

	c.Context().SetBodyStreamWriter(func(w *bufio.Writer) {
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()

		for i := 0; i < 40; i++ { // stream up to ~2 minutes per connection; EventSource auto-reconnects
			var rows []registration.Registration
			db.Preload("Participant").
				Preload("SwimmingEvent").
				Where("tournament_id = ? AND is_active = true AND (race_result_ms > 0 OR final_result_ms > 0)", tournamentID).
				Order("updated_at DESC").
				Limit(50).
				Find(&rows)

			payload, _ := json.Marshal(fiber.Map{
				"tournament_id": tournamentID,
				"updated_at":    time.Now().UTC().Format(time.RFC3339),
				"results":       rows,
			})
			fmt.Fprintf(w, "event: results\ndata: %s\n\n", payload)
			if err := w.Flush(); err != nil {
				return
			}

			<-ticker.C
		}
	})

	return nil
}
