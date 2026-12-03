package coach

import (
	"strconv"
	"time"

	"clickcore-api/internal/platform/tenant"
	"clickcore-api/internal/shared/response"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type ClubCoach struct {
	ID                   uint64    `gorm:"primaryKey" json:"id"`
	TenantID             uint64    `gorm:"index;not null" json:"tenant_id"`
	UserID               *uint64   `json:"user_id,omitempty"`
	Name                 string    `gorm:"size:255;not null" json:"name"`
	Email                string    `gorm:"size:150" json:"email"`
	Phone                string    `gorm:"size:50" json:"phone"`
	RoleTitle            string    `gorm:"size:255;not null" json:"role_title"`
	LicenseBadge         string    `gorm:"size:255" json:"license_badge"`
	Experience           string    `gorm:"size:255" json:"experience"`
	Description          string    `gorm:"type:text" json:"description"`
	VerificationText     string    `gorm:"size:255" json:"verification_text"`
	PhotoURL             string    `gorm:"type:text" json:"photo_url"`
	HourlyRate           float64   `gorm:"default:100000" json:"hourly_rate"`
	AvailabilitySchedule string    `gorm:"type:text" json:"availability_schedule"`
	SortOrder            int       `gorm:"default:0" json:"sort_order"`
	IsActive             bool      `gorm:"default:true" json:"is_active"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

func (ClubCoach) TableName() string { return "club_coaches" }

type TrainingProgram struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	TenantID     uint64    `gorm:"index;not null" json:"tenant_id"`
	Category     string    `gorm:"size:100;not null" json:"category"`
	Title        string    `gorm:"size:255;not null" json:"title"`
	Subtitle     string    `gorm:"size:255" json:"subtitle"`
	AgeBadge     string    `gorm:"size:100" json:"age_badge"`
	PopularBadge string    `gorm:"size:100" json:"popular_badge"`
	Description  string    `gorm:"type:text" json:"description"`
	Features     string    `gorm:"type:text" json:"features"`
	Price        string    `gorm:"size:100" json:"price"`
	ImageURL     string    `gorm:"type:text" json:"image_url"`
	WATemplate   string    `gorm:"type:text" json:"wa_template"`
	SortOrder    int       `gorm:"default:0" json:"sort_order"`
	IsActive     bool      `gorm:"default:true" json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (TrainingProgram) TableName() string { return "club_training_programs" }

type Facility struct {
	ID          uint64    `gorm:"primaryKey" json:"id"`
	TenantID    uint64    `gorm:"index;not null" json:"tenant_id"`
	Title       string    `gorm:"size:255;not null" json:"title"`
	TagText     string    `gorm:"size:100" json:"tag_text"`
	Description string    `gorm:"type:text" json:"description"`
	SpecsText   string    `gorm:"size:255" json:"specs_text"`
	ImageURL    string    `gorm:"type:text" json:"image_url"`
	SortOrder   int       `gorm:"default:0" json:"sort_order"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (Facility) TableName() string { return "club_facilities" }

type Achievement struct {
	ID         uint64    `gorm:"primaryKey" json:"id"`
	TenantID   uint64    `gorm:"index;not null" json:"tenant_id"`
	Title      string    `gorm:"size:255;not null" json:"title"`
	Year       string    `gorm:"size:20;not null" json:"year"`
	MedalType  string    `gorm:"size:30;default:'gold'" json:"medal_type"`
	EventName  string    `gorm:"size:255" json:"event_name"`
	WinnerName string    `gorm:"size:255" json:"winner_name"`
	SortOrder  int       `gorm:"default:0" json:"sort_order"`
	IsActive   bool      `gorm:"default:true" json:"is_active"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (Achievement) TableName() string { return "club_achievements" }

type Testimonial struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	TenantID  uint64    `gorm:"index;not null" json:"tenant_id"`
	Name      string    `gorm:"size:255;not null" json:"name"`
	RoleTitle string    `gorm:"size:255;not null" json:"role_title"`
	Content   string    `gorm:"type:text;not null" json:"content"`
	Rating    int       `gorm:"default:5" json:"rating"`
	AvatarURL string    `gorm:"type:text" json:"avatar_url"`
	SortOrder int       `gorm:"default:0" json:"sort_order"`
	IsActive  bool      `gorm:"default:true" json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Testimonial) TableName() string { return "club_testimonials" }

type Handler struct {
	db *gorm.DB
}

func NewHandler(db *gorm.DB) *Handler { return &Handler{db: db} }

func (h *Handler) ListCoaches(c *fiber.Ctx) error {
	ctx := c.UserContext()
	var list []ClubCoach
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Order("sort_order ASC, id ASC").Find(&list).Error; err != nil {
		return response.Error(c, fiber.StatusInternalServerError, err.Error())
	}
	return response.OK(c, list)
}

func (h *Handler) SaveCoach(c *fiber.Ctx) error {
	ctx := c.UserContext()
	info, _ := tenant.FromContext(ctx)
	var req ClubCoach
	if err := c.BodyParser(&req); err != nil || req.Name == "" {
		return response.Error(c, fiber.StatusBadRequest, "name is required")
	}
	req.TenantID = info.ID
	if req.ID == 0 {
		if err := h.db.WithContext(ctx).Create(&req).Error; err != nil {
			return response.Error(c, fiber.StatusBadRequest, err.Error())
		}
		return response.Created(c, req)
	}
	if err := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Where("id = ?", req.ID).Updates(&req).Error; err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error())
	}
	return response.OK(c, req)
}

func (h *Handler) DeleteCoach(c *fiber.Ctx) error {
	return deleteScoped[ClubCoach](c, h.db)
}

func (h *Handler) UpdateSchedule(c *fiber.Ctx) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	var body struct {
		AvailabilitySchedule string `json:"availability_schedule"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid body")
	}
	ctx := c.UserContext()
	res := h.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Model(&ClubCoach{}).Where("id = ?", id).
		Update("availability_schedule", body.AvailabilitySchedule)
	if res.Error != nil || res.RowsAffected == 0 {
		return response.Error(c, fiber.StatusNotFound, "coach not found")
	}
	return response.OK(c, nil, "schedule updated")
}

// Generic tenant-scoped list/save/delete for club landing entities (programs, facilities, achievements, testimonials)

func ListScoped[T any](db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		var list []T
		if err := db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Order("sort_order ASC, id ASC").Find(&list).Error; err != nil {
			return response.Error(c, fiber.StatusInternalServerError, err.Error())
		}
		return response.OK(c, list)
	}
}

func SaveScoped[T any](db *gorm.DB, setTenant func(*T, uint64), getID func(*T) uint64) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := c.UserContext()
		info, _ := tenant.FromContext(ctx)
		var item T
		if err := c.BodyParser(&item); err != nil {
			return response.Error(c, fiber.StatusBadRequest, "invalid request body")
		}
		setTenant(&item, info.ID)
		if getID(&item) == 0 {
			if err := db.WithContext(ctx).Create(&item).Error; err != nil {
				return response.Error(c, fiber.StatusBadRequest, err.Error())
			}
			return response.Created(c, item)
		}
		if err := db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Where("id = ?", getID(&item)).Save(&item).Error; err != nil {
			return response.Error(c, fiber.StatusBadRequest, err.Error())
		}
		return response.OK(c, item)
	}
}

func DeleteScoped[T any](db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		return deleteScoped[T](c, db)
	}
}

func deleteScoped[T any](c *fiber.Ctx, db *gorm.DB) error {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "invalid id")
	}
	ctx := c.UserContext()
	var zero T
	res := db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Delete(&zero, id)
	if res.Error != nil {
		return response.Error(c, fiber.StatusBadRequest, res.Error.Error())
	}
	if res.RowsAffected == 0 {
		return response.Error(c, fiber.StatusNotFound, "record not found")
	}
	return response.OK(c, nil, "deleted")
}
