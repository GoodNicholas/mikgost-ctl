package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"gitea.mikgost.local/Nicholas/mikgost-ctl/internal/middleware"
	"github.com/go-chi/chi/v5"
)

type TunnelPeer struct {
	IP          string `json:"ip"`
	Hostname    string `json:"hostname"`
	ConnectedAt string `json:"connected_at"`
	RxBytes     int64  `json:"rx_bytes"`
	TxBytes     int64  `json:"tx_bytes"`
}

// Tunnel represents a crypto gateway tunnel/operating mode instance.
type Tunnel struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Mode        string       `json:"mode"` // tls-reverse-proxy, site-to-site, remote-access, web-portal
	LocalAddr   string       `json:"local_addr"`
	RemoteAddr  string       `json:"remote_addr,omitempty"`
	KemProfile  string       `json:"kem_profile"`
	CipherSuite string       `json:"cipher_suite"`
	Status      string       `json:"status"`
	RxBytes     int64        `json:"rx_bytes"`
	TxBytes     int64        `json:"tx_bytes"`
	Uptime      int          `json:"uptime_sec"`
	CreatedAt   string       `json:"created_at"`
	Peers       []TunnelPeer `json:"peers"`

	// TLS Reverse Proxy fields
	BackendAddr string `json:"backend_addr,omitempty"`
	SNIRouting  bool   `json:"sni_routing,omitempty"`

	// Site-to-Site fields
	MutualTLS   bool `json:"mutual_tls,omitempty"`
	DPDInterval int  `json:"dpd_interval,omitempty"`
	AutoReconn  bool `json:"auto_reconnect,omitempty"`

	// Remote Access fields
	AddrPool    string `json:"addr_pool,omitempty"`
	SplitTunnel bool   `json:"split_tunnel,omitempty"`

	// Web Portal fields
	ProxyTarget string `json:"proxy_target,omitempty"`
}

var validModes = map[string]bool{
	"tls-reverse-proxy": true,
	"site-to-site":      true,
	"remote-access":     true,
	"web-portal":        true,
}

// Mock tunnels — one per operating mode
var mockTunnels = []Tunnel{
	{
		ID: "tun-1", Name: "Web-Backend", Mode: "tls-reverse-proxy",
		LocalAddr: "0.0.0.0:4433", BackendAddr: "192.168.1.100:443",
		KemProfile: "ml-kem-768", CipherSuite: "TLS_AES_256_GCM_SHA384",
		SNIRouting: true, MutualTLS: false,
		Status: "active", RxBytes: 1073741824, TxBytes: 536870912, Uptime: 86400,
		CreatedAt: "2026-03-10T10:00:00Z",
		Peers: []TunnelPeer{
			{IP: "192.168.1.10", Hostname: "workstation-01", ConnectedAt: "2026-03-13T08:30:00Z", RxBytes: 524288000, TxBytes: 262144000},
			{IP: "192.168.1.15", Hostname: "server-db", ConnectedAt: "2026-03-13T12:00:00Z", RxBytes: 134217728, TxBytes: 67108864},
		},
	},
	{
		ID: "tun-2", Name: "SPB-Office", Mode: "site-to-site",
		LocalAddr: "0.0.0.0:4434", RemoteAddr: "203.0.113.10:4434",
		KemProfile: "saber", CipherSuite: "TLS_AES_128_GCM_SHA256",
		MutualTLS: true, DPDInterval: 30, AutoReconn: true,
		Status: "active", RxBytes: 268435456, TxBytes: 134217728, Uptime: 43200,
		CreatedAt: "2026-03-12T14:00:00Z",
		Peers: []TunnelPeer{
			{IP: "203.0.113.10", Hostname: "gateway-spb", ConnectedAt: "2026-03-12T14:10:00Z", RxBytes: 268435456, TxBytes: 134217728},
		},
	},
	{
		ID: "tun-3", Name: "Remote-Workers", Mode: "remote-access",
		LocalAddr: "0.0.0.0:4435",
		KemProfile: "ml-kem-1024", CipherSuite: "TLS_AES_256_GCM_SHA384",
		AddrPool: "10.8.0.0/24", SplitTunnel: true,
		Status: "active", RxBytes: 67108864, TxBytes: 33554432, Uptime: 7200,
		CreatedAt: "2026-03-13T09:00:00Z",
		Peers: []TunnelPeer{
			{IP: "10.8.0.2", Hostname: "laptop-ivanov", ConnectedAt: "2026-03-15T10:00:00Z", RxBytes: 33554432, TxBytes: 16777216},
			{IP: "10.8.0.3", Hostname: "laptop-petrov", ConnectedAt: "2026-03-15T11:30:00Z", RxBytes: 16777216, TxBytes: 8388608},
		},
	},
	{
		ID: "tun-4", Name: "Contractor-Portal", Mode: "web-portal",
		LocalAddr: "0.0.0.0:4436",
		KemProfile: "ecdhe-p256", CipherSuite: "TLS_AES_256_GCM_SHA384",
		ProxyTarget: "http://192.168.1.50:8080",
		Status: "down", RxBytes: 0, TxBytes: 0, Uptime: 0,
		CreatedAt: "2026-03-14T15:00:00Z",
		Peers: []TunnelPeer{},
	},
}

func (s *Server) handleListTunnels(w http.ResponseWriter, r *http.Request) {
	mode := r.URL.Query().Get("mode")

	var filtered []Tunnel
	if mode != "" {
		for _, t := range mockTunnels {
			if t.Mode == mode {
				filtered = append(filtered, t)
			}
		}
	} else {
		filtered = mockTunnels
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"tunnels": filtered,
		"total":   len(filtered),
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
		Mode        string `json:"mode"`
		LocalAddr   string `json:"local_addr"`
		RemoteAddr  string `json:"remote_addr"`
		KemProfile  string `json:"kem_profile"`
		CipherSuite string `json:"cipher_suite"`
		BackendAddr string `json:"backend_addr"`
		SNIRouting  bool   `json:"sni_routing"`
		MutualTLS   bool   `json:"mutual_tls"`
		DPDInterval int    `json:"dpd_interval"`
		AutoReconn  bool   `json:"auto_reconnect"`
		AddrPool    string `json:"addr_pool"`
		SplitTunnel bool   `json:"split_tunnel"`
		ProxyTarget string `json:"proxy_target"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	if !validModes[req.Mode] {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": fmt.Sprintf("invalid mode: %s", req.Mode),
		})
		return
	}

	tun := Tunnel{
		ID:          fmt.Sprintf("tun-%d", time.Now().UnixMilli()),
		Name:        req.Name,
		Mode:        req.Mode,
		LocalAddr:   req.LocalAddr,
		RemoteAddr:  req.RemoteAddr,
		KemProfile:  req.KemProfile,
		CipherSuite: req.CipherSuite,
		BackendAddr: req.BackendAddr,
		SNIRouting:  req.SNIRouting,
		MutualTLS:   req.MutualTLS,
		DPDInterval: req.DPDInterval,
		AutoReconn:  req.AutoReconn,
		AddrPool:    req.AddrPool,
		SplitTunnel: req.SplitTunnel,
		ProxyTarget: req.ProxyTarget,
		Status:      "down",
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
		Peers:       []TunnelPeer{},
	}
	mockTunnels = append(mockTunnels, tun)

	userID := middleware.GetUserID(r)
	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(userID, username, "tunnel_create", tun.ID,
		fmt.Sprintf("mode=%s name=%s", tun.Mode, tun.Name), ip)

	s.hub.Broadcast("tunnels", map[string]interface{}{
		"event": "tunnel_created",
		"id":    tun.ID,
		"mode":  tun.Mode,
		"name":  tun.Name,
	})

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

			s.hub.Broadcast("tunnels", map[string]interface{}{
				"event": "tunnel_deleted",
				"id":    id,
			})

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
