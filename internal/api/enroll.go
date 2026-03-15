package api

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"net/http"
	"time"

	"gitea.mikgost.local/Nicholas/mikgost-ctl/internal/middleware"
	"gitea.mikgost.local/Nicholas/mikgost-ctl/internal/store"
)

type enrollRequest struct {
	Token     string `json:"token"`
	Name      string `json:"name"`
	PublicKey string `json:"public_key"`
}

type enrollResponse struct {
	PeerID      string `json:"peer_id"`
	Certificate string `json:"certificate"`
	CACert      string `json:"ca_cert"`
	AssignedIP  string `json:"assigned_ip"`
	KEMProfile  string `json:"kem_profile"`
	ServerAddr  string `json:"server_addr"`
	ServerPort  int    `json:"server_port"`
}

func (s *Server) handleEnroll(w http.ResponseWriter, r *http.Request) {
	var req enrollRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	if req.Token == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "token is required"})
		return
	}

	inv, err := s.db.ValidateAndUseToken(req.Token)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrInvalidToken):
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid token"})
		case errors.Is(err, store.ErrInvitationExpired):
			writeJSON(w, http.StatusGone, map[string]string{"error": "invitation expired"})
		case errors.Is(err, store.ErrInvitationUsed):
			writeJSON(w, http.StatusConflict, map[string]string{"error": "invitation max uses reached"})
		default:
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		return
	}

	// Use invitation name or request name
	peerName := inv.Name
	if req.Name != "" {
		peerName = req.Name
	}
	if peerName == "" {
		peerName = "peer-" + store.GenID()[:8]
	}

	// Allocate VPN IP
	assignedIP, err := s.db.AllocateIP()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "IP allocation failed"})
		return
	}

	allowedIPs := inv.AllowedIPs
	if allowedIPs == "" {
		allowedIPs = assignedIP + "/32"
	}

	// Create peer
	peer, err := s.db.CreatePeer(peerName, inv.Type, req.PublicKey, "", allowedIPs, assignedIP, inv.KEMProfile, "")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "peer creation failed"})
		return
	}

	// Issue certificate for the peer
	certPEM, caCertPEM, err := s.issuePeerCertificate(peer.ID, peerName)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "certificate issuance failed"})
		return
	}

	if err := s.db.SetPeerCertificate(peer.ID, certPEM); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "certificate storage failed"})
		return
	}

	s.db.CreatePeerEvent(peer.ID, "connected", "enrolled via invitation "+inv.ID)

	ip := middleware.GetClientIP(r)
	s.db.WriteAudit("system", "enrollment", "peer_enroll", peer.ID, peerName+" via inv:"+inv.ID, ip)

	s.hub.Broadcast("peers", map[string]interface{}{"event": "peer_enrolled", "peer_id": peer.ID, "name": peerName})

	// Get server address from pool config
	pool, _ := s.db.GetAddressPool()
	serverAddr := ""
	if pool != nil {
		serverAddr = pool.GatewayIP
	}

	writeJSON(w, http.StatusOK, enrollResponse{
		PeerID:      peer.ID,
		Certificate: certPEM,
		CACert:      caCertPEM,
		AssignedIP:  assignedIP,
		KEMProfile:  inv.KEMProfile,
		ServerAddr:  serverAddr,
		ServerPort:  4433,
	})
}

// issuePeerCertificate generates a self-signed CA (if not cached) and issues a client cert.
// In production this should use a persistent CA stored in the DB.
func (s *Server) issuePeerCertificate(peerID, peerName string) (certPEM, caCertPEM string, err error) {
	// Generate CA key (ephemeral for now — will be persisted in DB later)
	caKey, caCert, err := s.getOrCreateCA()
	if err != nil {
		return "", "", err
	}

	// Generate peer key
	peerKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", "", err
	}

	serialNumber, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return "", "", err
	}

	template := &x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			CommonName:   peerName,
			Organization: []string{"MIK-GOST"},
		},
		NotBefore:             time.Now().Add(-1 * time.Minute),
		NotAfter:              time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
	}

	certDER, err := x509.CreateCertificate(rand.Reader, template, caCert, &peerKey.PublicKey, caKey)
	if err != nil {
		return "", "", err
	}

	certBlock := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certDER})
	keyDER, _ := x509.MarshalECPrivateKey(peerKey)
	keyBlock := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})

	// Return cert + key concatenated, and CA cert separately
	fullCert := string(certBlock) + string(keyBlock)

	caCertDER := caCert.Raw
	caCertBlock := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caCertDER})

	return fullCert, string(caCertBlock), nil
}

// getOrCreateCA returns (or creates) the internal CA. Persisted in config table.
func (s *Server) getOrCreateCA() (*ecdsa.PrivateKey, *x509.Certificate, error) {
	// Try loading from DB config
	caKeyPEM, err1 := s.db.GetConfig("ca.private_key")
	caCertPEM, err2 := s.db.GetConfig("ca.certificate")
	if err1 == nil && err2 == nil && caKeyPEM != "" && caCertPEM != "" {
		keyBlock, _ := pem.Decode([]byte(caKeyPEM))
		if keyBlock != nil {
			key, err := x509.ParseECPrivateKey(keyBlock.Bytes)
			if err == nil {
				certBlock, _ := pem.Decode([]byte(caCertPEM))
				if certBlock != nil {
					cert, err := x509.ParseCertificate(certBlock.Bytes)
					if err == nil {
						return key, cert, nil
					}
				}
			}
		}
	}

	// Generate new CA
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}

	serialNumber, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, nil, err
	}

	caTemplate := &x509.Certificate{
		SerialNumber: serialNumber,
		Subject: pkix.Name{
			CommonName:   "MIK-GOST Internal CA",
			Organization: []string{"MIK-GOST"},
		},
		NotBefore:             time.Now().Add(-1 * time.Minute),
		NotAfter:              time.Now().Add(10 * 365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLen:            1,
	}

	caCertDER, err := x509.CreateCertificate(rand.Reader, caTemplate, caTemplate, &caKey.PublicKey, caKey)
	if err != nil {
		return nil, nil, err
	}
	caCert, err := x509.ParseCertificate(caCertDER)
	if err != nil {
		return nil, nil, err
	}

	// Persist to DB
	keyDER, _ := x509.MarshalECPrivateKey(caKey)
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caCertDER})

	s.db.SetConfig("ca.private_key", string(keyPEM))
	s.db.SetConfig("ca.certificate", string(certPEM))

	return caKey, caCert, nil
}
