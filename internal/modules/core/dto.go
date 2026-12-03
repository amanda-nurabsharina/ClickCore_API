package core

import "encoding/json"

type LoginRequest struct {
	Identifier string `json:"identifier"` // email or username
	Password   string `json:"password"`
	TenantID   uint64 `json:"tenant_id,omitempty"`
}

type SwitchTenantRequest struct {
	TenantID uint64 `json:"tenant_id"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token,omitempty"`
}

type CreateTenantRequest struct {
	Type           string   `json:"type"` // club | organizer
	Slug           string   `json:"slug"`
	Name           string   `json:"name"`
	Province       string   `json:"province"`
	City           string   `json:"city"`
	Status         string   `json:"status,omitempty"`
	Products       []string `json:"products,omitempty"` // ["club"], ["tournament"], or both
	AdminEmail     string   `json:"admin_email,omitempty"`
	AdminName      string   `json:"admin_name,omitempty"`
	AdminPassword  string   `json:"admin_password,omitempty"`
}

type UpdateTenantRequest struct {
	Name      *string          `json:"name,omitempty"`
	LogoURL   *string          `json:"logo_url,omitempty"`
	ThemeJSON *json.RawMessage `json:"theme_json,omitempty"`
	Province  *string          `json:"province,omitempty"`
	City      *string          `json:"city,omitempty"`
	Status    *string          `json:"status,omitempty"`
}

type AddDomainRequest struct {
	Host      string `json:"host"`
	IsPrimary bool   `json:"is_primary"`
}

type UpsertEntitlementRequest struct {
	Product      string          `json:"product"` // club | tournament
	FeaturesJSON json.RawMessage `json:"features_json,omitempty"`
	ExpiresAt    *string         `json:"expires_at,omitempty"` // RFC3339 or empty
}

type SaveRoleRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

type MembershipSummary struct {
	TenantID   uint64 `json:"tenant_id"`
	TenantSlug string `json:"tenant_slug"`
	TenantName string `json:"tenant_name"`
	TenantType string `json:"tenant_type"`
	RoleName   string `json:"role_name"`
}

type AuthResponse struct {
	AccessToken  string              `json:"access_token"`
	User         User                `json:"user"`
	ActiveTenant *Tenant             `json:"active_tenant,omitempty"`
	Memberships  []MembershipSummary `json:"memberships"`
}
