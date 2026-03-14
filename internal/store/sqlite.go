package store

import (
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"log/slog"
	"time"

	_ "modernc.org/sqlite"
)

type DB struct {
	*sql.DB
}

func New(path string) (*DB, error) {
	db, err := sql.Open("sqlite", path+"?_journal_mode=WAL&_busy_timeout=5000&_foreign_keys=ON")
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	d := &DB{db}
	if err := d.migrate(); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return d, nil
}

func (d *DB) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY DEFAULT (hex(randomblob(16))),
		username TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		role TEXT NOT NULL CHECK(role IN ('admin','operator','auditor','api')),
		totp_secret TEXT,
		totp_enabled INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		locked_until DATETIME,
		failed_attempts INTEGER DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS sessions (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		refresh_token_hash TEXT NOT NULL,
		ip_address TEXT,
		user_agent TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		expires_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS audit_log (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
		user_id TEXT,
		username TEXT,
		action TEXT NOT NULL,
		target TEXT,
		details TEXT,
		ip_address TEXT,
		prev_hash TEXT NOT NULL,
		hash TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS config (
		key TEXT PRIMARY KEY,
		value TEXT NOT NULL,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS benchmark_results (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
		kem_id TEXT NOT NULL,
		handshake_latency_ms REAL NOT NULL,
		throughput_mbps REAL NOT NULL,
		iterations INTEGER NOT NULL,
		payload_size INTEGER NOT NULL
	);
	`
	if _, err := d.Exec(schema); err != nil {
		return fmt.Errorf("exec schema: %w", err)
	}

	if err := d.seedDefaults(); err != nil {
		return fmt.Errorf("seed defaults: %w", err)
	}

	return nil
}

func (d *DB) seedDefaults() error {
	var count int
	d.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if count > 0 {
		return nil
	}

	slog.Info("seeding default admin user")

	// Default admin: admin / admin (change on first login)
	// Argon2id hash of "admin"
	hash := "$argon2id$v=19$m=65536,t=3,p=4$c2VlZC1zYWx0LTEyMzQ$PlaceholderHashWillBeReplacedOnFirstRun"

	_, err := d.Exec(`INSERT INTO users (id, username, password_hash, role) VALUES (?, ?, ?, ?)`,
		"admin-default", "admin", hash, "admin")
	if err != nil {
		return err
	}

	// Seed default config
	defaults := map[string]string{
		"device.hostname":              "mik-gost-01",
		"device.model":                 "Raspberry Pi 5",
		"panel.language":               "ru",
		"panel.theme":                  "dark",
		"panel.session_timeout_min":    "30",
		"security.totp_required":       "false",
		"monitoring.prometheus_enabled": "true",
	}
	for k, v := range defaults {
		_, err := d.Exec(`INSERT OR IGNORE INTO config (key, value) VALUES (?, ?)`, k, v)
		if err != nil {
			return err
		}
	}

	// Seed genesis audit record
	genesis := fmt.Sprintf("genesis|%s", time.Now().UTC().Format(time.RFC3339))
	genesisHash := sha256sum(genesis)
	_, err = d.Exec(`INSERT INTO audit_log (user_id, username, action, target, details, ip_address, prev_hash, hash) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		"system", "system", "genesis", "system", "audit chain initialized", "127.0.0.1",
		"0000000000000000000000000000000000000000000000000000000000000000", genesisHash)
	return err
}

func sha256sum(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}
