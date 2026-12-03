package timetrial

import (
	"sort"
	"strconv"
	"time"

	"clickcore-api/internal/platform/tenant"
	"clickcore-api/internal/shared/response"
	"clickcore-api/internal/shared/swim"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type Stroke struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	TenantID     uint64    `gorm:"index;not null" json:"tenant_id"`
	EventCode    string    `gorm:"size:50;not null" json:"event_code"`
	Name         string    `gorm:"size:255;not null" json:"name"`
	Distance     string    `gorm:"size:50;not null" json:"distance"`
	Stroke       string    `gorm:"size:50;not null" json:"stroke"`
	ScheduleDate string    `gorm:"size:50" json:"schedule_date"`
	ScheduleTime string    `gorm:"size:50;default:'08:00 WIB'" json:"schedule_time"`
	SortOrder    int       `gorm:"default:0" json:"sort_order"`
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Stroke) TableName() string { return "time_trial_strokes" }

type Session struct {
	ID         uint64    `gorm:"primaryKey" json:"id"`
	TenantID   uint64    `gorm:"index;not null" json:"tenant_id"`
	Title      string    `gorm:"size:255;not null" json:"title"`
	Date       string    `gorm:"type:date;not null" json:"date"`
	Location   string    `gorm:"size:255" json:"location"`
	PoolLength string    `gorm:"size:20;default:'25M'" json:"pool_length"`
	MaxLanes   int       `gorm:"default:6" json:"max_lanes"`
	Status     string    `gorm:"size:30;default:'draft'" json:"status"`
	Notes      string    `gorm:"type:text" json:"notes"`
	IsPublic   bool      `gorm:"default:false" json:"is_public"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (Session) TableName() string { return "time_trial_sessions" }

type Entry struct {
	ID         uint64    `gorm:"primaryKey" json:"id"`
	TenantID   uint64    `gorm:"index;not null" json:"tenant_id"`
	SessionID  uint64    `gorm:"index;not null" json:"session_id"`
	MemberID   uint64    `gorm:"index;not null" json:"member_id"`
	StrokeID   uint64    `gorm:"index;not null" json:"stroke_id"`
	SeedTime   string    `gorm:"size:50;default:'NT'" json:"seed_time"`
	SeedTimeMS int       `gorm:"default:0" json:"seed_time_ms"`
	Status     string    `gorm:"size:30;default:'registered'" json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (Entry) TableName() string { return "time_trial_entries" }

type Heat struct {
	ID         uint64    `gorm:"primaryKey" json:"id"`
	TenantID   uint64    `gorm:"index;not null" json:"tenant_id"`
	SessionID  uint64    `gorm:"index;not null" json:"session_id"`
	StrokeID   uint64    `gorm:"index;not null" json:"stroke_id"`
	HeatNumber int       `gorm:"not null" json:"heat_number"`
	Date       string    `gorm:"size:50" json:"date"`
	StartTime  string    `gorm:"size:50" json:"start_time"`
	Notes      string    `gorm:"size:255" json:"notes"`
	Lanes      []Lane    `gorm:"foreignKey:HeatID" json:"lanes,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (Heat) TableName() string { return "time_trial_heats" }

type Lane struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	TenantID     uint64    `gorm:"index;not null" json:"tenant_id"`
	HeatID       uint64    `gorm:"index;not null" json:"heat_id"`
	LaneNumber   int       `gorm:"not null" json:"lane_number"`
	EntryID      *uint64   `json:"entry_id,omitempty"`
	MemberID     *uint64   `json:"member_id,omitempty"`
	ResultTime   string    `gorm:"size:50" json:"result_time"`
	ResultTimeMS int       `gorm:"default:0" json:"result_time_ms"`
	Status       string    `gorm:"size:20;default:'OK'" json:"status"`
	Rank         int       `gorm:"default:0" json:"rank"`
	CoachNotes   string    `gorm:"type:text" json:"coach_notes"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (Lane) TableName() string { return "time_trial_lanes" }

type Handler struct {
	db *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }

func (h *Handler) ListStrokes(c *fiber.Ctx) error {
	ctx := c.UserContext()
	var list []Stroke
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Order("sort_order ASC, id ASC").Find(&list).Error; err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list)
}

func (h *Handler) SaveStroke(c *fiber.Ctx) error {
	ctx := c.UserContext()
	info, _ := tenant.FromContext(ctx)
	var s Stroke
	if err := c.BodyParser(&s); err != nil || s.Name == "" {
		return response.Error(c, fiber.StatusBadRequest, "name is required")
	}
	s.TenantID = info.ID
	if s.ID == 0 {
		if err := h.db.WithContext(ctx).Create(&s).Error; err != nil {
			return response.Error(c, fiber.StatusBadRequest, err.Error())
		}
		return response.Created(c, s)
	}
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Save(&s).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, s)
}

func (h *Handler) DeleteStroke(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	ctx := c.UserContext()
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Delete(&Stroke{}, id).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, nil, "stroke deleted")
}

func (h *Handler) ListSessions(c *fiber.Ctx) error {
	ctx := c.UserContext()
	var list []Session
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Order("date DESC, id DESC").Find(&list).Error; err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list)
}

func (h *Handler) SaveSession(c *fiber.Ctx) error {
	ctx := c.UserContext()
	info, _ := tenant.FromContext(ctx)
	var s Session
	if err := c.BodyParser(&s); err != nil || s.Title == "" || s.Date == "" {
		return response.Error(c, fiber.StatusBadRequest, "title and date are required")
	}
	s.TenantID = info.ID
	if s.ID == 0 {
		if err := h.db.WithContext(ctx).Create(&s).Error; err != nil {
			return response.Error(c, fiber.StatusBadRequest, err.Error())
		}
		return response.Created(c, s)
	}
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Save(&s).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, s)
}

func (h *Handler) ListEntries(c *fiber.Ctx) error {
	ctx := c.UserContext()
	q := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx))
	if sid := c.Query("session_id"); sid != "" {
		q = q.Where("session_id = ?", sid)
	}
	var list []Entry
	if err := q.Order("id ASC").Find(&list).Error; err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list)
}

func (h *Handler) CreateEntry(c *fiber.Ctx) error {
	ctx := c.UserContext()
	info, _ := tenant.FromContext(ctx)
	var e Entry
	if err := c.BodyParser(&e); err != nil || e.SessionID == 0 || e.MemberID == 0 || e.StrokeID == 0 {
		return response.Error(c, fiber.StatusBadRequest, "session_id, member_id, and stroke_id are required")
	}
	e.ID = 0
	e.TenantID = info.ID
	if ms, ok := swim.ParseTimeToMS(e.SeedTime); ok {
		e.SeedTimeMS = ms
		e.SeedTime = swim.FormatMSToTime(ms)
	} else {
		e.SeedTime = "NT"
		e.SeedTimeMS = 0
	}
	if err := h.db.WithContext(ctx).Create(&e).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.Created(c, e)
}

func (h *Handler) ListHeats(c *fiber.Ctx) error {
	ctx := c.UserContext()
	q := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Preload("Lanes", func(tx *gorm.DB) *gorm.DB {
		return tx.Order("lane_number ASC")
	})
	if sid := c.Query("session_id"); sid != "" {
		q = q.Where("session_id = ?", sid)
	}
	var list []Heat
	if err := q.Order("stroke_id ASC, heat_number ASC").Find(&list).Error; err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list)
}

func (h *Handler) CreateHeat(c *fiber.Ctx) error {
	ctx := c.UserContext()
	info, _ := tenant.FromContext(ctx)
	var req Heat
	if err := c.BodyParser(&req); err != nil || req.SessionID == 0 || req.StrokeID == 0 {
		return response.Error(c, fiber.StatusBadRequest, "session_id and stroke_id are required")
	}
	req.ID = 0
	req.TenantID = info.ID
	for i := range req.Lanes {
		req.Lanes[i].ID = 0
		req.Lanes[i].TenantID = info.ID
	}
	if err := h.db.WithContext(ctx).Create(&req).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.Created(c, req)
}

func (h *Handler) UpdateLane(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid lane id")
	}
	ctx := c.UserContext()
	var lane Lane
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).First(&lane, id).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "lane not found")
	}
	var body struct {
		ResultTime string `json:"result_time"`
		Status     string `json:"status"`
		CoachNotes string `json:"coach_notes"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid body")
	}
	if body.Status != "" {
		lane.Status = body.Status
	}
	if body.CoachNotes != "" {
		lane.CoachNotes = body.CoachNotes
	}
	if ms, ok := swim.ParseTimeToMS(body.ResultTime); ok && lane.Status == "OK" {
		lane.ResultTimeMS = ms
		lane.ResultTime = swim.FormatMSToTime(ms)
	} else if body.ResultTime != "" {
		lane.ResultTime = body.ResultTime
		lane.ResultTimeMS = 0
	}
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Save(&lane).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, lane)
}

func (h *Handler) CalculateRanks(c *fiber.Ctx) error {
	var body struct {
		SessionID uint64 `json:"session_id"`
		StrokeID  uint64 `json:"stroke_id"`
	}
	if err := c.BodyParser(&body); err != nil || body.SessionID == 0 || body.StrokeID == 0 {
		return response.Error(c, fiber.StatusBadRequest, "session_id and stroke_id are required")
	}
	ctx := c.UserContext()
	info, _ := tenant.FromContext(ctx)

	var lanes []Lane
	h.db.WithContext(ctx).
		Table("time_trial_lanes AS l").
		Joins("JOIN time_trial_heats h ON h.id = l.heat_id").
		Where("l.tenant_id = ? AND h.session_id = ? AND h.stroke_id = ?", info.ID, body.SessionID, body.StrokeID).
		Find(&lanes)

	sort.Slice(lanes, func(i, j int) bool {
		aValid := lanes[i].Status == "OK" && lanes[i].ResultTimeMS > 0
		bValid := lanes[j].Status == "OK" && lanes[j].ResultTimeMS > 0
		if aValid != bValid {
			return aValid
		}
		if !aValid && !bValid {
			return lanes[i].ID < lanes[j].ID
		}
		return lanes[i].ResultTimeMS < lanes[j].ResultTimeMS
	})

	rank := 1
	for i := range lanes {
		if lanes[i].Status == "OK" && lanes[i].ResultTimeMS > 0 {
			lanes[i].Rank = rank
			rank++
		} else {
			lanes[i].Rank = 0
		}
		h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Model(&Lane{}).Where("id = ?", lanes[i].ID).Update("rank", lanes[i].Rank)
	}
	return response.OK(c, lanes, "ranks calculated")
}
