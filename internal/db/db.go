package db

import (
	"log"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
)

func Open(dbPath string) *sqlx.DB {
	db, err := sqlx.Open("sqlite3", dbPath+"?_journal_mode=WAL&_foreign_keys=on")
	if err != nil {
		log.Fatalf("[hotel-api] Failed to open database: %v", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("[hotel-api] Failed to ping database: %v", err)
	}

	db.Exec("PRAGMA journal_mode=WAL")
	db.Exec("PRAGMA foreign_keys=ON")

	log.Println("[hotel-api] Database connected:", dbPath)
	return db
}
