package registration

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"clickcore-api/internal/modules/tournament/event"
	"clickcore-api/internal/modules/tournament/meet"
	"clickcore-api/internal/platform/tenant"
	"clickcore-api/internal/shared/response"
	"clickcore-api/internal/shared/swim"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type Participant struct {
	ID                  uint64    `gorm:"primaryKey" json:"id"`
	TenantID            uint64    `gorm:"index;not null" json:"tenant_id"`
	AthleteID           *uint64   `json:"athlete_id,omitempty"`
	ClubTenantID        *uint64   `json:"club_tenant_id,omitempty"`
	Name                string    `gorm:"size:255;not null" json:"name"`
	Gender              string    `gorm:"size:20;not null" json:"gender"`
	Club                string    `gorm:"size:255;not null" json:"club"`
	PIC                 string    `gorm:"size:150" json:"pic"`
	Contact             string    `gorm:"size:50" json:"contact"`
	Email               string    `gorm:"size:150" json:"email"`
	BirthDate           *string   `gorm:"type:date" json:"birth_date,omitempty"`
	AgeGroup            string    `gorm:"size:50" json:"age_group"`
	VerificationDocType string    `gorm:"size:100;default:'Akte Kelahiran'" json:"verification_doc_type"`
	VerificationDocURL  string    `gorm:"type:text" json:"verification_doc_url"`
	IsActive            bool      `gorm:"default:true" json:"is_active"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

func (Participant) TableName() string { return "participants" }

type Registration struct {
	ID               uint64               `gorm:"primaryKey" json:"id"`
	TenantID         uint64               `gorm:"index;not null" json:"tenant_id"`
	TournamentID     uint64               `gorm:"index;not null" json:"tournament_id"`
	RegistrationCode string               `gorm:"size:50;index;not null" json:"registration_code"`
	ParticipantID    uint64               `gorm:"index;not null" json:"participant_id"`
	Participant      *Participant         `gorm:"foreignKey:ParticipantID" json:"participant,omitempty"`
	SwimmingEventID  uint64               `gorm:"index;not null" json:"swimming_event_id"`
	SwimmingEvent    *event.SwimmingEvent `gorm:"foreignKey:SwimmingEventID" json:"swimming_event,omitempty"`
	TimeSeed         string               `gorm:"size:50;default:'NT'" json:"time_seed"`
	TimeSeedMS       int                  `gorm:"default:0" json:"time_seed_ms"`
	HeatNumber       int                  `gorm:"default:0" json:"heat_number"`
	LineNumber       int                  `gorm:"default:0" json:"line_number"`
	PaymentStatus    string               `gorm:"size:30;default:'pending'" json:"payment_status"`
	PaymentMethod    string               `gorm:"size:100;default:'Transfer Bank'" json:"payment_method"`
	SenderBankOwner  string               `gorm:"size:255" json:"sender_bank_owner"`
	PaymentProofURL  string               `gorm:"type:text" json:"payment_proof_url"`
	RaceResultTime   string               `gorm:"size:50" json:"race_result_time"`
	RaceResultMS     int                  `gorm:"default:0" json:"race_result_ms"`
	Rank             int                  `gorm:"default:0" json:"rank"`
	FinalHeatNumber  int                  `gorm:"default:0" json:"final_heat_number"`
	FinalLineNumber  int                  `gorm:"default:0" json:"final_line_number"`
	FinalResultTime  string               `gorm:"size:50" json:"final_result_time"`
	FinalResultMS    int                  `gorm:"default:0" json:"final_result_ms"`
	FinalRank        int                  `gorm:"default:0" json:"final_rank"`
	IsFinalist       bool                 `gorm:"default:false" json:"is_finalist"`
	IsAdditional     bool                 `gorm:"default:false" json:"is_additional"`
	IsActive         bool                 `gorm:"default:true" json:"is_active"`
	CreatedAt        time.Time            `json:"created_at"`
	UpdatedAt        time.Time            `json:"updated_at"`
}

func (Registration) TableName() string { return "registrations" }

type Handler struct {
	db *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }

func (h *Handler) List(c *fiber.Ctx) error {
	ctx := c.UserContext()
	q := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).
		Preload("Participant").
		Preload("SwimmingEvent")
	if tid := c.Query("tournament_id"); tid != "" {
		q = q.Where("tournament_id = ?", tid)
	}
	if status := c.Query("payment_status"); status != "" {
		q = q.Where("payment_status = ?", status)
	}
	var list []Registration
	if err := q.Order("id DESC").Find(&list).Error; err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list)
}

func (h *Handler) VerifyPayment(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	var body struct {
		Status string `json:"status"` // verified | rejected | pending
	}
	if err := c.BodyParser(&body); err != nil || body.Status == "" {
		return response.Error(c, fiber.StatusBadRequest, "status is required")
	}
	ctx := c.UserContext()
	res := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Model(&Registration{}).
		Where("id = ?", id).
		Update("payment_status", body.Status)
	if res.Error != nil || res.RowsAffected == 0 {
		return response.Error(c, fiber.StatusNotFound, "registration not found")
	}
	return response.OK(c, fiber.Map{"id": id, "payment_status": body.Status})
}

func (h *Handler) SetActive(active bool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		id, err := strconv.ParseUint(c.Params("id"), 10, 64)
		if err != nil {
			return response.Error(c, fiber.StatusBadRequest, "invalid id")
		}
		ctx := c.UserContext()
		res := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Model(&Registration{}).
			Where("id = ?", id).
			Update("is_active", active)
		if res.Error != nil || res.RowsAffected == 0 {
			return response.Error(c, fiber.StatusNotFound, "registration not found")
		}
		return response.OK(c, fiber.Map{"id": id, "is_active": active})
	}
}

// PublicRegister allows public athletes/clubs to register for a published tournament.
func (h *Handler) PublicRegister(c *fiber.Ctx) error {
	slug := strings.ToLower(strings.TrimSpace(c.Params("slug")))
	var t meet.Tournament
	if err := h.db.WithContext(c.UserContext()).Where("slug = ? AND approval_status = ?", slug, "published").First(&t).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "tournament not found or not published")
	}

	var req struct {
		Name            string `json:"name"`
		Gender          string `json:"gender"`
		Club            string `json:"club"`
		PIC             string `json:"pic"`
		Contact         string `json:"contact"`
		Email           string `json:"email"`
		BirthDate       string `json:"birth_date"`
		AgeGroup        string `json:"age_group"`
		PaymentMethod   string `json:"payment_method"`
		SenderBankOwner string `json:"sender_bank_owner"`
		PaymentProofURL string `json:"payment_proof_url"`
		Events          []struct {
			SwimmingEventID uint64 `json:"swimming_event_id"`
			TimeSeed        string `json:"time_seed"`
		} `json:"events"`
	}
	if err := c.BodyParser(&req); err != nil || req.Name == "" || len(req.Events) == 0 {
		return response.Error(c, fiber.StatusBadRequest, "name and at least one event are required")
	}

	code := fmt.Sprintf("REG-%s-%05d", strings.ToUpper(t.Slug[:min(4, len(t.Slug))]), rand.Intn(90000)+10000)
	var birthPtr *string
	if req.BirthDate != "" {
		birthPtr = &req.BirthDate
	}

	err := h.db.WithContext(c.UserContext()).Transaction(func(tx *gorm.DB) error {
		p := Participant{
			TenantID:  t.TenantID,
			Name:      req.Name,
			Gender:    req.Gender,
			Club:      req.Club,
			PIC:       req.PIC,
			Contact:   req.Contact,
			Email:     req.Email,
			BirthDate: birthPtr,
			AgeGroup:  req.AgeGroup,
		}
		if err := tx.Create(&p).Error; err != nil {
			return err
		}
		for _, ev := range req.Events {
			seedStr := "NT"
			seedMS := 0
			if ms, ok := swim.ParseTimeToMS(ev.TimeSeed); ok {
				seedMS = ms
				seedStr = swim.FormatMSToTime(ms)
			}
			reg := Registration{
				TenantID:         t.TenantID,
				TournamentID:     t.ID,
				RegistrationCode: code,
				ParticipantID:    p.ID,
				SwimmingEventID:  ev.SwimmingEventID,
				TimeSeed:         seedStr,
				TimeSeedMS:       seedMS,
				PaymentStatus:    "pending",
				PaymentMethod:    req.PaymentMethod,
				SenderBankOwner:  req.SenderBankOwner,
				PaymentProofURL:  req.PaymentProofURL,
			}
			if err := tx.Create(&reg).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.Created(c, fiber.Map{"registration_code": code, "tournament": t.Name})
}

func (h *Handler) CheckStatus(c *fiber.Ctx) error {
	code := strings.TrimSpace(c.Params("code"))
	var regs []Registration
	if err := h.db.WithContext(c.UserContext()).
		Preload("Participant").
		Preload("SwimmingEvent").
		Where("registration_code = ?", code).
		Find(&regs).Error; err != nil || len(regs) == 0 {
		return response.Error(c, fiber.StatusNotFound, "registration code not found")
	}
	return response.OK(c, regs)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
