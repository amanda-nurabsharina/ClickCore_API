package audit

import (
	"context"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

type AuditLog struct {
	ID             uint64    `gorm:"primaryKey" json:"id"`
	TenantID       *uint64   `json:"tenant_id,omitempty"`
	ActorUserID    *uint64   `json:"actor_user_id,omitempty"`
	ImpersonatedBy *uint64   `json:"impersonated_by,omitempty"`
	Action         string    `gorm:"size:100;not null" json:"action"`
	Entity         string    `gorm:"size:100;not null" json:"entity"`
	EntityID       string    `gorm:"size:100" json:"entity_id"`
	OldValues      string    `gorm:"type:jsonb" json:"old_values,omitempty"`
	NewValues      string    `gorm:"type:jsonb" json:"new_values,omitempty"`
	IPAddress      string    `gorm:"size:45" json:"ip_address"`
	UserAgent      string    `gorm:"type:text" json:"user_agent"`
	CreatedAt      time.Time `json:"created_at"`
}

func (AuditLog) TableName() string { return "audit_logs" }

type Entry struct {
	TenantID       *uint64
	ActorUserID    *uint64
	ImpersonatedBy *uint64
	Action         string
	Entity         string
	EntityID       string
	OldValues      any
	NewValues      any
	IPAddress      string
	UserAgent      string
}

func Record(ctx context.Context, db *gorm.DB, e Entry) {
	if db == nil {
		return
	}
	row := AuditLog{
		TenantID:       e.TenantID,
		ActorUserID:    e.ActorUserID,
		ImpersonatedBy: e.ImpersonatedBy,
		Action:         e.Action,
		Entity:         e.Entity,
		EntityID:       e.EntityID,
		IPAddress:      e.IPAddress,
		UserAgent:      e.UserAgent,
	}
	if e.OldValues != nil {
		if b, err := json.Marshal(e.OldValues); err == nil {
			row.OldValues = string(b)
		}
	}
	if e.NewValues != nil {
		if b, err := json.Marshal(e.NewValues); err == nil {
			row.NewValues = string(b)
		}
	}
	_ = db.WithContext(ctx).Create(&row).Error
}
