package db

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func Init() {
	dataDir, err := os.UserConfigDir()
	if err != nil {
		log.Fatal("No se pudo obtener directorio de configuración:", err)
	}

	appDir := filepath.Join(dataDir, "DevVault")

	err = os.MkdirAll(appDir, os.ModePerm)
	if err != nil {
		log.Fatal("No se pudo crear directorio de configuración:", err)
	}

	dbPath := filepath.Join(appDir, "devvault.db")

	DB, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		log.Fatal("No se pudo abrir SQLite:", err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatal("No se pudo conectar a SQLite:", err)
	}

	migrate()
}

func migrate() {
	query := `
	CREATE TABLE IF NOT EXISTS projects (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		summary TEXT DEFAULT '',
		status TEXT DEFAULT 'active',
		created_at TEXT DEFAULT (datetime('now')),
		updated_at TEXT DEFAULT (datetime('now'))
	);`

	_, err := DB.Exec(query)
	if err != nil {
		log.Fatal("Error en migración:", err)
	}
}