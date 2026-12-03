package core

import (
	"context"
	"time"

	"clickcore-api/internal/platform/tenant"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) DB() *gorm.DB {
	return r.db
}

// --- Users & Auth (platform-level) ---

func (r *Repository) FindUserByIdentifier(ctx context.Context, identifier string) (*User, error) {
	var u User
	err := r.db.WithContext(ctx).
		Where("LOWER(email) = LOWER(?) OR LOWER(username) = LOWER(?)", identifier, identifier).
		First(&u).Error
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repository) FindUserByID(ctx context.Context, id uint64) (*User, error) {
	var u User
	if err := r.db.WithContext(ctx).First(&u, id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repository) CreateUser(ctx context.Context, u *User) error {
	return r.db.WithContext(ctx).Create(u).Error
}

func (r *Repository) ListUserMemberships(ctx context.Context, userID uint64) ([]TenantMembership, error) {
	var list []TenantMembership
	err := r.db.WithContext(ctx).
		Preload("Tenant").
		Preload("Role").
		Where("user_id = ? AND status = ?", userID, "active").
		Find(&list).Error
	return list, err
}

func (r *Repository) FindMembership(ctx context.Context, userID, tenantID uint64) (*TenantMembership, error) {
	var m TenantMembership
	err := r.db.WithContext(ctx).
		Preload("Tenant").
		Preload("Role").
		Where("user_id = ? AND tenant_id = ? AND status = ?", userID, tenantID, "active").
		First(&m).Error
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *Repository) CreateRefreshToken(ctx context.Context, rt *RefreshToken) error {
	return r.db.WithContext(ctx).Create(rt).Error
}

func (r *Repository) FindValidRefreshToken(ctx context.Context, tokenHash string) (*RefreshToken, error) {
	var rt RefreshToken
	err := r.db.WithContext(ctx).
		Where("token_hash = ? AND revoked_at IS NULL AND expires_at > ?", tokenHash, time.Now().UTC()).
		First(&rt).Error
	if err != nil {
		return nil, err
	}
	return &rt, nil
}

func (r *Repository) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&RefreshToken{}).
		Where("token_hash = ? AND revoked_at IS NULL", tokenHash).
		Update("revoked_at", &now).Error
}

// --- Tenants & Domains (platform/console) ---

func (r *Repository) ListTenants(ctx context.Context) ([]Tenant, error) {
	var list []Tenant
	err := r.db.WithContext(ctx).
		Preload("Domains").
		Preload("Entitlements").
		Order("id DESC").
		Find(&list).Error
	return list, err
}

func (r *Repository) FindTenantByID(ctx context.Context, id uint64) (*Tenant, error) {
	var t Tenant
	err := r.db.WithContext(ctx).
		Preload("Domains").
		Preload("Entitlements").
		First(&t, id).Error
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *Repository) FindTenantByHost(ctx context.Context, host string) (*Tenant, error) {
	var dom TenantDomain
	if err := r.db.WithContext(ctx).Where("LOWER(host) = LOWER(?)", host).First(&dom).Error; err != nil {
		return nil, err
	}
	return r.FindTenantByID(ctx, dom.TenantID)
}

func (r *Repository) CountStats(ctx context.Context) (map[string]int64, error) {
	var totalTenants, activeClubs, activeOrganizers, totalUsers int64
	r.db.WithContext(ctx).Model(&Tenant{}).Count(&totalTenants)
	r.db.WithContext(ctx).Model(&Tenant{}).Where("type = ? AND status IN ?", "club", []string{"active", "trial"}).Count(&activeClubs)
	r.db.WithContext(ctx).Model(&Tenant{}).Where("type = ? AND status IN ?", "organizer", []string{"active", "trial"}).Count(&activeOrganizers)
	r.db.WithContext(ctx).Model(&User{}).Count(&totalUsers)
	return map[string]int64{
		"total_tenants":     totalTenants,
		"active_clubs":      activeClubs,
		"active_organizers": activeOrganizers,
		"total_users":       totalUsers,
	}, nil
}

// --- Tenant-Scoped RBAC (enforces tenant.Scope) ---

func (r *Repository) ListRoles(ctx context.Context) ([]Role, error) {
	var list []Role
	err := r.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Order("id ASC").Find(&list).Error
	return list, err
}

func (r *Repository) FindRoleByID(ctx context.Context, id uint64) (*Role, error) {
	var role Role
	err := r.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).First(&role, id).Error
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *Repository) CreateRole(ctx context.Context, role *Role) error {
	info, ok := tenant.FromContext(ctx)
	if !ok || info.ID == 0 {
		return gorm.ErrInvalidData
	}
	role.TenantID = info.ID
	return r.db.WithContext(ctx).Create(role).Error
}

func (r *Repository) UpdateRole(ctx context.Context, role *Role) error {
	return r.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Save(role).Error
}

func (r *Repository) DeleteRole(ctx context.Context, id uint64) error {
	res := r.db.WithContext(ctx).Scopes(tenant.Scope(ctx)).Where("is_system = false").Delete(&Role{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *Repository) ListTenantMemberships(ctx context.Context) ([]TenantMembership, error) {
	var list []TenantMembership
	err := r.db.WithContext(ctx).
		Scopes(tenant.Scope(ctx)).
		Preload("User").
		Preload("Role").
		Order("id ASC").
		Find(&list).Error
	return list, err
}
