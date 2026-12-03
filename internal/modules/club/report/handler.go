package report

import (
	"encoding/json"
	"strconv"
	"time"

	"clickcore-api/internal/platform/tenant"
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type AthleteReport struct {
	ID                       uint64          `gorm:"primaryKey" json:"id"`
	TenantID                 uint64          `gorm:"index;not null" json:"tenant_id"`
	MemberID                 uint64          `gorm:"index;not null" json:"member_id"`
	ReportPeriod             string          `gorm:"size:100;not null" json:"report_period"`
	ReportDate               string          `gorm:"type:date;not null" json:"report_date"`
	PerformanceGrade         string          `gorm:"size:50;default:'A (Sangat Baik)'" json:"performance_grade"`
	ConsistencyScore         int             `gorm:"default:90" json:"consistency_score"`
	AttendanceRate           int             `gorm:"default:95" json:"attendance_rate"`
	PhysicalFitnessScore     int             `gorm:"default:88" json:"physical_fitness_score"`
	TechnicalDisciplineScore int             `gorm:"default:90" json:"technical_discipline_score"`
	CoachNotes               string          `gorm:"type:text" json:"coach_notes"`
	EvaluationDetails        json.RawMessage `gorm:"type:jsonb;default:'[]'" json:"evaluation_details"`
	EvaluatorName            string          `gorm:"size:150" json:"evaluator_name"`
	Status                   string          `gorm:"size:20;default:'published'" json:"status"`
	CreatedAt                time.Time       `json:"created_at"`
	UpdatedAt                time.Time       `json:"updated_at"`
}

func (AthleteReport) TableName() string { return "club_athlete_reports" }

type Handler struct {
	db *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }

func (h *Handler) List(c *fiber.Ctx) error {
	ctx := c.UserContext()
	q := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx))
	if mid := c.Query("member_id"); mid != "" {
		q = q.Where("member_id = ?", mid)
	}
	var list []AthleteReport
	if err := q.Order("report_date DESC, id DESC").Find(&list).Error; err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list)
}

func (h *Handler) Create(c *fiber.Ctx) error {
	ctx := c.UserContext()
	info, _ := tenant.FromContext(ctx)
	var r AthleteReport
	if err := c.BodyParser(&r); err != nil || r.MemberID == 0 || r.ReportPeriod == "" || r.ReportDate == "" {
		return response.Error(c, fiber.StatusBadRequest, "member_id, report_period, and report_date are required")
	}
	r.ID = 0
	r.TenantID = info.ID
	if len(r.EvaluationDetails) == 0 {
		r.EvaluationDetails = json.RawMessage(`[]`)
	}
	if err := h.db.WithContext(ctx).Create(&r).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.Created(c, r)
}

func (h *Handler) Update(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	ctx := c.UserContext()
	var existing AthleteReport
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).First(&existing, id).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "report not found")
	}
	var req AthleteReport
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid body")
	}
	req.ID = existing.ID
	req.TenantID = existing.TenantID
	req.CreatedAt = existing.CreatedAt
	if len(req.EvaluationDetails) == 0 {
		req.EvaluationDetails = existing.EvaluationDetails
	}
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Save(&req).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, req)
}

func (h *Handler) Delete(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	ctx := c.UserContext()
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Delete(&AthleteReport{}, id).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, nil, "report deleted")
}
