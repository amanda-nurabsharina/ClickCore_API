package cms

import (
	"context"
	"encoding/json"
	"errors"

	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetSite(ctx context.Context, ownerType string, ownerID uint64) (*Site, error) {
	var s Site
	err := r.db.WithContext(ctx).
		Where("owner_type = ? AND owner_id = ?", ownerType, ownerID).
		First(&s).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return &Site{OwnerType: ownerType, OwnerID: ownerID, SocialJSON: json.RawMessage(`{}`)}, nil
	}
	return &s, err
}

func (r *Repository) SaveSite(ctx context.Context, s *Site) error {
	var existing Site
	err := r.db.WithContext(ctx).
		Where("owner_type = ? AND owner_id = ?", s.OwnerType, s.OwnerID).
		First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		if len(s.SocialJSON) == 0 {
			s.SocialJSON = json.RawMessage(`{}`)
		}
		return r.db.WithContext(ctx).Create(s).Error
	} else if err != nil {
		return err
	}
	s.ID = existing.ID
	if len(s.SocialJSON) == 0 {
		s.SocialJSON = existing.SocialJSON
	}
	return r.db.WithContext(ctx).Save(s).Error
}

func (r *Repository) ListBanners(ctx context.Context, ownerType string, ownerID uint64, onlyPublished bool) ([]Banner, error) {
	q := r.db.WithContext(ctx).Where("owner_type = ? AND owner_id = ?", ownerType, ownerID)
	if onlyPublished {
		q = q.Where("status = ?", "published")
	}
	var list []Banner
	err := q.Order("sort_order ASC, id ASC").Find(&list).Error
	return list, err
}

func (r *Repository) SaveBanner(ctx context.Context, b *Banner) error {
	if b.ID == 0 {
		return r.db.WithContext(ctx).Create(b).Error
	}
	return r.db.WithContext(ctx).
		Where("id = ? AND owner_type = ? AND owner_id = ?", b.ID, b.OwnerType, b.OwnerID).
		Updates(b).Error
}

func (r *Repository) DeleteBanner(ctx context.Context, ownerType string, ownerID, id uint64) error {
	return r.db.WithContext(ctx).
		Where("id = ? AND owner_type = ? AND owner_id = ?", id, ownerType, ownerID).
		Delete(&Banner{}).Error
}

func (r *Repository) ListSections(ctx context.Context, ownerType string, ownerID uint64, pageSlug string, onlyPublished bool) ([]Section, error) {
	q := r.db.WithContext(ctx).Where("owner_type = ? AND owner_id = ?", ownerType, ownerID)
	if pageSlug != "" {
		q = q.Where("page_slug = ?", pageSlug)
	}
	if onlyPublished {
		q = q.Where("is_published = true")
	}
	var list []Section
	err := q.Order("sort_order ASC, id ASC").Find(&list).Error
	return list, err
}

func (r *Repository) SaveSection(ctx context.Context, s *Section) error {
	if s.PageSlug == "" {
		s.PageSlug = "homepage"
	}
	if len(s.ContentPayload) == 0 {
		s.ContentPayload = json.RawMessage(`{}`)
	}
	var existing Section
	err := r.db.WithContext(ctx).
		Where("owner_type = ? AND owner_id = ? AND page_slug = ? AND section_code = ?",
			s.OwnerType, s.OwnerID, s.PageSlug, s.SectionCode).
		First(&existing).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return r.db.WithContext(ctx).Create(s).Error
	} else if err != nil {
		return err
	}
	s.ID = existing.ID
	return r.db.WithContext(ctx).Save(s).Error
}

func (r *Repository) ListMenus(ctx context.Context, ownerType string, ownerID uint64, onlyVisible bool) ([]Menu, error) {
	q := r.db.WithContext(ctx).Where("owner_type = ? AND owner_id = ?", ownerType, ownerID)
	if onlyVisible {
		q = q.Where("is_visible = true")
	}
	var list []Menu
	err := q.Order("sort_order ASC, id ASC").Find(&list).Error
	return list, err
}

func (r *Repository) SaveMenu(ctx context.Context, m *Menu) error {
	if m.ID == 0 {
		return r.db.WithContext(ctx).Create(m).Error
	}
	return r.db.WithContext(ctx).
		Where("id = ? AND owner_type = ? AND owner_id = ?", m.ID, m.OwnerType, m.OwnerID).
		Updates(m).Error
}

func (r *Repository) DeleteMenu(ctx context.Context, ownerType string, ownerID, id uint64) error {
	return r.db.WithContext(ctx).
		Where("id = ? AND owner_type = ? AND owner_id = ?", id, ownerType, ownerID).
		Delete(&Menu{}).Error
}
