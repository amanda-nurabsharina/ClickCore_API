package athlete

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"clickcore-api/internal/shared/response"
	"clickcore-api/internal/shared/swim"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type Athlete struct {
	ID                  uint64    `gorm:"primaryKey" json:"id"`
	PublicSlug          string    `gorm:"size:160;uniqueIndex;not null" json:"public_slug"`
	FullName            string    `gorm:"size:255;not null" json:"full_name"`
	NormalizedName      string    `gorm:"size:255;not null" json:"-"`
	Gender              string    `gorm:"size:20;not null" json:"gender"`
	BirthDate           *string   `gorm:"type:date" json:"-"` // Never exposed in public Hub API (UU PDP)
	BirthYear           *int      `json:"birth_year,omitempty"`
	Nationality         string    `gorm:"size:10;default:'IDN'" json:"nationality"`
	Province            string    `gorm:"size:100" json:"province,omitempty"`
	PhotoURL            string    `gorm:"type:text" json:"photo_url,omitempty"`
	CurrentClubTenantID *uint64   `json:"current_club_tenant_id,omitempty"`
	PrivacyLevel        string    `gorm:"size:20;default:'public'" json:"privacy_level"`
	MergedIntoID        *uint64   `json:"merged_into_id,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

func (Athlete) TableName() string { return "athletes" }

var nonAlphaNum = regexp.MustCompile(`[^a-z0-9]+`)

func NormalizeName(name string) string {
	return strings.TrimSpace(strings.ToLower(strings.Join(strings.Fields(name), " ")))
}

func BuildEventKey(distance, stroke string) string {
	d := strings.ToUpper(strings.TrimSpace(distance))
	d = strings.ReplaceAll(d, " METER", "M")
	d = strings.ReplaceAll(d, " ", "")
	s := strings.ToUpper(strings.TrimSpace(stroke))
	s = strings.ReplaceAll(s, " ", "_")
	return d + "_" + s
}

// MatchOrCreate finds an existing global athlete or creates a new one.
func MatchOrCreate(ctx context.Context, db *gorm.DB, fullName, gender string, birthDate *string, clubTenantID *uint64) (*Athlete, error) {
	norm := NormalizeName(fullName)
	var existing Athlete
	q := db.WithContext(ctx).Where("normalized_name = ? AND gender = ? AND merged_into_id IS NULL", norm, gender)
	if birthDate != nil && *birthDate != "" {
		q = q.Where("birth_date = ?", *birthDate)
	}
	if err := q.First(&existing).Error; err == nil {
		return &existing, nil
	}

	slugBase := strings.Trim(nonAlphaNum.ReplaceAllString(norm, "-"), "-")
	if slugBase == "" {
		slugBase = "athlete"
	}
	slug := fmt.Sprintf("%s-%d", slugBase, time.Now().UnixNano()%1000000)

	var birthYear *int
	if birthDate != nil && len(*birthDate) >= 4 {
		if yr, err := strconv.Atoi((*birthDate)[:4]); err == nil {
			birthYear = &yr
		}
	}

	a := Athlete{
		PublicSlug:          slug,
		FullName:            strings.TrimSpace(fullName),
		NormalizedName:      norm,
		Gender:              gender,
		BirthDate:           birthDate,
		BirthYear:           birthYear,
		Nationality:         "IDN",
		CurrentClubTenantID: clubTenantID,
		PrivacyLevel:        "public",
	}
	if err := db.WithContext(ctx).Create(&a).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

type Handler struct {
	db *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }

func (h *Handler) PublicList(c *fiber.Ctx) error {
	ctx := c.UserContext()
	q := h.db.WithContext(ctx).Model(&Athlete{}).
		Where("merged_into_id IS NULL AND privacy_level != ?", "hidden")
	if s := strings.TrimSpace(c.Query("q")); s != "" {
		q = q.Where("full_name ILIKE ?", "%"+s+"%")
	}
	if g := c.Query("gender"); g != "" {
		q = q.Where("gender = ?", g)
	}
	var list []Athlete
	if err := q.Order("full_name ASC").Limit(50).Find(&list).Error; err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list)
}

func (h *Handler) PublicProfile(c *fiber.Ctx) error {
	slug := strings.TrimSpace(c.Params("slug"))
	ctx := c.UserContext()
	var a Athlete
	if err := h.db.WithContext(ctx).
		Where("public_slug = ? AND merged_into_id IS NULL AND privacy_level != ?", slug, "hidden").
		First(&a).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "athlete not found")
	}

	var clubName string
	if a.CurrentClubTenantID != nil {
		h.db.WithContext(ctx).Table("tenants").Select("name").Where("id = ?", *a.CurrentClubTenantID).Scan(&clubName)
	}

	var bestTimes []map[string]any
	h.db.WithContext(ctx).Raw(`
		SELECT DISTINCT ON (event_key, pool_length)
			id, event_key, distance_m, stroke, pool_length, age_group, time_ms, wa_points, swum_at
		FROM swim_results
		WHERE athlete_id = ? AND is_official = true AND is_public = true AND status = 'OK' AND time_ms > 0
		ORDER BY event_key, pool_length, time_ms ASC
	`, a.ID).Scan(&bestTimes)

	var history []map[string]any
	h.db.WithContext(ctx).Table("swim_results").
		Where("athlete_id = ? AND is_public = true", a.ID).
		Order("swum_at DESC, id DESC").
		Limit(100).
		Find(&history)

	return response.OK(c, fiber.Map{
		"athlete":    a,
		"club_name":  clubName,
		"best_times": bestTimes,
		"history":    history,
	})
}

// SyncTournamentResults publishes verified tournament results into global swim_results for Hub rankings & athlete profiles.
func (h *Handler) SyncTournamentResults(c *fiber.Ctx) error {
	tid, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid tournament id")
	}
	ctx := c.UserContext()

	var tour struct {
		ID             uint64
		TenantID       uint64
		PoolLength     string
		EventStartDate *string
		ApprovalStatus string
	}
	if err := h.db.WithContext(ctx).Table("tournaments").Where("id = ?", tid).First(&tour).Error; err != nil {
		return response.Error(c, fiber.StatusNotFound, "tournament not found")
	}
	if tour.ApprovalStatus != "published" {
		return response.Error(c, fiber.StatusBadRequest, "tournament must be published in Hub first")
	}

	var rows []struct {
		RegID         uint64
		ParticipantID uint64
		AthleteID     *uint64
		ClubTenantID  *uint64
		Name          string
		Gender        string
		BirthDate     *string
		AgeGroup      string
		Distance      string
		Stroke        string
		RaceResultMS  int
		Rank          int
		FinalResultMS int
		FinalRank     int
	}
	h.db.WithContext(ctx).Raw(`
		SELECT r.id AS reg_id, p.id AS participant_id, p.athlete_id, p.club_tenant_id,
		       p.name, p.gender, p.birth_date, e.age_group, e.distance, e.stroke,
		       r.race_result_ms, r.rank, r.final_result_ms, r.final_rank
		FROM registrations r
		JOIN participants p ON p.id = r.participant_id
		JOIN swimming_events e ON e.id = r.swimming_event_id
		WHERE r.tournament_id = ? AND r.is_active = true AND (r.race_result_ms > 0 OR r.final_result_ms > 0)
	`, tid).Scan(&rows)

	swumAt := time.Now().UTC().Format("2006-01-02")
	if tour.EventStartDate != nil && *tour.EventStartDate != "" {
		swumAt = (*tour.EventStartDate)[:10]
	}

	synced := 0
	for _, r := range rows {
		var athID uint64
		if r.AthleteID != nil && *r.AthleteID > 0 {
			athID = *r.AthleteID
		} else {
			ath, err := MatchOrCreate(ctx, h.db, r.Name, r.Gender, r.BirthDate, r.ClubTenantID)
			if err != nil {
				continue
			}
			athID = ath.ID
			h.db.WithContext(ctx).Table("participants").Where("id = ?", r.ParticipantID).Update("athlete_id", athID)
		}

		timeMS := r.RaceResultMS
		rank := r.Rank
		round := "preliminary"
		if r.FinalResultMS > 0 {
			timeMS = r.FinalResultMS
			rank = r.FinalRank
			round = "final"
		}
		distM := parseDistanceMeters(r.Distance)
		evKey := BuildEventKey(r.Distance, r.Stroke)

		var baseMS int
		h.db.WithContext(ctx).Table("point_base_times").
			Select("base_time_ms").
			Where("event_key = ? AND pool_length = ? AND gender = ?", evKey, tour.PoolLength, r.Gender).
			Order("season_year DESC").
			Limit(1).
			Scan(&baseMS)
		pts := swim.WorldAquaticsPoints(baseMS, timeMS)

		// Idempotent upsert by (source='tournament', source_id=reg_id)
		var existingID uint64
		h.db.WithContext(ctx).Table("swim_results").
			Select("id").
			Where("source = 'tournament' AND source_id = ?", r.RegID).
			Scan(&existingID)
		if existingID == 0 {
			h.db.WithContext(ctx).Exec(`
				INSERT INTO swim_results (athlete_id, source, source_id, tenant_id, event_key, distance_m, stroke, pool_length, gender, age_group, time_ms, round, rank, wa_points, status, swum_at, is_official, is_public)
				VALUES (?, 'tournament', ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'OK', ?, true, true)
			`, athID, r.RegID, tour.TenantID, evKey, distM, r.Stroke, tour.PoolLength, r.Gender, r.AgeGroup, timeMS, round, rank, pts, swumAt)
			synced++
		}
	}

	return response.OK(c, fiber.Map{"synced_results": synced}, "tournament results synced to ClickCore Hub")
}

// ConsoleMerge merges duplicate athlete source_id into target_id.
func (h *Handler) ConsoleMerge(c *fiber.Ctx) error {
	var body struct {
		SourceID uint64 `json:"source_id"`
		TargetID uint64 `json:"target_id"`
	}
	if err := c.BodyParser(&body); err != nil || body.SourceID == 0 || body.TargetID == 0 || body.SourceID == body.TargetID {
		return response.Error(c, fiber.StatusBadRequest, "valid source_id and target_id required")
	}
	ctx := c.UserContext()
	err := h.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		tx.Table("swim_results").Where("athlete_id = ?", body.SourceID).Update("athlete_id", body.TargetID)
		tx.Table("club_members").Where("athlete_id = ?", body.SourceID).Update("athlete_id", body.TargetID)
		tx.Table("participants").Where("athlete_id = ?", body.SourceID).Update("athlete_id", body.TargetID)
		return tx.Table("athletes").Where("id = ?", body.SourceID).Update("merged_into_id", body.TargetID).Error
	})
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, nil, "athletes merged")
}

func parseDistanceMeters(raw string) int {
	digits := ""
	for _, ch := range raw {
		if ch >= '0' && ch <= '9' {
			digits += string(ch)
		}
	}
	n, _ := strconv.Atoi(digits)
	if n == 0 {
		return 50
	}
	return n
}
