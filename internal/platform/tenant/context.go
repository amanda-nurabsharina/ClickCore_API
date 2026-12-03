package tenant

import (
	"context"

	"gorm.io/gorm"
)

type ctxKey struct{}

// Info holds the resolved tenant metadata attached to the request context.
type Info struct {
	ID   uint64
	Slug string
	Type string // "club" | "organizer"
}

func WithContext(ctx context.Context, info Info) context.Context {
	return context.WithValue(ctx, ctxKey{}, info)
}

func FromContext(ctx context.Context) (Info, bool) {
	v, ok := ctx.Value(ctxKey{}).(Info)
	return v, ok
}

// Scope returns a GORM scope that enforces tenant_id isolation on tenant-owned tables.
func Scope(ctx context.Context) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		info, ok := FromContext(ctx)
		if !ok || info.ID == 0 {
			// Fail closed: never accidentally leak cross-tenant rows.
			return db.Where("1 = 0")
		}
		return db.Where("tenant_id = ?", info.ID)
	}
}
