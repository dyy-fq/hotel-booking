package db

import (
	"log"
	"os"
	"path/filepath"
	"sort"

	"github.com/jmoiron/sqlx"
)

func AutoMigrate(db *sqlx.DB, seedDir string) {
	var count int
	err := db.Get(&count, "SELECT COUNT(*) FROM hotels")
	if err != nil {
		Seed(db, seedDir)
		return
	}

	if count == 0 {
		log.Println("[hotel-api] Running auto-seed (hotels table is empty)...")
		Seed(db, seedDir)
	} else {
		log.Printf("[hotel-api] Database already seeded (%d hotels found)\n", count)
	}
}

func Seed(db *sqlx.DB, seedDir string) {
	files, err := filepath.Glob(filepath.Join(seedDir, "*.sql"))
	if err != nil {
		log.Fatalf("[hotel-api] Failed to read seed directory: %v", err)
	}

	sort.Strings(files)

	for _, file := range files {
		log.Printf("[hotel-api] Executing seed file: %s\n", filepath.Base(file))
		content, err := os.ReadFile(file)
		if err != nil {
			log.Fatalf("[hotel-api] Failed to read file %s: %v", file, err)
		}

		_, err = db.Exec(string(content))
		if err != nil {
			log.Fatalf("[hotel-api] Failed to execute %s: %v", filepath.Base(file), err)
		}
	}

	log.Println("[hotel-api] Seed completed successfully")
}
