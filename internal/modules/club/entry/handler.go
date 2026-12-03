package entry

import (
	"fmt"
	"math/rand"
	"time"

	"clickcore-api/internal/modules/club/member"
	"clickcore-api/internal/modules/tournament/meet"
	"clickcore-api/internal/modules/tournament/registration"
	"clickcore-api/internal/platform/tenant"
	"clickcore-api/internal/shared/response"
	"clickcore-api/internal/shared/swim"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type Handler struct {
	db *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }

func (h *Handler) ListPublishedMeets(c *fiber.Ctx) error {
	var meets []meet.Tournament
	if err := h.db.WithContext(c.UserContext()).
		Where("approval_status = ? AND is_active = true", "published").
		Order("event_start_date ASC, id DESC").
		Find(&meets).Error; err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, meets)
}

func (h *Handler) SubmitTeamEntry(c *fiber.Ctx) error {
	ctx := c.UserContext()
	info, ok := tenant.FromContext(ctx)
	if !ok {
		return response.Error(c, fiber.StatusForbidden, "missing club tenant context")
	}

	var req struct {
		TournamentID    uint64 `json:"tournament_id"`
		PIC             string `json:"pic"`
		Contact         string `json:"contact"`
		PaymentMethod   string `json:"payment_method"`
		SenderBankOwner string `json:"sender_bank_owner"`
		PaymentProofURL string `json:"payment_proof_url"`
		Entries         []struct {
			MemberID        uint64 `json:"member_id"`
			SwimmingEventID uint64 `json:"swimming_event_id"`
			TimeSeed        string `json:"time_seed"`
		} `json:"entries"`
	}
	if err := c.BodyParser(&req); err != nil || req.TournamentID == 0 || len(req.Entries) == 0 {
		return response.Error(c, fiber.StatusBadRequest, "tournament_id and entries are required")
	}

	var t meet.Tournament
	if err := h.db.WithContext(ctx).Where("id = ? AND approval_status = ?", req.TournamentID, "published").First(&t).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "published tournament not found")
	}

	var clubTenant struct {
		Name string
	}
	h.db.WithContext(ctx).Table("tenants").Select("name").Where("id = ?", info.ID).Scan(&clubTenant)

	code := fmt.Sprintf("REG-TEAM-%05d", rand.Intn(90000)+10000)
	participantCache := map[uint64]uint64{}

	err := h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, item := range req.Entries {
			pid, exists := participantCache[item.MemberID]
			if !exists {
				var m member.ClubMember
				if err := tx.Scopes(tenant.Scope(ctx)).First(&m, item.MemberID).Error; err != nil {
					return fmt.Errorf("club member %d not found", item.MemberID)
				}
				clubTid := info.ID
				p := registration.Participant{
					TenantID:     t.TenantID,
					AthleteID:    m.AthleteID,
					ClubTenantID: &clubTid,
					Name:         m.FullName,
					Gender:       m.Gender,
					Club:         clubTenant.Name,
					PIC:          req.PIC,
					Contact:      req.Contact,
					Email:        m.Email,
					BirthDate:    m.BirthDate,
				}
				if err := tx.Create(&p).Error; err != nil {
					return err
				}
				pid = p.ID
				participantCache[item.MemberID] = pid
			}

			seedStr := "NT"
			seedMS := 0
			if ms, ok := swim.ParseTimeToMS(item.TimeSeed); ok {
				seedMS = ms
				seedStr = swim.FormatMSToTime(ms)
			}

			reg := registration.Registration{
				TenantID:         t.TenantID,
				TournamentID:     t.ID,
				RegistrationCode: code,
				ParticipantID:    pid,
				SwimmingEventID:  item.SwimmingEventID,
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

	return response.Created(c, fiber.Map{
		"registration_code": code,
		"tournament":        t.Name,
		"entries_count":     len(req.Entries),
		"submitted_at":      time.Now().UTC(),
	})
}
