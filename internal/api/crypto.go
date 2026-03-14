package api

import (
	"encoding/json"
	"net/http"
	"time"

	"gitea.mikgost.local/Nicholas/mikgost-ctl/internal/middleware"

	"github.com/go-chi/chi/v5"
)

type KemProfile struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Type        string  `json:"type"`
	Standard    string  `json:"standard"`
	State       string  `json:"state"`
	KeySize     int     `json:"key_size"`
	SecurityLvl int     `json:"security_level"`
	LatencyMs   float64 `json:"latency_ms,omitempty"`
}

var mockProfiles = []KemProfile{
	{ID: "ml-kem-768", Name: "ML-KEM-768", Type: "pqc_lattice", Standard: "NIST FIPS 203", State: "active", KeySize: 1088, SecurityLvl: 3, LatencyMs: 0.12},
	{ID: "ml-kem-1024", Name: "ML-KEM-1024", Type: "pqc_lattice", Standard: "NIST FIPS 203", State: "standby", KeySize: 1568, SecurityLvl: 5, LatencyMs: 0.18},
	{ID: "saber", Name: "Saber", Type: "pqc_lattice", Standard: "NIST Round 3", State: "standby", KeySize: 1312, SecurityLvl: 3, LatencyMs: 0.15},
	{ID: "hqc-256", Name: "HQC-256", Type: "pqc_code", Standard: "NIST Round 4", State: "standby", KeySize: 7245, SecurityLvl: 5, LatencyMs: 2.1},
	{ID: "ecdhe-p256", Name: "ECDHE-P256", Type: "classical", Standard: "NIST SP 800-56A", State: "standby", KeySize: 256, SecurityLvl: 1, LatencyMs: 0.05},
	{ID: "gost-vko", Name: "ГОСТ VKO", Type: "classical", Standard: "ГОСТ Р 34.10-2012", State: "standby", KeySize: 512, SecurityLvl: 2, LatencyMs: 0.08},
}

var activeProfileID = "ml-kem-768"

func (s *Server) handleGetProfiles(w http.ResponseWriter, r *http.Request) {
	profiles := make([]KemProfile, len(mockProfiles))
	copy(profiles, mockProfiles)
	for i := range profiles {
		if profiles[i].ID == activeProfileID {
			profiles[i].State = "active"
		} else {
			profiles[i].State = "standby"
		}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"profiles":       profiles,
		"active_profile": activeProfileID,
	})
}

func (s *Server) handleGetProfile(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	for _, p := range mockProfiles {
		if p.ID == id {
			if p.ID == activeProfileID {
				p.State = "active"
			}
			writeJSON(w, http.StatusOK, p)
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "profile not found"})
}

func (s *Server) handleActivateProfile(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	found := false
	for _, p := range mockProfiles {
		if p.ID == id {
			found = true
			break
		}
	}
	if !found {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "profile not found"})
		return
	}

	oldProfile := activeProfileID
	activeProfileID = id

	userID := middleware.GetUserID(r)
	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(userID, username, "kem_switch", id, oldProfile+" -> "+id, ip)

	// Notify WebSocket clients
	s.hub.Broadcast("crypto", map[string]interface{}{
		"event":        "profile_switched",
		"old_profile":  oldProfile,
		"new_profile":  id,
		"timestamp":    time.Now().UTC().Format(time.RFC3339),
	})

	writeJSON(w, http.StatusOK, map[string]string{
		"status":      "ok",
		"old_profile": oldProfile,
		"new_profile": id,
	})
}

func (s *Server) handleRunBenchmark(w http.ResponseWriter, r *http.Request) {
	type benchReq struct {
		Iterations  int `json:"iterations"`
		PayloadSize int `json:"payload_size"`
	}
	var req benchReq
	json.NewDecoder(r.Body).Decode(&req)
	if req.Iterations == 0 {
		req.Iterations = 100
	}
	if req.PayloadSize == 0 {
		req.PayloadSize = 1024
	}

	// Mock benchmark results
	results := []map[string]interface{}{
		{"kem_id": "ml-kem-768", "handshake_latency_ms": 0.12, "throughput_mbps": 850.0, "iterations": req.Iterations},
		{"kem_id": "ml-kem-1024", "handshake_latency_ms": 0.18, "throughput_mbps": 720.0, "iterations": req.Iterations},
		{"kem_id": "saber", "handshake_latency_ms": 0.15, "throughput_mbps": 790.0, "iterations": req.Iterations},
		{"kem_id": "hqc-256", "handshake_latency_ms": 2.1, "throughput_mbps": 340.0, "iterations": req.Iterations},
		{"kem_id": "ecdhe-p256", "handshake_latency_ms": 0.05, "throughput_mbps": 1200.0, "iterations": req.Iterations},
		{"kem_id": "gost-vko", "handshake_latency_ms": 0.08, "throughput_mbps": 980.0, "iterations": req.Iterations},
	}

	userID := middleware.GetUserID(r)
	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(userID, username, "benchmark_run", "crypto", "", ip)

	writeJSON(w, http.StatusOK, map[string]interface{}{"results": results})
}
