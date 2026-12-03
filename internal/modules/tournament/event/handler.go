package event

import (
	"strconv"
	"time"

	"clickcore-api/internal/platform/tenant"
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type SwimmingEvent struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	TenantID     uint64    `gorm:"index;not null" json:"tenant_id"`
	TournamentID uint64    `gorm:"index;not null" json:"tournament_id"`
	EventCode    int       `gorm:"not null" json:"event_code"`
	EventName    string    `gorm:"size:255;not null" json:"event_name"`
	Distance     string    `gorm:"size:50;not null" json:"distance"`
	Stroke       string    `gorm:"size:50;not null" json:"stroke"`
	Gender       string    `gorm:"size:20;not null" json:"gender"`
	AgeGroup     string    `gorm:"size:50;default:'OPEN'" json:"age_group"`
	Fee          float64   `gorm:"default:150000" json:"fee"`
	ScheduleDate string    `gorm:"size:50" json:"schedule_date"`
	ScheduleTime string    `gorm:"size:100;default:'08:00 WIB'" json:"schedule_time"`
	HeatCategory string    `gorm:"size:30;default:'HEAT'" json:"heat_category"`
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (SwimmingEvent) TableName() string { return "swimming_events" }

type Handler struct {
	db *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }

func (h *Handler) List(c *fiber.Ctx) error {
	ctx := c.UserContext()
	q := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx))
	if tid := c.Query("tournament_id"); tid != "" {
		q = q.Where("tournament_id = ?", tid)
	}
	var list []SwimmingEvent
	if err := q.Order("event_code ASC, id ASC").Find(&list).Error; err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list)
}

func (h *Handler) Save(c *fiber.Ctx) error {
	ctx := c.UserContext()
	info, _ := tenant.FromContext(ctx)
	var ev SwimmingEvent
	if err := c.BodyParser(&ev); err != nil || ev.TournamentID == 0 || ev.EventName == "" {
		return response.Error(c, fiber.StatusBadRequest, "tournament_id and event_name are required")
	}
	ev.TenantID = info.ID
	if ev.ID == 0 {
		if err := h.db.WithContext(ctx).Create(&ev).Error; err != nil {
			return response.Error(c, fiber.StatusBadRequest, err.Error())
		}
		return response.Created(c, ev)
	}
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Save(&ev).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, ev)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	ctx := c.UserContext()
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Delete(&SwimmingEvent{}, id).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, nil, "event deleted")
}
