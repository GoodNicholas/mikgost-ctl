package api

import (
	"encoding/json"
	"net/http"

	"gitea.mikgost.local/Nicholas/mikgost-ctl/internal/middleware"
	"github.com/go-chi/chi/v5"
)

type Certificate struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Subject   string `json:"subject"`
	Issuer    string `json:"issuer"`
	NotBefore string `json:"not_before"`
	NotAfter  string `json:"not_after"`
	Algorithm string `json:"algorithm"`
	KeyBits   int    `json:"key_bits"`
	Status    string `json:"status"`
	Usage     string `json:"usage"`
}

var mockCerts = []Certificate{
	{ID: "cert-1", Name: "MIK-GOST CA", Type: "ca", Subject: "CN=MIK-GOST Root CA,O=NRNU MEPhI", Issuer: "self-signed", NotBefore: "2026-01-01T00:00:00Z", NotAfter: "2031-01-01T00:00:00Z", Algorithm: "Ed25519", KeyBits: 256, Status: "valid", Usage: "ca"},
	{ID: "cert-2", Name: "Gateway TLS", Type: "server", Subject: "CN=mik-gost-01.local", Issuer: "MIK-GOST Root CA", NotBefore: "2026-03-01T00:00:00Z", NotAfter: "2027-03-01T00:00:00Z", Algorithm: "Ed25519", KeyBits: 256, Status: "valid", Usage: "server_auth"},
	{ID: "cert-3", Name: "Client Auth", Type: "client", Subject: "CN=admin@mik-gost", Issuer: "MIK-GOST Root CA", NotBefore: "2026-03-01T00:00:00Z", NotAfter: "2027-03-01T00:00:00Z", Algorithm: "\u0413\u041e\u0421\u0422 \u0420 34.10-2012", KeyBits: 512, Status: "valid", Usage: "client_auth"},
	{ID: "cert-4", Name: "Expired Cert", Type: "server", Subject: "CN=old-gateway", Issuer: "MIK-GOST Root CA", NotBefore: "2025-01-01T00:00:00Z", NotAfter: "2026-01-01T00:00:00Z", Algorithm: "RSA", KeyBits: 2048, Status: "expired", Usage: "server_auth"},
}

func (s *Server) handleListCerts(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"certificates": mockCerts,
		"total":        len(mockCerts),
	})
}

func (s *Server) handleGetCert(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	for _, c := range mockCerts {
		if c.ID == id {
			writeJSON(w, http.StatusOK, c)
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "certificate not found"})
}

func (s *Server) handleDeleteCert(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	for i, c := range mockCerts {
		if c.ID == id {
			if c.Type == "ca" {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "cannot delete CA certificate"})
				return
			}
			mockCerts = append(mockCerts[:i], mockCerts[i+1:]...)

			userID := middleware.GetUserID(r)
			username := middleware.GetUsername(r)
			ip := middleware.GetClientIP(r)
			s.db.WriteAudit(userID, username, "cert_delete", id, c.Name, ip)

			writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "certificate not found"})
}

func (s *Server) handleGenerateCSR(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CommonName   string `json:"common_name"`
		Organization string `json:"organization"`
		Algorithm    string `json:"algorithm"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	userID := middleware.GetUserID(r)
	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(userID, username, "csr_generate", req.CommonName, req.Algorithm, ip)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"csr":     "-----BEGIN CERTIFICATE REQUEST-----\nMIIBYDCCAQYCAQAwZTELMAkGA1UEBhMCUlUxDzANBgNVBAgMBk1vc2NvdzEOMAwG\n...(mock CSR)...\n-----END CERTIFICATE REQUEST-----",
		"key_id":  "key-" + req.CommonName,
		"message": "CSR generated successfully",
	})
}
