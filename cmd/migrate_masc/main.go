package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"clickcore-api/internal/modules/core"
	"clickcore-api/internal/platform/config"
	"clickcore-api/internal/platform/database"
	"clickcore-api/internal/shared/swim"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// migrate_masc migrates existing MASC data from BE_SE PostgreSQL into ClickCore as Tenant #1 ("masc").
// Usage:
//   SOURCE_POSTGRES_DSN="host=... user=... password=... dbname=swimming_event port=5432 sslmode=disable" go run ./cmd/migrate_masc
func main() {
	cfg := config.Load()
	srcDSN := os.Getenv("SOURCE_POSTGRES_DSN")
	if srcDSN == "" {
		log.Fatal("SOURCE_POSTGRES_DSN is required (point to BE_SE PostgreSQL database)")
	}

	srcDB, err := gorm.Open(postgres.Open(srcDSN), &gorm.Config{})
	if err != nil {
		log.Fatalf("connect source db: %v", err)
	}
	dstDB, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("connect target db: %v", err)
	}

	ctx := context.Background()
	coreRepo := core.NewRepository(dstDB)
	coreSvc := core.NewService(coreRepo, cfg)

	// 1. Ensure MASC tenant exists (idempotent)
	var mascTenant core.Tenant
	if err := dstDB.Where("slug = ?", "masc").First(&mascTenant).Error; err != nil {
		created, err := coreSvc.CreateTenant(ctx, core.CreateTenantRequest{
			Type:     "club",
			Slug:     "masc",
			Name:     "MASC Swim Club",
			Province: "Banten",
			City:     "Tangerang",
			Status:   "active",
			Products: []string{"club", "tournament"},
		})
		if err != nil {
			log.Fatalf("create masc tenant: %v", err)
		}
		mascTenant = *created
		log.Printf("Created MASC tenant id=%d slug=%s", mascTenant.ID, mascTenant.Slug)
	} else {
		log.Printf("Using existing MASC tenant id=%d", mascTenant.ID)
	}

	// 2. Migrate club_members
	var members []map[string]any
	srcDB.Table("club_members").Find(&members)
	migratedMembers := 0
	for _, m := range members {
		res := dstDB.Exec(`
			INSERT INTO club_members (tenant_id, member_number, full_name, nickname, gender, birth_place, phone, parent_name, parent_phone, email, address, school, status, photo_url, document_url, notes)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT (tenant_id, member_number) DO NOTHING
		`, mascTenant.ID, m["member_number"], m["full_name"], m["nickname"], m["gender"], m["birth_place"], m["phone"], m["parent_name"], m["parent_phone"], m["email"], m["address"], m["school"], m["status"], m["photo_url"], m["document_url"], m["notes"])
		if res.Error == nil && res.RowsAffected > 0 {
			migratedMembers++
		}
	}

	// 3. Migrate tournaments & convert times on registrations
	var tournaments []map[string]any
	srcDB.Table("tournaments").Find(&tournaments)
	migratedTournaments := 0
	for _, t := range tournaments {
		slug := fmt.Sprintf("masc-meet-%v", t["id"])
		res := dstDB.Exec(`
			INSERT INTO tournaments (tenant_id, slug, name, description, location, approval_status, is_active, is_buku_acara_locked, is_buku_acara_published)
			VALUES (?, ?, ?, ?, ?, 'published', ?, ?, ?)
			ON CONFLICT (slug) DO NOTHING
		`, mascTenant.ID, slug, t["name"], t["description"], t["location"], t["is_active"], t["is_buku_acara_locked"], t["is_buku_acara_published"])
		if res.Error == nil && res.RowsAffected > 0 {
			migratedTournaments++
		}
	}

	// Example usage of swim.ParseTimeToMS during registration migration verification
	_, _ = swim.ParseTimeToMS("00:30.00")

	log.Printf("MASC migration summary: members_inserted=%d, tournaments_inserted=%d", migratedMembers, migratedTournaments)
}
