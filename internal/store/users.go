package store

import (
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"golang.org/x/crypto/argon2"
)

type User struct {
	ID             string     `json:"id"`
	Username       string     `json:"username"`
	PasswordHash   string     `json:"-"`
	Role           string     `json:"role"`
	TOTPSecret     string     `json:"-"`
	TOTPEnabled    bool       `json:"totp_enabled"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	LockedUntil    *time.Time `json:"locked_until,omitempty"`
	FailedAttempts int        `json:"failed_attempts"`
}

var (
	ErrUserNotFound = errors.New("user not found")
	ErrUserLocked   = errors.New("user account is locked")
)

func GenID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (d *DB) GetUserByUsername(username string) (*User, error) {
	u := &User{}
	var lockedUntil sql.NullTime
	var totpSecret sql.NullString
	err := d.QueryRow(`SELECT id, username, password_hash, role, totp_secret, totp_enabled,
		created_at, updated_at, locked_until, failed_attempts FROM users WHERE username = ?`, username).
		Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &totpSecret, &u.TOTPEnabled,
			&u.CreatedAt, &u.UpdatedAt, &lockedUntil, &u.FailedAttempts)
	if err == sql.ErrNoRows {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	if lockedUntil.Valid {
		u.LockedUntil = &lockedUntil.Time
	}
	if totpSecret.Valid {
		u.TOTPSecret = totpSecret.String
	}
	return u, nil
}

func (d *DB) GetUserByID(id string) (*User, error) {
	u := &User{}
	var lockedUntil sql.NullTime
	var totpSecret sql.NullString
	err := d.QueryRow(`SELECT id, username, password_hash, role, totp_secret, totp_enabled,
		created_at, updated_at, locked_until, failed_attempts FROM users WHERE id = ?`, id).
		Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &totpSecret, &u.TOTPEnabled,
			&u.CreatedAt, &u.UpdatedAt, &lockedUntil, &u.FailedAttempts)
	if err == sql.ErrNoRows {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	if lockedUntil.Valid {
		u.LockedUntil = &lockedUntil.Time
	}
	if totpSecret.Valid {
		u.TOTPSecret = totpSecret.String
	}
	return u, nil
}

func (d *DB) ListUsers() ([]User, error) {
	rows, err := d.Query(`SELECT id, username, role, totp_enabled, created_at, updated_at FROM users ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.Role, &u.TOTPEnabled, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (d *DB) CreateUser(username, password, role string) (*User, error) {
	id := GenID()
	hash, err := HashPassword(password)
	if err != nil {
		return nil, err
	}
	_, err = d.Exec(`INSERT INTO users (id, username, password_hash, role) VALUES (?, ?, ?, ?)`,
		id, username, hash, role)
	if err != nil {
		return nil, err
	}
	return d.GetUserByID(id)
}

func (d *DB) UpdateUserPassword(id, password string) error {
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	_, err = d.Exec(`UPDATE users SET password_hash = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, hash, id)
	return err
}

func (d *DB) UpdateUserRole(id, role string) error {
	_, err := d.Exec(`UPDATE users SET role = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`, role, id)
	return err
}

func (d *DB) UpdateUserTOTP(id, secret string, enabled bool) error {
	_, err := d.Exec(`UPDATE users SET totp_secret = ?, totp_enabled = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		secret, enabled, id)
	return err
}

func (d *DB) IncrementFailedAttempts(id string) error {
	_, err := d.Exec(`UPDATE users SET failed_attempts = failed_attempts + 1 WHERE id = ?`, id)
	return err
}

func (d *DB) LockUser(id string, until time.Time) error {
	_, err := d.Exec(`UPDATE users SET locked_until = ?, failed_attempts = 0 WHERE id = ?`, until, id)
	return err
}

func (d *DB) ResetFailedAttempts(id string) error {
	_, err := d.Exec(`UPDATE users SET failed_attempts = 0, locked_until = NULL WHERE id = ?`, id)
	return err
}

func (d *DB) DeleteUser(id string) error {
	_, err := d.Exec(`DELETE FROM users WHERE id = ?`, id)
	return err
}

func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(password), salt, 3, 64*1024, 4, 32)
	return fmt.Sprintf("$argon2id$v=19$m=65536,t=3,p=4$%s$%s",
		hex.EncodeToString(salt), hex.EncodeToString(hash)), nil
}

func VerifyPassword(password, encoded string) bool {
	var v int
	var m, t, p uint32
	var saltHex, hashHex string
	n, err := fmt.Sscanf(encoded, "$argon2id$v=%d$m=%d,t=%d,p=%d$%s", &v, &m, &t, &p, &saltHex)
	if err != nil || n < 5 {
		return false
	}
	// Split saltHex which contains "salt$hash"
	parts := splitOnce(saltHex, "$")
	if len(parts) != 2 {
		return false
	}
	saltHex = parts[0]
	hashHex = parts[1]

	salt, err := hex.DecodeString(saltHex)
	if err != nil {
		return false
	}
	expectedHash, err := hex.DecodeString(hashHex)
	if err != nil {
		return false
	}
	computed := argon2.IDKey([]byte(password), salt, t, m, uint8(p), uint32(len(expectedHash)))
	return subtle.ConstantTimeCompare(computed, expectedHash) == 1
}

func splitOnce(s, sep string) []string {
	for i := 0; i < len(s); i++ {
		if s[i] == sep[0] {
			return []string{s[:i], s[i+1:]}
		}
	}
	return []string{s}
}
