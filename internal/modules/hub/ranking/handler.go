package ranking

import (
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type Handler struct {
	db *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }

func (h *Handler) PublicRankings(c *fiber.Ctx) error {
	eventKey := c.Query("event_key", "50M_FREESTYLE")
	poolLength := c.Query("pool_length", "50M")
	gender := c.Query("gender", "PUTRA")
	ageGroup := c.Query("age_group")
	province := c.Query("province")

	query := `
		SELECT * FROM (
			SELECT DISTINCT ON (sr.athlete_id)
				sr.athlete_id, a.public_slug, a.full_name, a.birth_year, a.province,
				t.name AS club_name, sr.event_key, sr.pool_length, sr.gender, sr.age_group,
				sr.time_ms, sr.wa_points, sr.swum_at
			FROM swim_results sr
			JOIN athletes a ON a.id = sr.athlete_id
			LEFT JOIN tenants t ON t.id = a.current_club_tenant_id
			WHERE sr.is_official = true AND sr.is_public = true AND sr.status = 'OK' AND sr.time_ms > 0
			  AND a.merged_into_id IS NULL AND a.privacy_level != 'hidden'
			  AND sr.event_key = ? AND sr.pool_length = ? AND sr.gender = ?
	`
	args := []any{eventKey, poolLength, gender}

	if ageGroup != "" {
		query += " AND sr.age_group = ?"
		args = append(args, ageGroup)
	}
	if province != "" {
		query += " AND a.province = ?"
		args = append(args, province)
	}

	query += `
			ORDER BY sr.athlete_id, sr.time_ms ASC
		) ranked
		ORDER BY time_ms ASC
		LIMIT 100
	`

	var rows []map[string]any
	if err := h.db.WithContext(c.UserContext()).Raw(query, args...).Scan(&rows).Error; err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, rows)
}

func (h *Handler) PublicRecords(c *fiber.Ctx) error {
	var rows []map[string]any
	q := h.db.WithContext(c.UserContext()).
		Table("swim_records r").
		Select("r.*, a.full_name AS athlete_name, a.public_slug AS athlete_slug").
		Joins("JOIN athletes a ON a.id = r.athlete_id")
	if scope := c.Query("scope"); scope != "" {
		q = q.Where("r.scope = ?", scope)
	}
	if pool := c.Query("pool_length"); pool != "" {
		q = q.Where("r.pool_length = ?", pool)
	}
	q.Order("r.event_key ASC, r.age_group ASC").Find(&rows)
	return response.OK(c, rows)
}
