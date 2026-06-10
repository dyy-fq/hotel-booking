package main

import (
	"log"

	"hotel-api/config"
	"hotel-api/internal/db"
)

func main() {
	log.Println("[hotel-api] Loading config...")
	cfg := config.Load()

	log.Printf("[hotel-api] Opening database: %s\n", cfg.Database.Path)
	database := db.Open(cfg.Database.Path)
	defer database.Close()

	log.Println("[hotel-api] Running seed...")
	db.Seed(database, cfg.Database.SeedDir)
	log.Println("[hotel-api] Done.")
}
