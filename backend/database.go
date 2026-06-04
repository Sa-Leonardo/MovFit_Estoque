package backend

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
	"golang.org/x/crypto/bcrypt"
)

type Database struct {
	db   *sql.DB
	path string
}

func NewDatabase() (*Database, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(base, "MovFit Estoque")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	dbPath := filepath.Join(dir, "movfit_estoque.db")
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	database := &Database{db: db, path: dbPath}
	return database, database.migrate()
}

func (d *Database) migrate() error {
	statements := []string{
		`PRAGMA foreign_keys = ON`,
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			created_at TEXT NOT NULL DEFAULT (datetime('now','localtime'))
		)`,
		`CREATE TABLE IF NOT EXISTS products (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			category TEXT NOT NULL,
			barcode TEXT NOT NULL DEFAULT '',
			cost_price REAL NOT NULL DEFAULT 0,
			sale_price REAL NOT NULL DEFAULT 0,
			quantity INTEGER NOT NULL DEFAULT 0,
			min_stock INTEGER NOT NULL DEFAULT 0,
			supplier TEXT NOT NULL DEFAULT '',
			description TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL DEFAULT (datetime('now','localtime')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now','localtime'))
		)`,
		`CREATE TABLE IF NOT EXISTS movements (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			product_id INTEGER NOT NULL,
			type TEXT NOT NULL CHECK(type IN ('entrada','saida')),
			quantity INTEGER NOT NULL CHECK(quantity > 0),
			observation TEXT NOT NULL DEFAULT '',
			responsible TEXT NOT NULL DEFAULT '',
			unit_price REAL NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL DEFAULT (datetime('now','localtime')),
			FOREIGN KEY(product_id) REFERENCES products(id) ON DELETE RESTRICT
		)`,
		`CREATE TABLE IF NOT EXISTS settings (
			id INTEGER PRIMARY KEY CHECK(id = 1),
			gym_name TEXT NOT NULL DEFAULT 'MovFit Academia',
			logo_path TEXT NOT NULL DEFAULT '',
			theme TEXT NOT NULL DEFAULT 'dark',
			auto_backup INTEGER NOT NULL DEFAULT 0,
			backup_folder TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL DEFAULT (datetime('now','localtime'))
		)`,
		`CREATE INDEX IF NOT EXISTS idx_products_name ON products(name)`,
		`CREATE INDEX IF NOT EXISTS idx_products_category ON products(category)`,
		`CREATE INDEX IF NOT EXISTS idx_movements_date ON movements(created_at)`,
	}
	for _, statement := range statements {
		if _, err := d.db.Exec(statement); err != nil {
			return err
		}
	}
	if _, err := d.db.Exec(`INSERT OR IGNORE INTO settings (id) VALUES (1)`); err != nil {
		return err
	}
	return d.seedAdmin()
}

func (d *Database) seedAdmin() error {
	var count int
	if err := d.db.QueryRow(`SELECT COUNT(*) FROM users WHERE username = ?`, "admin").Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = d.db.Exec(`INSERT INTO users (username, password_hash) VALUES (?, ?)`, "admin", string(hash))
	return err
}

func sanitizeLike(value string) string {
	value = strings.TrimSpace(value)
	value = strings.ReplaceAll(value, `%`, `\%`)
	value = strings.ReplaceAll(value, `_`, `\_`)
	return value
}

func requirePositive(value int64, message string) error {
	if value <= 0 {
		return errors.New(message)
	}
	return nil
}
