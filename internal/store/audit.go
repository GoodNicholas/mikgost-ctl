package store

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

type AuditEntry struct {
	ID        int64     `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	UserID    string    `json:"user_id"`
	Username  string    `json:"username"`
	Action    string    `json:"action"`
	Target    string    `json:"target"`
	Details   string    `json:"details"`
	IPAddress string    `json:"ip_address"`
	PrevHash  string    `json:"prev_hash"`
	Hash      string    `json:"hash"`
}

func (d *DB) WriteAudit(userID, username, action, target, details, ip string) error {
	prevHash := d.getLastAuditHash()

	now := time.Now().UTC().Format(time.RFC3339Nano)
	data := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s", now, userID, username, action, target, details, prevHash)
	h := sha256.Sum256([]byte(data))
	hash := hex.EncodeToString(h[:])

	_, err := d.Exec(`INSERT INTO audit_log (user_id, username, action, target, details, ip_address, prev_hash, hash)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		userID, username, action, target, details, ip, prevHash, hash)
	return err
}

func (d *DB) getLastAuditHash() string {
	var hash string
	err := d.QueryRow(`SELECT hash FROM audit_log ORDER BY id DESC LIMIT 1`).Scan(&hash)
	if err != nil {
		return "0000000000000000000000000000000000000000000000000000000000000000"
	}
	return hash
}

func (d *DB) ListAuditLogs(limit, offset int) ([]AuditEntry, int, error) {
	var total int
	d.QueryRow(`SELECT COUNT(*) FROM audit_log`).Scan(&total)

	rows, err := d.Query(`SELECT id, timestamp, user_id, username, action, target, details, ip_address, prev_hash, hash
		FROM audit_log ORDER BY id DESC LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var entries []AuditEntry
	for rows.Next() {
		var e AuditEntry
		if err := rows.Scan(&e.ID, &e.Timestamp, &e.UserID, &e.Username, &e.Action, &e.Target,
			&e.Details, &e.IPAddress, &e.PrevHash, &e.Hash); err != nil {
			return nil, 0, err
		}
		entries = append(entries, e)
	}
	return entries, total, nil
}

func (d *DB) VerifyAuditChain() (bool, int, error) {
	rows, err := d.Query(`SELECT id, timestamp, user_id, username, action, target, details, ip_address, prev_hash, hash
		FROM audit_log ORDER BY id ASC`)
	if err != nil {
		return false, 0, err
	}
	defer rows.Close()

	var prevHash string
	count := 0
	for rows.Next() {
		var e AuditEntry
		if err := rows.Scan(&e.ID, &e.Timestamp, &e.UserID, &e.Username, &e.Action, &e.Target,
			&e.Details, &e.IPAddress, &e.PrevHash, &e.Hash); err != nil {
			return false, count, err
		}
		if count > 0 && e.PrevHash != prevHash {
			return false, count, nil
		}
		prevHash = e.Hash
		count++
	}
	return true, count, nil
}
