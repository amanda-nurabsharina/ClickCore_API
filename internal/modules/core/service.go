package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"clickcore-api/internal/platform/auth"
	"clickcore-api/internal/platform/config"

	"gorm.io/gorm"
)

var (
	ErrInvalidCredentials = errors.New("invalid email/username or password")
	ErrForbiddenTenant    = errors.New("user does not belong to requested tenant")
	ErrInvalidSlug        = errors.New("invalid or reserved tenant slug")
)

var slugRegex = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,48}[a-z0-9]$`)

var reservedSlugs = map[string]bool{
	"www": true, "api": true, "club": true, "event": true, "console": true,
	"media": true, "admin": true, "app": true, "mail": true, "hub": true,
	"status": true, "docs": true, "blog": true, "help": true,
}

type Service struct {
	repo *Repository
	cfg  *config.Config
}

func NewService(repo *Repository, cfg *config.Config) *Service {
	return &Service{repo: repo, cfg: cfg}
}

func (s *Service) Login(ctx context.Context, req LoginRequest) (*AuthResponse, string, error) {
	if s.repo.DB() == nil {
		return nil, "", errors.New("database unavailable")
	}

	user, err := s.repo.FindUserByIdentifier(ctx, strings.TrimSpace(req.Identifier))
	if err != nil || user.Status != "active" {
		return nil, "", ErrInvalidCredentials
	}
	if !auth.VerifyPassword(user.PasswordHash, req.Password) {
		return nil, "", ErrInvalidCredentials
	}

	return s.issueSessionForUser(ctx, user, req.TenantID)
}

func (s *Service) SwitchTenant(ctx context.Context, userID uint64, tenantID uint64) (*AuthResponse, string, error) {
	user, err := s.repo.FindUserByID(ctx, userID)
	if err != nil || user.Status != "active" {
		return nil, "", ErrInvalidCredentials
	}
	return s.issueSessionForUser(ctx, user, tenantID)
}

func (s *Service) Refresh(ctx context.Context, rawRefresh string) (*AuthResponse, string, error) {
	if rawRefresh == "" {
		return nil, "", ErrInvalidCredentials
	}
	hash := auth.HashToken(rawRefresh)
	rt, err := s.repo.FindValidRefreshToken(ctx, hash)
	if err != nil {
		return nil, "", ErrInvalidCredentials
	}
	_ = s.repo.RevokeRefreshToken(ctx, hash)

	user, err := s.repo.FindUserByID(ctx, rt.UserID)
	if err != nil || user.Status != "active" {
		return nil, "", ErrInvalidCredentials
	}
	var tid uint64
	if rt.TenantID != nil {
		tid = *rt.TenantID
	}
	return s.issueSessionForUser(ctx, user, tid)
}

func (s *Service) Logout(ctx context.Context, rawRefresh string) {
	if rawRefresh == "" {
		return
	}
	_ = s.repo.RevokeRefreshToken(ctx, auth.HashToken(rawRefresh))
}

func (s *Service) Me(ctx context.Context, userID uint64) (*User, []MembershipSummary, error) {
	user, err := s.repo.FindUserByID(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	mems, err := s.repo.ListUserMemberships(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	return user, toMembershipSummaries(mems), nil
}

func (s *Service) issueSessionForUser(ctx context.Context, user *User, requestedTenantID uint64) (*AuthResponse, string, error) {
	mems, err := s.repo.ListUserMemberships(ctx, user.ID)
	if err != nil {
		return nil, "", err
	}

	var activeMem *TenantMembership
	var activeTenant *Tenant
	if requestedTenantID > 0 {
		for i := range mems {
			if mems[i].TenantID == requestedTenantID {
				activeMem = &mems[i]
				activeTenant = mems[i].Tenant
				break
			}
		}
		if activeMem == nil && !user.IsPlatformAdmin {
			return nil, "", ErrForbiddenTenant
		}
		if activeTenant == nil && user.IsPlatformAdmin {
			t, err := s.repo.FindTenantByID(ctx, requestedTenantID)
			if err != nil {
				return nil, "", err
			}
			activeTenant = t
		}
	} else if len(mems) > 0 {
		activeMem = &mems[0]
		activeTenant = mems[0].Tenant
	}

	claims := auth.Claims{
		UserID:          user.ID,
		Email:           user.Email,
		FullName:        user.FullName,
		IsPlatformAdmin: user.IsPlatformAdmin,
	}
	if activeTenant != nil {
		claims.TenantID = activeTenant.ID
		claims.TenantSlug = activeTenant.Slug
		claims.TenantType = activeTenant.Type
	}
	if activeMem != nil && activeMem.Role != nil {
		claims.Role = activeMem.Role.Name
		var perms []string
		_ = json.Unmarshal(activeMem.Role.Permissions, &perms)
		claims.Permissions = perms
	} else if user.IsPlatformAdmin {
		claims.Role = "Platform Admin"
		claims.Permissions = []string{"*"}
	}

	accessToken, err := auth.GenerateAccessToken(s.cfg.JWTAccessSecret, s.cfg.JWTAccessTTLMin, claims)
	if err != nil {
		return nil, "", err
	}

	rawRefresh, hashRefresh, err := auth.GenerateRefreshToken()
	if err != nil {
		return nil, "", err
	}
	var tidPtr *uint64
	if claims.TenantID > 0 {
		tid := claims.TenantID
		tidPtr = &tid
	}
	_ = s.repo.CreateRefreshToken(ctx, &RefreshToken{
		UserID:    user.ID,
		TenantID:  tidPtr,
		TokenHash: hashRefresh,
		ExpiresAt: time.Now().UTC().Add(time.Duration(s.cfg.JWTRefreshTTLMin) * time.Minute),
	})

	return &AuthResponse{
		AccessToken:  accessToken,
		User:         *user,
		ActiveTenant: activeTenant,
		Memberships:  toMembershipSummaries(mems),
	}, rawRefresh, nil
}

// --- Console Tenant Management ---

func (s *Service) ListTenants(ctx context.Context) ([]Tenant, error) {
	return s.repo.ListTenants(ctx)
}

func (s *Service) GetTenant(ctx context.Context, id uint64) (*Tenant, error) {
	return s.repo.FindTenantByID(ctx, id)
}

func (s *Service) CreateTenant(ctx context.Context, req CreateTenantRequest) (*Tenant, error) {
	slug := strings.ToLower(strings.TrimSpace(req.Slug))
	if !slugRegex.MatchString(slug) || reservedSlugs[slug] {
		return nil, ErrInvalidSlug
	}
	if req.Type != "club" && req.Type != "organizer" {
		return nil, errors.New("type must be 'club' or 'organizer'")
	}
	status := req.Status
	if status == "" {
		status = "active"
	}

	var created Tenant
	err := s.repo.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		created = Tenant{
			Type:      req.Type,
			Slug:      slug,
			Name:      strings.TrimSpace(req.Name),
			Province:  req.Province,
			City:      req.City,
			Status:    status,
			ThemeJSON: json.RawMessage(`{"primary":"#0284c7"}`),
		}
		if err := tx.Create(&created).Error; err != nil {
			return err
		}

		// Primary subdomain: {slug}.{club_base_domain}
		host := fmt.Sprintf("%s.%s", slug, s.GetClubBaseDomain(ctx))
		now := time.Now().UTC()
		if err := tx.Create(&TenantDomain{
			TenantID:   created.ID,
			Host:       host,
			IsPrimary:  true,
			VerifiedAt: &now,
		}).Error; err != nil {
			return err
		}

		// Default system roles
		adminRole := Role{
			TenantID:    created.ID,
			Name:        "Tenant Admin",
			Description: "Full access within this organization",
			Permissions: json.RawMessage(`["*"]`),
			IsSystem:    true,
		}
		if err := tx.Create(&adminRole).Error; err != nil {
			return err
		}

		// Entitlements
		products := req.Products
		if len(products) == 0 {
			if req.Type == "club" {
				products = []string{"club"}
			} else {
				products = []string{"tournament"}
			}
		}
		for _, p := range products {
			if p != "club" && p != "tournament" {
				continue
			}
			if err := tx.Create(&TenantEntitlement{
				TenantID:     created.ID,
				Product:      p,
				FeaturesJSON: json.RawMessage(`{}`),
			}).Error; err != nil {
				return err
			}
		}

		// Optional initial admin user + membership
		if req.AdminEmail != "" && req.AdminPassword != "" {
			var u User
			err := tx.Where("LOWER(email) = LOWER(?)", strings.TrimSpace(req.AdminEmail)).First(&u).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				hash, err := auth.HashPassword(req.AdminPassword)
				if err != nil {
					return err
				}
				name := req.AdminName
				if name == "" {
					name = created.Name + " Admin"
				}
				u = User{
					Email:        strings.ToLower(strings.TrimSpace(req.AdminEmail)),
					PasswordHash: hash,
					FullName:     name,
					Status:       "active",
				}
				if err := tx.Create(&u).Error; err != nil {
					return err
				}
			} else if err != nil {
				return err
			}
			if err := tx.Create(&TenantMembership{
				TenantID: created.ID,
				UserID:   u.ID,
				RoleID:   adminRole.ID,
				Status:   "active",
			}).Error; err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	return s.repo.FindTenantByID(ctx, created.ID)
}

func (s *Service) UpdateTenant(ctx context.Context, id uint64, req UpdateTenantRequest) (*Tenant, error) {
	t, err := s.repo.FindTenantByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		t.Name = strings.TrimSpace(*req.Name)
	}
	if req.LogoURL != nil {
		t.LogoURL = *req.LogoURL
	}
	if req.ThemeJSON != nil {
		t.ThemeJSON = *req.ThemeJSON
	}
	if req.Province != nil {
		t.Province = *req.Province
	}
	if req.City != nil {
		t.City = *req.City
	}
	if req.Status != nil {
		t.Status = *req.Status
	}
	if err := s.repo.DB().WithContext(ctx).Save(t).Error; err != nil {
		return nil, err
	}
	return s.repo.FindTenantByID(ctx, id)
}

func (s *Service) AddDomain(ctx context.Context, tenantID uint64, req AddDomainRequest) (*TenantDomain, error) {
	dom := TenantDomain{
		TenantID:  tenantID,
		Host:      strings.ToLower(strings.TrimSpace(req.Host)),
		IsPrimary: req.IsPrimary,
	}
	if err := s.repo.DB().WithContext(ctx).Create(&dom).Error; err != nil {
		return nil, err
	}
	return &dom, nil
}

func (s *Service) UpsertEntitlement(ctx context.Context, tenantID uint64, req UpsertEntitlementRequest) (*TenantEntitlement, error) {
	var ent TenantEntitlement
	err := s.repo.DB().WithContext(ctx).
		Where("tenant_id = ? AND product = ?", tenantID, req.Product).
		First(&ent).Error

	var exp *time.Time
	if req.ExpiresAt != nil && *req.ExpiresAt != "" {
		if parsed, err := time.Parse(time.RFC3339, *req.ExpiresAt); err == nil {
			exp = &parsed
		}
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		ent = TenantEntitlement{
			TenantID:     tenantID,
			Product:      req.Product,
			FeaturesJSON: req.FeaturesJSON,
			ExpiresAt:    exp,
		}
		if len(ent.FeaturesJSON) == 0 {
			ent.FeaturesJSON = json.RawMessage(`{}`)
		}
		if err := s.repo.DB().WithContext(ctx).Create(&ent).Error; err != nil {
			return nil, err
		}
		return &ent, nil
	} else if err != nil {
		return nil, err
	}

	if len(req.FeaturesJSON) > 0 {
		ent.FeaturesJSON = req.FeaturesJSON
	}
	ent.ExpiresAt = exp
	if err := s.repo.DB().WithContext(ctx).Save(&ent).Error; err != nil {
		return nil, err
	}
	return &ent, nil
}

func (s *Service) ResolveTenantByHost(ctx context.Context, host string) (*Tenant, error) {
	clean := strings.Split(strings.ToLower(strings.TrimSpace(host)), ":")[0]
	return s.repo.FindTenantByHost(ctx, clean)
}

func (s *Service) ConsoleStats(ctx context.Context) (map[string]int64, error) {
	return s.repo.CountStats(ctx)
}

// --- Tenant-Scoped RBAC ---

func (s *Service) ListRoles(ctx context.Context) ([]Role, error) {
	return s.repo.ListRoles(ctx)
}

func (s *Service) SaveRole(ctx context.Context, id uint64, req SaveRoleRequest) (*Role, error) {
	permsJSON, _ := json.Marshal(req.Permissions)
	if id == 0 {
		role := Role{
			Name:        strings.TrimSpace(req.Name),
			Description: req.Description,
			Permissions: permsJSON,
		}
		if err := s.repo.CreateRole(ctx, &role); err != nil {
			return nil, err
		}
		return &role, nil
	}
	role, err := s.repo.FindRoleByID(ctx, id)
	if err != nil {
		return nil, err
	}
	role.Name = strings.TrimSpace(req.Name)
	role.Description = req.Description
	role.Permissions = permsJSON
	if err := s.repo.UpdateRole(ctx, role); err != nil {
		return nil, err
	}
	return role, nil
}

func (s *Service) DeleteRole(ctx context.Context, id uint64) error {
	return s.repo.DeleteRole(ctx, id)
}

func (s *Service) ListTenantMemberships(ctx context.Context) ([]TenantMembership, error) {
	return s.repo.ListTenantMemberships(ctx)
}

func toMembershipSummaries(mems []TenantMembership) []MembershipSummary {
	out := make([]MembershipSummary, 0, len(mems))
	for _, m := range mems {
		s := MembershipSummary{TenantID: m.TenantID}
		if m.Tenant != nil {
			s.TenantSlug = m.Tenant.Slug
			s.TenantName = m.Tenant.Name
			s.TenantType = m.Tenant.Type
		}
		if m.Role != nil {
			s.RoleName = m.Role.Name
		}
		out = append(out, s)
	}
	return out
}
