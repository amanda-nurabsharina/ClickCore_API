package main

import (
	"log"

	"clickcore-api/internal/platform/config"
	"clickcore-api/internal/platform/database"
	"clickcore-api/internal/platform/server"

	"gorm.io/gorm"
)

func main() {
	cfg := config.Load()

	var db *gorm.DB
	conn, err := database.Connect(cfg)
	if err != nil {
		if cfg.AppEnv == "development" {
			log.Printf("[WARN] PostgreSQL not connected yet (development mode): %v", err)
		} else {
			log.Fatalf("[FATAL] Failed to connect PostgreSQL: %v", err)
		}
	} else {
		db = conn
		log.Println("PostgreSQL connected successfully")
	}

	app := server.New(cfg, db)
	log.Printf("ClickCore API listening on :%s (env=%s)", cfg.Port, cfg.AppEnv)
	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatalf("Server stopped: %v", err)
	}
}
