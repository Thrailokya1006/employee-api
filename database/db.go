package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func ConnectDB() {
	var err error
	driver := getEnv("DB_DRIVER", "sqlite")
	dsn := getEnv("DB_SOURCE", defaultSQLiteSource())

	DB, err = sql.Open(driver, dsn)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatalf("ping database: %v", err)
	}

	query := `
	CREATE TABLE IF NOT EXISTS employees (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		position TEXT NOT NULL,
		salary REAL NOT NULL CHECK (salary >= 0),
		created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err = DB.Exec(query)
	if err != nil {
		log.Fatalf("create employees table: %v", err)
	}

	triggerQuery := `
	CREATE TRIGGER IF NOT EXISTS employees_updated_at
	AFTER UPDATE ON employees
	FOR EACH ROW
	BEGIN
		UPDATE employees
		SET updated_at = CURRENT_TIMESTAMP
		WHERE id = OLD.id;
	END;
	`

	_, err = DB.Exec(triggerQuery)
	if err != nil {
		log.Fatalf("create update trigger: %v", err)
	}

	userQuery := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT NOT NULL UNIQUE,
		password_hash TEXT NOT NULL,
		role TEXT NOT NULL CHECK (role IN ('admin', 'viewer'))
	);
	`

	_, err = DB.Exec(userQuery)
	if err != nil {
		log.Fatalf("create users table: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	fmt.Println("using default", key, "=", fallback)
	return fallback
}

func defaultSQLiteSource() string {
	baseDir := filepath.Join(os.TempDir(), "employee-api")
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		log.Fatalf("create sqlite directory: %v", err)
	}

	return filepath.Join(baseDir, "employees.db")
}
