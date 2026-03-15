package store

import (
	"database/sql"
	"errors"
	"time"
)

var ErrPeerNotFound = errors.New("peer not found")

type Peer struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	Type            string     `json:"type"`
	Status          string     `json:"status"`
	PublicKey       string     `json:"public_key,omitempty"`
	Certificate     string     `json:"certificate,omitempty"`
	Endpoint        string     `json:"endpoint,omitempty"`
	AllowedIPs      string     `json:"allowed_ips,omitempty"`
	AssignedIP      string     `json:"assigned_ip,omitempty"`
	KEMProfile      string     `json:"kem_profile"`
	LastHandshakeAt *time.Time `json:"last_handshake_at,omitempty"`
	LastSeenAt      *time.Time `json:"last_seen_at,omitempty"`
	BytesRx         int64      `json:"bytes_rx"`
	BytesTx         int64      `json:"bytes_tx"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	RevokedAt       *time.Time `json:"revoked_at,omitempty"`
	Metadata        string     `json:"metadata,omitempty"`
}

type PeerEvent struct {
	ID        int64     `json:"id"`
	PeerID    string    `json:"peer_id"`
	EventType string    `json:"event_type"`
	Details   string    `json:"details,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

func (d *DB) CreatePeer(name, peerType, publicKey, endpoint, allowedIPs, assignedIP, kemProfile, metadata string) (*Peer, error) {
	id := GenID()
	_, err := d.Exec(`INSERT INTO peers (id, name, type, public_key, endpoint, allowed_ips, assigned_ip, kem_profile, metadata)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		id, name, peerType, publicKey, endpoint, allowedIPs, assignedIP, kemProfile, metadata)
	if err != nil {
		return nil, err
	}
	return d.GetPeerByID(id)
}

func (d *DB) GetPeerByID(id string) (*Peer, error) {
	p := &Peer{}
	var pubKey, cert, endpoint, allowedIPs, assignedIP, metadata sql.NullString
	var lastHS, lastSeen, revokedAt sql.NullTime
	err := d.QueryRow(`SELECT id, name, type, status, public_key, certificate, endpoint,
		allowed_ips, assigned_ip, kem_profile, last_handshake_at, last_seen_at,
		bytes_rx, bytes_tx, created_at, updated_at, revoked_at, metadata
		FROM peers WHERE id = ?`, id).Scan(
		&p.ID, &p.Name, &p.Type, &p.Status, &pubKey, &cert, &endpoint,
		&allowedIPs, &assignedIP, &p.KEMProfile, &lastHS, &lastSeen,
		&p.BytesRx, &p.BytesTx, &p.CreatedAt, &p.UpdatedAt, &revokedAt, &metadata)
	if err == sql.ErrNoRows {
		return nil, ErrPeerNotFound
	}
	if err != nil {
		return nil, err
	}
	if pubKey.Valid {
		p.PublicKey = pubKey.String
	}
	if cert.Valid {
		p.Certificate = cert.String
	}
	if endpoint.Valid {
		p.Endpoint = endpoint.String
	}
	if allowedIPs.Valid {
		p.AllowedIPs = allowedIPs.String
	}
	if assignedIP.Valid {
		p.AssignedIP = assignedIP.String
	}
	if lastHS.Valid {
		p.LastHandshakeAt = &lastHS.Time
	}
	if lastSeen.Valid {
		p.LastSeenAt = &lastSeen.Time
	}
	if revokedAt.Valid {
		p.RevokedAt = &revokedAt.Time
	}
	if metadata.Valid {
		p.Metadata = metadata.String
	}
	return p, nil
}

func (d *DB) ListPeers(peerType, status string) ([]Peer, error) {
	query := `SELECT id, name, type, status, endpoint, assigned_ip, kem_profile,
		last_handshake_at, last_seen_at, bytes_rx, bytes_tx, created_at, updated_at
		FROM peers WHERE 1=1`
	var args []interface{}
	if peerType != "" {
		query += " AND type = ?"
		args = append(args, peerType)
	}
	if status != "" {
		query += " AND status = ?"
		args = append(args, status)
	}
	query += " ORDER BY created_at DESC"

	rows, err := d.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var peers []Peer
	for rows.Next() {
		var p Peer
		var endpoint, assignedIP sql.NullString
		var lastHS, lastSeen sql.NullTime
		if err := rows.Scan(&p.ID, &p.Name, &p.Type, &p.Status, &endpoint, &assignedIP,
			&p.KEMProfile, &lastHS, &lastSeen, &p.BytesRx, &p.BytesTx,
			&p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		if endpoint.Valid {
			p.Endpoint = endpoint.String
		}
		if assignedIP.Valid {
			p.AssignedIP = assignedIP.String
		}
		if lastHS.Valid {
			p.LastHandshakeAt = &lastHS.Time
		}
		if lastSeen.Valid {
			p.LastSeenAt = &lastSeen.Time
		}
		peers = append(peers, p)
	}
	return peers, nil
}

func (d *DB) UpdatePeer(id string, updates map[string]interface{}) error {
	if len(updates) == 0 {
		return nil
	}
	query := "UPDATE peers SET updated_at = CURRENT_TIMESTAMP"
	var args []interface{}
	for k, v := range updates {
		query += ", " + k + " = ?"
		args = append(args, v)
	}
	query += " WHERE id = ?"
	args = append(args, id)
	_, err := d.Exec(query, args...)
	return err
}

func (d *DB) UpdatePeerStatus(id, status string) error {
	now := time.Now().UTC()
	_, err := d.Exec(`UPDATE peers SET status = ?, last_seen_at = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		status, now, id)
	return err
}

func (d *DB) RevokePeer(id string) error {
	now := time.Now().UTC()
	_, err := d.Exec(`UPDATE peers SET status = 'revoked', revoked_at = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		now, id)
	return err
}

func (d *DB) DeletePeer(id string) error {
	_, err := d.Exec(`DELETE FROM peers WHERE id = ?`, id)
	return err
}

func (d *DB) SetPeerCertificate(id, cert string) error {
	_, err := d.Exec(`UPDATE peers SET certificate = ?, status = 'offline', updated_at = CURRENT_TIMESTAMP WHERE id = ?`,
		cert, id)
	return err
}

func (d *DB) CountPeers() (total, online int) {
	d.QueryRow("SELECT COUNT(*) FROM peers WHERE status != 'revoked'").Scan(&total)
	d.QueryRow("SELECT COUNT(*) FROM peers WHERE status = 'online'").Scan(&online)
	return
}

// Events

func (d *DB) CreatePeerEvent(peerID, eventType, details string) error {
	_, err := d.Exec(`INSERT INTO peer_events (peer_id, event_type, details) VALUES (?, ?, ?)`,
		peerID, eventType, details)
	return err
}

func (d *DB) ListPeerEvents(peerID string, limit int) ([]PeerEvent, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := d.Query(`SELECT id, peer_id, event_type, details, created_at
		FROM peer_events WHERE peer_id = ? ORDER BY created_at DESC LIMIT ?`, peerID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []PeerEvent
	for rows.Next() {
		var e PeerEvent
		var details sql.NullString
		if err := rows.Scan(&e.ID, &e.PeerID, &e.EventType, &details, &e.CreatedAt); err != nil {
			return nil, err
		}
		if details.Valid {
			e.Details = details.String
		}
		events = append(events, e)
	}
	return events, nil
}
