package store

import (
	"crypto/sha256"
	"encoding/hex"
	"time"
)

type Session struct {
	ID               string    `json:"id"`
	UserID           string    `json:"user_id"`
	RefreshTokenHash string    `json:"-"`
	IPAddress        string    `json:"ip_address"`
	UserAgent        string    `json:"user_agent"`
	CreatedAt        time.Time `json:"created_at"`
	ExpiresAt        time.Time `json:"expires_at"`
}

func (d *DB) CreateSession(id, userID, refreshToken, ip, userAgent string, expiresAt time.Time) error {
	h := sha256.Sum256([]byte(refreshToken))
	hash := hex.EncodeToString(h[:])
	_, err := d.Exec(`INSERT INTO sessions (id, user_id, refresh_token_hash, ip_address, user_agent, expires_at)
		VALUES (?, ?, ?, ?, ?, ?)`, id, userID, hash, ip, userAgent, expiresAt)
	return err
}

func (d *DB) GetSession(id string) (*Session, error) {
	s := &Session{}
	err := d.QueryRow(`SELECT id, user_id, refresh_token_hash, ip_address, user_agent, created_at, expires_at
		FROM sessions WHERE id = ? AND expires_at > CURRENT_TIMESTAMP`, id).
		Scan(&s.ID, &s.UserID, &s.RefreshTokenHash, &s.IPAddress, &s.UserAgent, &s.CreatedAt, &s.ExpiresAt)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (d *DB) DeleteSession(id string) error {
	_, err := d.Exec(`DELETE FROM sessions WHERE id = ?`, id)
	return err
}

func (d *DB) DeleteUserSessions(userID string) error {
	_, err := d.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
	return err
}

func (d *DB) CleanExpiredSessions() error {
	_, err := d.Exec(`DELETE FROM sessions WHERE expires_at < CURRENT_TIMESTAMP`)
	return err
}

func (d *DB) CountActiveSessions() int {
	var count int
	d.QueryRow(`SELECT COUNT(*) FROM sessions WHERE expires_at > CURRENT_TIMESTAMP`).Scan(&count)
	return count
}
