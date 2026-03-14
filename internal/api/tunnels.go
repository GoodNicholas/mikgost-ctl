package api

import (
	"encoding/json"
	"net/http"
	"time"

	"gitea.mikgost.local/Nicholas/mikgost-ctl/internal/middleware"
	"github.com/go-chi/chi/v5"
)

type TunnelPeer struct {
	IP        string `json:"ip"`
	Hostname  string `json:"hostname"`
	ConnectedAt string `json:"connected_at"`
	RxBytes   int64  `json:"rx_bytes"`
	TxBytes   int64  `json:"tx_bytes"`
}

type Tunnel struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	LocalAddr   string       `json:"local_addr"`
	RemoteAddr  string       `json:"remote_addr"`
	KemProfile  string       `json:"kem_profile"`
	CipherSuite string       `json:"cipher_suite"`
	Status      string       `json:"status"`
	RxBytes     int64        `json:"rx_bytes"`
	TxBytes     int64        `json:"tx_bytes"`
	Uptime      int          `json:"uptime_sec"`
	CreatedAt   string       `json:"created_at"`
	Peers       []TunnelPeer `json:"peers"`
}

// Mock tunnels in memory
var mockTunnels = []Tunnel{
	{ID: "tun-1", Name: "VPN-Moscow", LocalAddr: "0.0.0.0:4433", RemoteAddr: "10.0.1.1:4433", KemProfile: "ml-kem-768", CipherSuite: "TLS_AES_256_GCM_SHA384", Status: "active", RxBytes: 1073741824, TxBytes: 536870912, Uptime: 86400, CreatedAt: "2026-03-10T10:00:00Z", Peers: []TunnelPeer{
		{IP: "192.168.1.10", Hostname: "workstation-01", ConnectedAt: "2026-03-13T08:30:00Z", RxBytes: 524288000, TxBytes: 262144000},
		{IP: "192.168.1.15", Hostname: "server-db", ConnectedAt: "2026-03-13T12:00:00Z", RxBytes: 134217728, TxBytes: 67108864},
		{IP: "10.0.1.50", Hostname: "gateway-msk", ConnectedAt: "2026-03-10T10:05:00Z", RxBytes: 415236096, TxBytes: 207618048},
	}},
	{ID: "tun-2", Name: "VPN-SPB", LocalAddr: "0.0.0.0:4434", RemoteAddr: "10.0.2.1:4434", KemProfile: "saber", CipherSuite: "TLS_AES_128_GCM_SHA256", Status: "active", RxBytes: 268435456, TxBytes: 134217728, Uptime: 43200, CreatedAt: "2026-03-12T14:00:00Z", Peers: []TunnelPeer{
		{IP: "192.168.2.20", Hostname: "node-spb-1", ConnectedAt: "2026-03-12T14:10:00Z", RxBytes: 268435456, TxBytes: 134217728},
	}},
	{ID: "tun-3", Name: "VPN-Test", LocalAddr: "0.0.0.0:4435", RemoteAddr: "10.0.3.1:4435", KemProfile: "ml-kem-1024", CipherSuite: "TLS_AES_256_GCM_SHA384", Status: "down", RxBytes: 0, TxBytes: 0, Uptime: 0, CreatedAt: "2026-03-13T09:00:00Z", Peers: []TunnelPeer{}},
}

func (s *Server) handleListTunnels(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"tunnels": mockTunnels,
		"total":   len(mockTunnels),
	})
}

func (s *Server) handleGetTunnel(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	for _, t := range mockTunnels {
		if t.ID == id {
			writeJSON(w, http.StatusOK, t)
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "tunnel not found"})
}

func (s *Server) handleCreateTunnel(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string `json:"name"`
		LocalAddr   string `json:"local_addr"`
		RemoteAddr  string `json:"remote_addr"`
		KemProfile  string `json:"kem_profile"`
		CipherSuite string `json:"cipher_suite"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	tun := Tunnel{
		ID:          "tun-" + time.Now().Format("20060102150405"),
		Name:        req.Name,
		LocalAddr:   req.LocalAddr,
		RemoteAddr:  req.RemoteAddr,
		KemProfile:  req.KemProfile,
		CipherSuite: req.CipherSuite,
		Status:      "down",
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	}
	mockTunnels = append(mockTunnels, tun)

	userID := middleware.GetUserID(r)
	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(userID, username, "tunnel_create", tun.ID, tun.Name, ip)

	writeJSON(w, http.StatusCreated, tun)
}

func (s *Server) handleDeleteTunnel(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	for i, t := range mockTunnels {
		if t.ID == id {
			mockTunnels = append(mockTunnels[:i], mockTunnels[i+1:]...)

			userID := middleware.GetUserID(r)
			username := middleware.GetUsername(r)
			ip := middleware.GetClientIP(r)
			s.db.WriteAudit(userID, username, "tunnel_delete", id, t.Name, ip)

			writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "tunnel not found"})
}

func (s *Server) handleToggleTunnel(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	for i, t := range mockTunnels {
		if t.ID == id {
			if t.Status == "active" {
				mockTunnels[i].Status = "down"
				mockTunnels[i].Uptime = 0
			} else {
				mockTunnels[i].Status = "active"
				mockTunnels[i].Uptime = 1
			}

			userID := middleware.GetUserID(r)
			username := middleware.GetUsername(r)
			ip := middleware.GetClientIP(r)
			s.db.WriteAudit(userID, username, "tunnel_toggle", id, mockTunnels[i].Status, ip)

			s.hub.Broadcast("tunnels", map[string]interface{}{
				"event":  "tunnel_status",
				"id":     id,
				"status": mockTunnels[i].Status,
			})

			writeJSON(w, http.StatusOK, mockTunnels[i])
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "tunnel not found"})
}
