package core

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type ClubDomainRow struct {
	TenantID uint64 `json:"tenant_id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Slug     string `json:"slug"`
	Status   string `json:"status"`
	Host     string `json:"host"`
}

func (s *Service) GetClubBaseDomain(ctx context.Context) string {
	if s.repo.DB() == nil {
		return s.cfg.BaseDomain
	}
	var val string
	err := s.repo.DB().WithContext(ctx).
		Table("platform_settings").
		Select("value").
		Where("key = ?", "club_base_domain").
		Scan(&val).Error
	if err != nil || strings.TrimSpace(val) == "" {
		return s.cfg.BaseDomain
	}
	return strings.ToLower(strings.TrimSpace(val))
}

func (s *Service) UpdateClubBaseDomain(ctx context.Context, newDomain string, syncExisting bool) (string, int64, error) {
	clean := strings.ToLower(strings.TrimSpace(newDomain))
	clean = strings.TrimPrefix(strings.TrimPrefix(clean, "https://"), "http://")
	clean = strings.TrimRight(clean, "/")
	if clean == "" || !strings.Contains(clean, ".") {
		return "", 0, errors.New("invalid base domain (e.g. clickcore.id)")
	}

	var synced int64
	err := s.repo.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`
			INSERT INTO platform_settings (key, value, updated_at)
			VALUES ('club_base_domain', ?, NOW())
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value, updated_at = NOW()
		`, clean).Error; err != nil {
			return err
		}

		if syncExisting {
			var tenants []Tenant
			if err := tx.Find(&tenants).Error; err != nil {
				return err
			}
			now := time.Now().UTC()
			for _, t := range tenants {
				host := fmt.Sprintf("%s.%s", t.Slug, clean)
				res := tx.Model(&TenantDomain{}).
					Where("tenant_id = ? AND is_primary = true", t.ID).
					Updates(map[string]any{"host": host, "verified_at": &now})
				if res.RowsAffected == 0 {
					tx.Create(&TenantDomain{
						TenantID:   t.ID,
						Host:       host,
						IsPrimary:  true,
						VerifiedAt: &now,
					})
				}
				synced++
			}
		}
		return nil
	})
	if err != nil {
		return "", 0, err
	}
	return clean, synced, nil
}

func (s *Service) UpdateTenantSubdomain(ctx context.Context, tenantID uint64, newSlug string) (*ClubDomainRow, error) {
	slug := strings.ToLower(strings.TrimSpace(newSlug))
	if !slugRegex.MatchString(slug) || reservedSlugs[slug] {
		return nil, ErrInvalidSlug
	}
	baseDomain := s.GetClubBaseDomain(ctx)
	host := fmt.Sprintf("%s.%s", slug, baseDomain)
	now := time.Now().UTC()

	err := s.repo.DB().WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&Tenant{}).Where("id = ?", tenantID).Update("slug", slug).Error; err != nil {
			return err
		}
		res := tx.Model(&TenantDomain{}).
			Where("tenant_id = ? AND is_primary = true", tenantID).
			Updates(map[string]any{"host": host, "verified_at": &now})
		if res.RowsAffected == 0 {
			return tx.Create(&TenantDomain{
				TenantID:   tenantID,
				Host:       host,
				IsPrimary:  true,
				VerifiedAt: &now,
			}).Error
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	var row ClubDomainRow
	s.repo.DB().WithContext(ctx).Raw(`
		SELECT t.id AS tenant_id, t.name, t.type, t.slug, t.status, COALESCE(d.host, '') AS host
		FROM tenants t
		LEFT JOIN tenant_domains d ON d.tenant_id = t.id AND d.is_primary = true
		WHERE t.id = ?
	`, tenantID).Scan(&row)
	return &row, nil
}

func (s *Service) ListClubDomains(ctx context.Context) ([]ClubDomainRow, error) {
	var rows []ClubDomainRow
	err := s.repo.DB().WithContext(ctx).Raw(`
		SELECT t.id AS tenant_id, t.name, t.type, t.slug, t.status, COALESCE(d.host, '') AS host
		FROM tenants t
		LEFT JOIN tenant_domains d ON d.tenant_id = t.id AND d.is_primary = true
		ORDER BY t.id DESC
	`).Scan(&rows).Error
	return rows, err
}

func ReservedSlugsList() []string {
	out := make([]string, 0, len(reservedSlugs))
	for k := range reservedSlugs {
		out = append(out, k)
	}
	return out
}
