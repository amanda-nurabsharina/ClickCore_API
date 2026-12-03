package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"

	"clickcore-api/internal/modules/core"
	"clickcore-api/internal/platform/auth"
	"clickcore-api/internal/platform/config"
	"clickcore-api/internal/platform/database"

	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}

	if err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`).Error; err != nil {
		log.Fatalf("init schema_migrations: %v", err)
	}

	files, err := filepath.Glob("migrations/*.sql")
	if err != nil {
		log.Fatalf("glob migrations: %v", err)
	}
	sort.Strings(files)

	for _, f := range files {
		version := filepath.Base(f)
		var count int64
		db.Raw("SELECT COUNT(1) FROM schema_migrations WHERE version = ?", version).Scan(&count)
		if count > 0 {
			continue
		}

		sqlBytes, err := os.ReadFile(f)
		if err != nil {
			log.Fatalf("read %s: %v", f, err)
		}

		log.Printf("Applying migration: %s", version)
		if err := db.Exec(string(sqlBytes)).Error; err != nil {
			log.Fatalf("apply %s: %v", version, err)
		}
		if err := db.Exec("INSERT INTO schema_migrations (version) VALUES (?)", version).Error; err != nil {
			log.Fatalf("record %s: %v", version, err)
		}
		fmt.Printf("Applied %s\n", version)
	}

	seedPlatformAdminIfConfigured(db)
	seedMascAdminIfNeeded(db)
	log.Println("All migrations up to date.")
}

func seedPlatformAdminIfConfigured(db *gorm.DB) {
	email := os.Getenv("PLATFORM_ADMIN_EMAIL")
	pass := os.Getenv("PLATFORM_ADMIN_PASSWORD")
	if email == "" || pass == "" {
		return
	}
	var existing core.User
	if err := db.Where("LOWER(email) = LOWER(?)", email).First(&existing).Error; err == nil {
		return
	}
	hash, err := auth.HashPassword(pass)
	if err != nil {
		log.Fatalf("hash platform admin password: %v", err)
	}
	admin := core.User{
		Email:           email,
		Username:        "platform_admin",
		PasswordHash:    hash,
		FullName:        "ClickCore Platform Admin",
		IsPlatformAdmin: true,
		Status:          "active",
	}
	if err := db.Create(&admin).Error; err != nil {
		log.Fatalf("seed platform admin: %v", err)
	}
	log.Printf("Seeded initial platform admin: %s", email)
}

func seedMascAdminIfNeeded(db *gorm.DB) {
	email := os.Getenv("MASC_ADMIN_EMAIL")
	pass := os.Getenv("MASC_ADMIN_PASSWORD")
	if email == "" && os.Getenv("APP_ENV") == "development" {
		email = "masc@clickcore.id"
		pass = "admin12345"
	}
	if email == "" || pass == "" {
		return
	}

	var mascTenant core.Tenant
	if err := db.Where("slug = ?", "masc").First(&mascTenant).Error; err != nil {
		return
	}
	var adminRole core.Role
	if err := db.Where("tenant_id = ? AND name = ?", mascTenant.ID, "Tenant Admin").First(&adminRole).Error; err != nil {
		return
	}

	var u core.User
	if err := db.Where("LOWER(email) = LOWER(?)", email).First(&u).Error; err != nil {
		hash, err := auth.HashPassword(pass)
		if err != nil {
			log.Fatalf("hash masc admin password: %v", err)
		}
		u = core.User{
			Email:        email,
			Username:     "masc_admin",
			PasswordHash: hash,
			FullName:     "Admin MASC Swim Club",
			Status:       "active",
		}
		if err := db.Create(&u).Error; err != nil {
			log.Fatalf("seed masc admin: %v", err)
		}
	}

	var memCount int64
	db.Model(&core.TenantMembership{}).Where("tenant_id = ? AND user_id = ?", mascTenant.ID, u.ID).Count(&memCount)
	if memCount == 0 {
		db.Create(&core.TenantMembership{
			TenantID: mascTenant.ID,
			UserID:   u.ID,
			RoleID:   adminRole.ID,
			Status:   "active",
		})
		log.Printf("Seeded MASC pioneer admin: %s (club + tournament lifetime)", email)
	}
}
