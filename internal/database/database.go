package database

import (
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

// DB wraps the sql.DB so we can add methods to it

type DB struct {
	*sql.DB
}

func New(dbPath string) (*DB, error) {
	conn, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	if err = conn.Ping(); err != nil {
		return nil, fmt.Errorf("ping database: %w", err)
	}

	conn.Exec("PRAGMA journal_mode=WAL")
	conn.Exec("PRAGMA foreign_keys=ON")

	db := &DB{conn}

	if err := db.createTables(); err != nil {
		return nil, fmt.Errorf("create tables: %w", err)
	}

	return db, nil
}

func (db *DB) createTables() error {
	userTable := `
	CREATE TABLE IF NOT EXISTS users (
		id         INTEGER  PRIMARY KEY,
		email      TEXT     NOT NULL UNIQUE,
		name       TEXT     NOT NULL,
		password   TEXT     NOT NULL,
		role       TEXT     NOT NULL DEFAULT 'user',
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		deleted_at DATETIME
	);`

	todosTable := `
	CREATE TABLE IF NOT EXISTS todos (
		id         INTEGER  PRIMARY KEY,
		user_id    INTEGER  NOT NULL,
		title      TEXT     NOT NULL,
		done       INTEGER  NOT NULL DEFAULT 0,
		created_at DATETIME NOT NULL,
		updated_at DATETIME NOT NULL,
		deleted_at DATETIME,
		FOREIGN KEY (user_id) REFERENCES users(id)
	);`

	if _, err := db.Exec(userTable); err != nil {
		return fmt.Errorf("create users table: %w", err)
	}

	if _, err := db.Exec(todosTable); err != nil {
		return fmt.Errorf("create todos table: %w", err)
	}

	slog.Info("tables ready")
	return nil
}

func (db *DB) SeedAdmin(email, password string) error {
	var count int
	err := db.QueryRow(`
		SELECT COUNT(*) FROM users WHERE role = 'admin'
	`).Scan(&count)
	if err != nil {
		return fmt.Errorf("check admin exists: %w", err)
	}

	if count > 0 {
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash admin password: %w", err)
	}

	now := time.Now()
	_, err = db.Exec(`
		INSERT INTO users (email, name, password, role, created_at, updated_at)
		VALUES (?, ?, ?, 'admin', ?, ?)`,
		email,
		"Admin",
		string(hash),
		now,
		now,
	)
	if err != nil {
		return fmt.Errorf("insert admin: %w", err)
	}

	slog.Info("admin seeded", "email", email)
	return nil
}