package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"

	"clickcore-api/internal/platform/config"
	"clickcore-api/internal/platform/database"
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
	log.Println("All migrations up to date.")
}
