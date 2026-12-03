package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"clickcore-api/internal/platform/config"
)

func main() {
	cfg := config.Load()
	log.Printf("ClickCore Worker starting (env=%s, redis=%s:%s)...", cfg.AppEnv, cfg.RedisHost, cfg.RedisPort)
	log.Println("Worker ready for background jobs: ranking recompute, certificates, notifications, WA broadcast.")

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	log.Println("ClickCore Worker shutting down cleanly.")
}
