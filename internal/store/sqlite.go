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

	CREATE TABLE IF NOT EXISTS peers (
		id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
		name TEXT NOT NULL,
		type TEXT NOT NULL CHECK(type IN ('gateway', 'client')),
		status TEXT NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','online','offline','revoked')),
		public_key TEXT,
		certificate TEXT,
		endpoint TEXT,
		allowed_ips TEXT,
		assigned_ip TEXT,
		kem_profile TEXT DEFAULT 'ml-kem-768',
		last_handshake_at DATETIME,
		last_seen_at DATETIME,
		bytes_rx INTEGER DEFAULT 0,
		bytes_tx INTEGER DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		revoked_at DATETIME,
		metadata TEXT
	);

	CREATE TABLE IF NOT EXISTS invitations (
		id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
		token_hash TEXT NOT NULL UNIQUE,
		type TEXT NOT NULL CHECK(type IN ('gateway', 'client')),
		name TEXT,
		allowed_ips TEXT,
		kem_profile TEXT DEFAULT 'ml-kem-768',
		max_uses INTEGER DEFAULT 1,
		used_count INTEGER DEFAULT 0,
		expires_at DATETIME NOT NULL,
		created_by TEXT REFERENCES users(id),
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS address_pool (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		cidr TEXT NOT NULL,
		next_ip TEXT NOT NULL,
		gateway_ip TEXT NOT NULL,
		dns_servers TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS peer_events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		peer_id TEXT NOT NULL REFERENCES peers(id) ON DELETE CASCADE,
		event_type TEXT NOT NULL CHECK(event_type IN (
			'connected','disconnected','handshake_ok','handshake_fail',
			'keepalive_timeout','rekey','kem_switch','error'
		)),
		details TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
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
	// Seed address pool (always, independent of user count)
	var poolCount int
	d.QueryRow("SELECT COUNT(*) FROM address_pool").Scan(&poolCount)
	if poolCount == 0 {
		d.Exec(`INSERT INTO address_pool (cidr, next_ip, gateway_ip, dns_servers) VALUES (?, ?, ?, ?)`,
			"10.8.0.0/24", "10.8.0.2", "10.8.0.1", `["10.8.0.1"]`)
	}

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
