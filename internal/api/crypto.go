package api

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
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

	// Try to switch via IPC to daemon
	ipcApplied := false
	kemName := kemIDToName(id)
	if kemName != "" {
		if err := s.ipc.SetKEM(kemName); err == nil {
			ipcApplied = true
		}
	}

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
		"ipc_applied":  ipcApplied,
		"timestamp":    time.Now().UTC().Format(time.RFC3339),
	})

	resp := map[string]interface{}{
		"status":      "ok",
		"old_profile": oldProfile,
		"new_profile": id,
		"ipc_applied": ipcApplied,
	}
	if !ipcApplied {
		resp["warning"] = "IPC not connected: KEM switch saved locally but not applied to daemon"
	}
	writeJSON(w, http.StatusOK, resp)
}

// kemIDToName maps web UI profile IDs to daemon KEM names.
func kemIDToName(id string) string {
	switch id {
	case "ml-kem-768":
		return "ML-KEM-768"
	case "ml-kem-1024":
		return "ML-KEM-768" // maps to same daemon KEM
	case "saber":
		return "Saber-GOST"
	case "hqc-256":
		return "HQC-128"
	case "ecdhe-p256":
		return "P-256-DHKEM"
	case "gost-vko":
		return "GOST-VKO-256"
	default:
		return ""
	}
}

// benchAESGCMThroughput measures AES-256-GCM encryption throughput.
// Returns throughput in megabits per second.
func benchAESGCMThroughput(iterations, payloadSize int) float64 {
	key := make([]byte, 32)
	rand.Read(key)
	block, err := aes.NewCipher(key)
	if err != nil {
		return 0
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return 0
	}
	nonce := make([]byte, gcm.NonceSize())
	rand.Read(nonce)
	plaintext := make([]byte, payloadSize)
	rand.Read(plaintext)
	// Pre-allocate output buffer to avoid GC noise
	dst := make([]byte, 0, payloadSize+gcm.Overhead())

	start := time.Now()
	for i := 0; i < iterations; i++ {
		dst = gcm.Seal(dst[:0], nonce, plaintext, nil)
	}
	elapsed := time.Since(start)

	totalBytes := float64(iterations) * float64(payloadSize)
	totalBits := totalBytes * 8
	seconds := elapsed.Seconds()
	if seconds == 0 {
		return 0
	}
	return totalBits / seconds / 1_000_000 // Mbps
}

// benchX25519 benchmarks X25519 key generation and ECDH key exchange.
// Returns (keygen_avg_us, encaps_avg_us, handshake_avg_ms).
func benchX25519(iterations int) (keygenUs, encapsUs, handshakeMs float64) {
	// Warm up: generate a static peer key
	peerKey, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return 0, 0, 0
	}
	peerPub := peerKey.PublicKey()

	// Benchmark keygen
	start := time.Now()
	var lastKey *ecdh.PrivateKey
	for i := 0; i < iterations; i++ {
		lastKey, _ = ecdh.X25519().GenerateKey(rand.Reader)
	}
	keygenTotal := time.Since(start)

	// Benchmark encapsulation (ECDH operation)
	start = time.Now()
	for i := 0; i < iterations; i++ {
		lastKey.ECDH(peerPub)
	}
	encapsTotal := time.Since(start)

	n := float64(iterations)
	keygenUs = float64(keygenTotal.Microseconds()) / n
	encapsUs = float64(encapsTotal.Microseconds()) / n
	handshakeMs = (float64(keygenTotal.Microseconds()) + float64(encapsTotal.Microseconds())) / n / 1000.0

	return keygenUs, encapsUs, handshakeMs
}

// benchP256 benchmarks ECDH P-256 key generation and key exchange.
func benchP256(iterations int) (keygenUs, encapsUs, handshakeMs float64) {
	peerKey, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return 0, 0, 0
	}
	peerPub := peerKey.PublicKey()

	start := time.Now()
	var lastKey *ecdh.PrivateKey
	for i := 0; i < iterations; i++ {
		lastKey, _ = ecdh.P256().GenerateKey(rand.Reader)
	}
	keygenTotal := time.Since(start)

	start = time.Now()
	for i := 0; i < iterations; i++ {
		lastKey.ECDH(peerPub)
	}
	encapsTotal := time.Since(start)

	n := float64(iterations)
	keygenUs = float64(keygenTotal.Microseconds()) / n
	encapsUs = float64(encapsTotal.Microseconds()) / n
	handshakeMs = (float64(keygenTotal.Microseconds()) + float64(encapsTotal.Microseconds())) / n / 1000.0

	return keygenUs, encapsUs, handshakeMs
}

// benchRSA2048 benchmarks RSA-2048 keygen and encryption as a proxy for HQC-256.
func benchRSA2048(iterations int) (keygenUs, encapsUs, handshakeMs float64) {
	// RSA keygen is expensive; cap iterations for sanity
	keygenIter := iterations
	if keygenIter > 20 {
		keygenIter = 20
	}

	start := time.Now()
	var lastKey *rsa.PrivateKey
	for i := 0; i < keygenIter; i++ {
		lastKey, _ = rsa.GenerateKey(rand.Reader, 2048)
	}
	keygenTotal := time.Since(start)

	// If keygen was capped, generate one key for encaps benchmarking
	if lastKey == nil {
		lastKey, _ = rsa.GenerateKey(rand.Reader, 2048)
	}

	// Encapsulation proxy: OAEP encrypt a 32-byte shared secret
	secret := make([]byte, 32)
	rand.Read(secret)

	start = time.Now()
	for i := 0; i < iterations; i++ {
		rsa.EncryptOAEP(sha256.New(), rand.Reader, &lastKey.PublicKey, secret, nil)
	}
	encapsTotal := time.Since(start)

	// Use actual keygen iterations for per-op average
	keygenUs = float64(keygenTotal.Microseconds()) / float64(keygenIter)
	encapsUs = float64(encapsTotal.Microseconds()) / float64(iterations)
	handshakeMs = (keygenUs + encapsUs) / 1000.0

	return keygenUs, encapsUs, handshakeMs
}

// benchEd25519 benchmarks Ed25519 keygen + sign + verify as a proxy for GOST-VKO.
func benchEd25519(iterations int) (keygenUs, encapsUs, handshakeMs float64) {
	msg := make([]byte, 64)
	rand.Read(msg)

	// Keygen
	start := time.Now()
	var lastPriv ed25519.PrivateKey
	var lastPub ed25519.PublicKey
	for i := 0; i < iterations; i++ {
		lastPub, lastPriv, _ = ed25519.GenerateKey(rand.Reader)
	}
	keygenTotal := time.Since(start)

	// Encaps proxy: sign + verify
	start = time.Now()
	for i := 0; i < iterations; i++ {
		sig := ed25519.Sign(lastPriv, msg)
		ed25519.Verify(lastPub, msg, sig)
	}
	encapsTotal := time.Since(start)

	n := float64(iterations)
	keygenUs = float64(keygenTotal.Microseconds()) / n
	encapsUs = float64(encapsTotal.Microseconds()) / n
	handshakeMs = (float64(keygenTotal.Microseconds()) + float64(encapsTotal.Microseconds())) / n / 1000.0

	return keygenUs, encapsUs, handshakeMs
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

	// Clamp iterations to prevent DoS
	if req.Iterations > 10000 {
		req.Iterations = 10000
	}
	if req.PayloadSize > 1<<20 { // 1 MiB max
		req.PayloadSize = 1 << 20
	}

	type benchResult struct {
		KemID             string  `json:"kem_id"`
		HandshakeLatMs    float64 `json:"handshake_latency_ms"`
		ThroughputMbps    float64 `json:"throughput_mbps"`
		KeygenUs          float64 `json:"keygen_us"`
		EncapsUs          float64 `json:"encaps_us"`
		Iterations        int     `json:"iterations"`
		Status            string  `json:"status"`
		ProxyAlgorithm    string  `json:"proxy_algorithm"`
	}

	type profileBench struct {
		kemID   string
		proxy   string
		keygen  func(int) (float64, float64, float64) // returns keygen_us, encaps_us, handshake_ms
	}

	profiles := []profileBench{
		{"ml-kem-768", "X25519", func(n int) (float64, float64, float64) { return benchX25519(n) }},
		{"ml-kem-1024", "X25519", func(n int) (float64, float64, float64) { return benchX25519(n) }},
		{"saber", "X25519", func(n int) (float64, float64, float64) { return benchX25519(n) }},
		{"hqc-256", "RSA-2048-OAEP", func(n int) (float64, float64, float64) { return benchRSA2048(n) }},
		{"ecdhe-p256", "ECDH-P256 (native)", func(n int) (float64, float64, float64) { return benchP256(n) }},
		{"gost-vko", "Ed25519 sign+verify", func(n int) (float64, float64, float64) { return benchEd25519(n) }},
	}

	results := make([]benchResult, 0, len(profiles))
	for _, p := range profiles {
		keygenUs, encapsUs, handshakeMs := p.keygen(req.Iterations)
		throughput := benchAESGCMThroughput(req.Iterations, req.PayloadSize)

		// Round to 2 decimal places for cleaner output
		results = append(results, benchResult{
			KemID:          p.kemID,
			HandshakeLatMs: math.Round(handshakeMs*100) / 100,
			ThroughputMbps: math.Round(throughput*100) / 100,
			KeygenUs:       math.Round(keygenUs*100) / 100,
			EncapsUs:       math.Round(encapsUs*100) / 100,
			Iterations:     req.Iterations,
			Status:         "ipc_proxy",
			ProxyAlgorithm: p.proxy,
		})
	}

	userID := middleware.GetUserID(r)
	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(userID, username, "benchmark_run", "crypto",
		fmt.Sprintf("iterations=%d payload=%d", req.Iterations, req.PayloadSize), ip)

	writeJSON(w, http.StatusOK, map[string]interface{}{"results": results})
}
