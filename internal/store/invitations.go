package store

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

var (
	ErrInvitationNotFound = errors.New("invitation not found")
	ErrInvitationExpired  = errors.New("invitation expired")
	ErrInvitationUsed     = errors.New("invitation max uses reached")
	ErrInvalidToken       = errors.New("invalid invitation token")
)

type Invitation struct {
	ID         string    `json:"id"`
	TokenHash  string    `json:"-"`
	Type       string    `json:"type"`
	Name       string    `json:"name,omitempty"`
	AllowedIPs string    `json:"allowed_ips,omitempty"`
	KEMProfile string    `json:"kem_profile"`
	MaxUses    int       `json:"max_uses"`
	UsedCount  int       `json:"used_count"`
	ExpiresAt  time.Time `json:"expires_at"`
	CreatedBy  string    `json:"created_by"`
	CreatedAt  time.Time `json:"created_at"`
}

func GenerateInvitationToken() (raw string, hash string, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return "", "", err
	}
	raw = base64.RawURLEncoding.EncodeToString(b)
	h := sha256.Sum256([]byte(raw))
	hash = hex.EncodeToString(h[:])
	return
}

func HashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

func (d *DB) CreateInvitation(invType, name, allowedIPs, kemProfile, createdBy string, maxUses int, ttl time.Duration) (*Invitation, string, error) {
	id := GenID()
	rawToken, tokenHash, err := GenerateInvitationToken()
	if err != nil {
		return nil, "", err
	}
	expiresAt := time.Now().UTC().Add(ttl)

	_, err = d.Exec(`INSERT INTO invitations (id, token_hash, type, name, allowed_ips, kem_profile, max_uses, expires_at, created_by)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, tokenHash, invType, name, allowedIPs, kemProfile, maxUses, expiresAt, createdBy)
	if err != nil {
		return nil, "", err
	}

	inv, err := d.GetInvitationByID(id)
	if err != nil {
		return nil, "", err
	}
	return inv, rawToken, nil
}

func (d *DB) GetInvitationByID(id string) (*Invitation, error) {
	inv := &Invitation{}
	var name, allowedIPs sql.NullString
	err := d.QueryRow(`SELECT id, token_hash, type, name, allowed_ips, kem_profile,
		max_uses, used_count, expires_at, created_by, created_at
		FROM invitations WHERE id = ?`, id).Scan(
		&inv.ID, &inv.TokenHash, &inv.Type, &name, &allowedIPs,
		&inv.KEMProfile, &inv.MaxUses, &inv.UsedCount, &inv.ExpiresAt,
		&inv.CreatedBy, &inv.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrInvitationNotFound
	}
	if err != nil {
		return nil, err
	}
	if name.Valid {
		inv.Name = name.String
	}
	if allowedIPs.Valid {
		inv.AllowedIPs = allowedIPs.String
	}
	return inv, nil
}

func (d *DB) ValidateAndUseToken(rawToken string) (*Invitation, error) {
	tokenHash := HashToken(rawToken)

	inv := &Invitation{}
	var name, allowedIPs sql.NullString
	err := d.QueryRow(`SELECT id, token_hash, type, name, allowed_ips, kem_profile,
		max_uses, used_count, expires_at, created_by, created_at
		FROM invitations WHERE token_hash = ?`, tokenHash).Scan(
		&inv.ID, &inv.TokenHash, &inv.Type, &name, &allowedIPs,
		&inv.KEMProfile, &inv.MaxUses, &inv.UsedCount, &inv.ExpiresAt,
		&inv.CreatedBy, &inv.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrInvalidToken
	}
	if err != nil {
		return nil, err
	}
	if name.Valid {
		inv.Name = name.String
	}
	if allowedIPs.Valid {
		inv.AllowedIPs = allowedIPs.String
	}

	if time.Now().UTC().After(inv.ExpiresAt) {
		return nil, ErrInvitationExpired
	}
	if inv.UsedCount >= inv.MaxUses {
		return nil, ErrInvitationUsed
	}

	_, err = d.Exec(`UPDATE invitations SET used_count = used_count + 1 WHERE id = ?`, inv.ID)
	if err != nil {
		return nil, err
	}
	inv.UsedCount++

	return inv, nil
}

func (d *DB) ListInvitations() ([]Invitation, error) {
	rows, err := d.Query(`SELECT id, type, name, allowed_ips, kem_profile,
		max_uses, used_count, expires_at, created_by, created_at
		FROM invitations ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var invitations []Invitation
	for rows.Next() {
		var inv Invitation
		var name, allowedIPs sql.NullString
		if err := rows.Scan(&inv.ID, &inv.Type, &name, &allowedIPs,
			&inv.KEMProfile, &inv.MaxUses, &inv.UsedCount, &inv.ExpiresAt,
			&inv.CreatedBy, &inv.CreatedAt); err != nil {
			return nil, err
		}
		if name.Valid {
			inv.Name = name.String
		}
		if allowedIPs.Valid {
			inv.AllowedIPs = allowedIPs.String
		}
		invitations = append(invitations, inv)
	}
	return invitations, nil
}

func (d *DB) DeleteInvitation(id string) error {
	_, err := d.Exec(`DELETE FROM invitations WHERE id = ?`, id)
	return err
}

// Address Pool

type AddressPool struct {
	ID         int       `json:"id"`
	CIDR       string    `json:"cidr"`
	NextIP     string    `json:"next_ip"`
	GatewayIP  string    `json:"gateway_ip"`
	DNSServers string    `json:"dns_servers,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

func (d *DB) GetAddressPool() (*AddressPool, error) {
	pool := &AddressPool{}
	var dns sql.NullString
	err := d.QueryRow(`SELECT id, cidr, next_ip, gateway_ip, dns_servers, created_at FROM address_pool LIMIT 1`).
		Scan(&pool.ID, &pool.CIDR, &pool.NextIP, &pool.GatewayIP, &dns, &pool.CreatedAt)
	if err != nil {
		return nil, err
	}
	if dns.Valid {
		pool.DNSServers = dns.String
	}
	return pool, nil
}

func (d *DB) AllocateIP() (string, error) {
	pool, err := d.GetAddressPool()
	if err != nil {
		return "", err
	}
	ip := pool.NextIP
	nextIP := incrementIP(ip)
	_, err = d.Exec(`UPDATE address_pool SET next_ip = ? WHERE id = ?`, nextIP, pool.ID)
	if err != nil {
		return "", err
	}
	return ip, nil
}

func incrementIP(ip string) string {
	parts := make([]byte, 4)
	var a, b, c, dd int
	n, _ := scanIP(ip, &a, &b, &c, &dd)
	if n != 4 {
		return ip
	}
	parts[0], parts[1], parts[2], parts[3] = byte(a), byte(b), byte(c), byte(dd)
	// Increment last octet
	parts[3]++
	if parts[3] == 0 {
		parts[2]++
	}
	return ipToString(parts)
}

func scanIP(ip string, a, b, c, d *int) (int, error) {
	n := 0
	for i, part := range splitIP(ip) {
		v := 0
		for _, ch := range part {
			v = v*10 + int(ch-'0')
		}
		switch i {
		case 0:
			*a = v
		case 1:
			*b = v
		case 2:
			*c = v
		case 3:
			*d = v
		}
		n++
	}
	return n, nil
}

func splitIP(ip string) []string {
	var parts []string
	start := 0
	for i := 0; i <= len(ip); i++ {
		if i == len(ip) || ip[i] == '.' {
			parts = append(parts, ip[start:i])
			start = i + 1
		}
	}
	return parts
}

func ipToString(b []byte) string {
	return fmt.Sprintf("%d.%d.%d.%d", b[0], b[1], b[2], b[3])
}
