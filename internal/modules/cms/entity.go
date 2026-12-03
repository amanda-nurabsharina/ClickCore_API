package cms

import (
	"encoding/json"
	"time"
)

type Site struct {
	ID                uint64          `gorm:"primaryKey" json:"id"`
	OwnerType         string          `gorm:"size:20;not null" json:"owner_type"` // tenant | tournament | platform
	OwnerID           uint64          `gorm:"not null" json:"owner_id"`
	AppName           string          `gorm:"size:255" json:"app_name"`
	AppTagline        string          `gorm:"size:255" json:"app_tagline"`
	LogoURL           string          `gorm:"type:text" json:"logo_url"`
	WANumber          string          `gorm:"size:50" json:"wa_number"`
	DefaultWATemplate string          `gorm:"type:text" json:"default_wa_template"`
	FooterDescription string          `gorm:"type:text" json:"footer_description"`
	FooterText        string          `gorm:"type:text" json:"footer_text"`
	Email             string          `gorm:"size:150" json:"email"`
	Address           string          `gorm:"type:text" json:"address"`
	SocialJSON        json.RawMessage `gorm:"type:jsonb;default:'{}'" json:"social_json"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

func (Site) TableName() string { return "cms_sites" }

type Menu struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	OwnerType string    `gorm:"size:20;not null" json:"owner_type"`
	OwnerID   uint64    `gorm:"not null" json:"owner_id"`
	ParentID  *uint64   `json:"parent_id,omitempty"`
	Name      string    `gorm:"size:100;not null" json:"name"`
	Slug      string    `gorm:"size:150;not null" json:"slug"`
	URL       string    `gorm:"size:255;not null" json:"url"`
	SortOrder int       `gorm:"default:0" json:"sort_order"`
	Icon      string    `gorm:"size:50" json:"icon"`
	IsVisible bool      `gorm:"default:true" json:"is_visible"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Menu) TableName() string { return "cms_menus" }

type Banner struct {
	ID               uint64    `gorm:"primaryKey" json:"id"`
	OwnerType        string    `gorm:"size:20;not null" json:"owner_type"`
	OwnerID          uint64    `gorm:"not null" json:"owner_id"`
	Title            string    `gorm:"size:255;not null" json:"title"`
	BadgeText        string    `gorm:"size:150" json:"badge_text"`
	Description      string    `gorm:"type:text" json:"description"`
	ImageURL         string    `gorm:"type:text;not null" json:"image_url"`
	CTAPrimaryText   string    `gorm:"size:100" json:"cta_primary_text"`
	CTAPrimaryURL    string    `gorm:"size:255" json:"cta_primary_url"`
	CTASecondaryText string    `gorm:"size:100" json:"cta_secondary_text"`
	CTASecondaryURL  string    `gorm:"size:255" json:"cta_secondary_url"`
	SortOrder        int       `gorm:"default:0" json:"sort_order"`
	Status           string    `gorm:"size:20;default:'published'" json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (Banner) TableName() string { return "cms_banners" }

type Section struct {
	ID             uint64          `gorm:"primaryKey" json:"id"`
	OwnerType      string          `gorm:"size:20;not null" json:"owner_type"`
	OwnerID        uint64          `gorm:"not null" json:"owner_id"`
	PageSlug       string          `gorm:"size:100;default:'homepage'" json:"page_slug"`
	SectionCode    string          `gorm:"size:100;not null" json:"section_code"`
	SectionType    string          `gorm:"size:50;default:'custom'" json:"section_type"`
	BadgeText      string          `gorm:"size:150" json:"badge_text"`
	Title          string          `gorm:"size:255;not null" json:"title"`
	Description    string          `gorm:"type:text" json:"description"`
	ContentPayload json.RawMessage `gorm:"type:jsonb;default:'{}'" json:"content_payload"`
	SortOrder      int             `gorm:"default:0" json:"sort_order"`
	IsPublished    bool            `gorm:"default:true" json:"is_published"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

func (Section) TableName() string { return "cms_sections" }
