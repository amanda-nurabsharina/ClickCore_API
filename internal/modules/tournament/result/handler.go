package result

import (
	"sort"
	"strconv"
	"time"

	"clickcore-api/internal/modules/tournament/registration"
	"clickcore-api/internal/platform/middleware"
	"clickcore-api/internal/platform/tenant"
	"clickcore-api/internal/shared/response"
	"clickcore-api/internal/shared/swim"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type RaceResultLog struct {
	ID             uint64    `gorm:"primaryKey" json:"id"`
	TenantID       uint64    `gorm:"index;not null" json:"tenant_id"`
	TournamentID   uint64    `gorm:"index" json:"tournament_id"`
	RegistrationID uint64    `gorm:"index" json:"registration_id"`
	SwimmerName    string    `gorm:"size:255" json:"swimmer_name"`
	ClubName       string    `gorm:"size:255" json:"club_name"`
	EventCode      int       `json:"event_code"`
	EventName      string    `gorm:"size:255" json:"event_name"`
	Round          string    `gorm:"size:30" json:"round"`
	HeatNumber     int       `json:"heat_number"`
	LineNumber     int       `json:"line_number"`
	Action         string    `gorm:"size:50;not null" json:"action"`
	OldValue       string    `gorm:"type:text" json:"old_value"`
	NewValue       string    `gorm:"type:text" json:"new_value"`
	OperatorName   string    `gorm:"size:150" json:"operator_name"`
	Notes          string    `gorm:"type:text" json:"notes"`
	IPAddress      string    `gorm:"size:50" json:"ip_address"`
	CreatedAt      time.Time `json:"created_at"`
}

func (RaceResultLog) TableName() string { return "race_result_logs" }

type Handler struct {
	db *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }

func (h *Handler) Record(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid registration id")
	}
	var body struct {
		Round      string `json:"round"` // preliminary | final
		ResultTime string `json:"result_time"`
		Notes      string `json:"notes"`
	}
	if err := c.BodyParser(&body); err != nil || body.ResultTime == "" {
		return response.Error(c, fiber.StatusBadRequest, "result_time is required")
	}
	if body.Round == "" {
		body.Round = "preliminary"
	}

	ctx := c.UserContext()
	var reg registration.Registration
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).
		Preload("Participant").
		Preload("SwimmingEvent").
		First(&reg, id).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "registration not found")
	}

	ms, ok := swim.ParseTimeToMS(body.ResultTime)
	formatted := body.ResultTime
	if ok {
		formatted = swim.FormatMSToTime(ms)
	}

	oldVal := reg.RaceResultTime
	if body.Round == "final" {
		oldVal = reg.FinalResultTime
		reg.FinalResultTime = formatted
		reg.FinalResultMS = ms
	} else {
		reg.RaceResultTime = formatted
		reg.RaceResultMS = ms
	}

	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Save(&reg).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}

	h.recalculateEventRanks(ctx, reg.TenantID, reg.SwimmingEventID, body.Round)

	claims := middleware.GetClaims(c)
	opName := "Operator"
	if claims != nil {
		opName = claims.FullName
	}
	swimmerName, clubName, evName := "", "", ""
	evCode := 0
	if reg.Participant != nil {
		swimmerName = reg.Participant.Name
		clubName = reg.Participant.Club
	}
	if reg.SwimmingEvent != nil {
		evName = reg.SwimmingEvent.EventName
		evCode = reg.SwimmingEvent.EventCode
	}
	_ = h.db.WithContext(ctx).Create(&RaceResultLog{
		TenantID:       reg.TenantID,
		TournamentID:   reg.TournamentID,
		RegistrationID: reg.ID,
		SwimmerName:    swimmerName,
		ClubName:       clubName,
		EventCode:      evCode,
		EventName:      evName,
		Round:          body.Round,
		HeatNumber:     reg.HeatNumber,
		LineNumber:     reg.LineNumber,
		Action:         "UPDATE",
		OldValue:       oldVal,
		NewValue:       formatted,
		OperatorName:   opName,
		Notes:          body.Notes,
		IPAddress:      c.IP(),
	}).Error

	return response.OK(c, reg, "result recorded")
}

func (h *Handler) Logs(c *fiber.Ctx) error {
	ctx := c.UserContext()
	q := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx))
	if tid := c.Query("tournament_id"); tid != "" {
		q = q.Where("tournament_id = ?", tid)
	}
	var list []RaceResultLog
	if err := q.Order("id DESC").Limit(200).Find(&list).Error; err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list)
}

func (h *Handler) recalculateEventRanks(ctx any, tenantID, eventID uint64, round string) {
	c, ok := ctx.(interface{ Deadline() (time.Time, bool) })
	_ = c
	_ = ok
	var regs []registration.Registration
	h.db.Where("tenant_id = ? AND swimming_event_id = ? AND is_active = true", tenantID, eventID).Find(&regs)

	if round == "final" {
		sort.Slice(regs, func(i, j int) bool {
			ai, aj := regs[i].FinalResultMS, regs[j].FinalResultMS
			if (ai > 0) != (aj > 0) {
				return ai > 0
			}
			return ai < aj
		})
		rank := 1
		for i := range regs {
			r := 0
			if regs[i].FinalResultMS > 0 {
				r = rank
				rank++
			}
			h.db.Model(&registration.Registration{}).Where("id = ?", regs[i].ID).Update("final_rank", r)
		}
		return
	}

	sort.Slice(regs, func(i, j int) bool {
		ai, aj := regs[i].RaceResultMS, regs[j].RaceResultMS
		if (ai > 0) != (aj > 0) {
			return ai > 0
		}
		return ai < aj
	})
	rank := 1
	for i := range regs {
		r := 0
		if regs[i].RaceResultMS > 0 {
			r = rank
			rank++
		}
		h.db.Model(&registration.Registration{}).Where("id = ?", regs[i].ID).Update("rank", r)
	}
}
