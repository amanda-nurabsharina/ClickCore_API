package core

import (
	"encoding/json"
	"time"
)

type Tenant struct {
	ID        uint64          `gorm:"primaryKey" json:"id"`
	Type      string          `gorm:"size:20;not null" json:"type"` // club | organizer
	Slug      string          `gorm:"size:100;uniqueIndex;not null" json:"slug"`
	Name      string          `gorm:"size:255;not null" json:"name"`
	LogoURL   string          `gorm:"type:text" json:"logo_url"`
	ThemeJSON json.RawMessage `gorm:"type:jsonb;default:'{}'" json:"theme_json"`
	Province  string          `gorm:"size:100" json:"province"`
	City      string          `gorm:"size:100" json:"city"`
	Status    string          `gorm:"size:20;default:'active'" json:"status"` // trial | active | suspended | archived
	Domains   []TenantDomain  `gorm:"foreignKey:TenantID" json:"domains,omitempty"`
	Entitlements []TenantEntitlement `gorm:"foreignKey:TenantID" json:"entitlements,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type TenantDomain struct {
	ID         uint64     `gorm:"primaryKey" json:"id"`
	TenantID   uint64     `gorm:"index;not null" json:"tenant_id"`
	Host       string     `gorm:"size:255;uniqueIndex;not null" json:"host"`
	IsPrimary  bool       `gorm:"default:false" json:"is_primary"`
	VerifiedAt *time.Time `json:"verified_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

type User struct {
	ID              uint64    `gorm:"primaryKey" json:"id"`
	Email           string    `gorm:"size:150;uniqueIndex;not null" json:"email"`
	Username        string    `gorm:"size:100;uniqueIndex" json:"username"`
	PasswordHash    string    `gorm:"size:255;not null" json:"-"`
	FullName        string    `gorm:"size:255;not null" json:"full_name"`
	Phone           string    `gorm:"size:50" json:"phone"`
	PhotoURL        string    `gorm:"type:text" json:"photo_url"`
	IsPlatformAdmin bool      `gorm:"default:false" json:"is_platform_admin"`
	Status          string    `gorm:"size:20;default:'active'" json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type Role struct {
	ID          uint64          `gorm:"primaryKey" json:"id"`
	TenantID    uint64          `gorm:"index;not null" json:"tenant_id"`
	Name        string          `gorm:"size:100;not null" json:"name"`
	Description string          `gorm:"size:255" json:"description"`
	Permissions json.RawMessage `gorm:"type:jsonb;not null;default:'[]'" json:"permissions"`
	IsSystem    bool            `gorm:"default:false" json:"is_system"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type TenantMembership struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	TenantID  uint64    `gorm:"index;not null" json:"tenant_id"`
	Tenant    *Tenant   `gorm:"foreignKey:TenantID" json:"tenant,omitempty"`
	UserID    uint64    `gorm:"index;not null" json:"user_id"`
	User      *User     `gorm:"foreignKey:UserID" json:"user,omitempty"`
	RoleID    uint64    `gorm:"not null" json:"role_id"`
	Role      *Role     `gorm:"foreignKey:RoleID" json:"role,omitempty"`
	Status    string    `gorm:"size:20;default:'active'" json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TenantEntitlement struct {
	ID           uint64          `gorm:"primaryKey" json:"id"`
	TenantID     uint64          `gorm:"index;not null" json:"tenant_id"`
	Product      string          `gorm:"size:30;not null" json:"product"` // club | tournament
	FeaturesJSON json.RawMessage `gorm:"type:jsonb;default:'{}'" json:"features_json"`
	ExpiresAt    *time.Time      `json:"expires_at,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

type RefreshToken struct {
	ID        uint64     `gorm:"primaryKey" json:"id"`
	UserID    uint64     `gorm:"index;not null" json:"user_id"`
	TenantID  *uint64    `json:"tenant_id,omitempty"`
	TokenHash string     `gorm:"size:64;uniqueIndex;not null" json:"-"`
	ExpiresAt time.Time  `json:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}
