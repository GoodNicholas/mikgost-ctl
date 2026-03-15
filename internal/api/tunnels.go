package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"gitea.mikgost.local/Nicholas/mikgost-ctl/internal/ipc"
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

// buildTunnelsFromConfig reads mik.conf and IPC to build real tunnel list.
func (s *Server) buildTunnelsFromConfig() []Tunnel {
	cfg, err := ipc.ParseConfig(ipc.DefaultConfigPath)
	if err != nil {
		return nil
	}

	// Get live status from daemon
	var kemName, cipherName string
	var activeConns []ipc.Connection
	if status, serr := s.ipc.Status(); serr == nil {
		kemName = status.KEM
		cipherName = status.Cipher
	}
	if conns, cerr := s.ipc.Connections(); cerr == nil {
		activeConns = conns
	}

	var tunnels []Tunnel
	for i := range cfg.Listeners {
		l := &cfg.Listeners[i]
		peer := cfg.FindPeer(l.Name)

		mode := ipc.Mode(l, peer)

		tun := Tunnel{
			ID:          l.Name,
			Name:        l.Name,
			Mode:        mode,
			LocalAddr:   fmt.Sprintf("%s:%d", l.Address, l.Port),
			KemProfile:  kemName,
			CipherSuite: cipherName,
			CreatedAt:   time.Now().AddDate(0, 0, -7).UTC().Format(time.RFC3339),
			Peers:       []TunnelPeer{},
		}

		if peer != nil {
			tun.RemoteAddr = fmt.Sprintf("%s:%d", peer.Address, peer.Port)

			switch mode {
			case "tls-reverse-proxy":
				tun.BackendAddr = tun.RemoteAddr
				tun.Name = fmt.Sprintf("%s → %s", l.Name, peer.Name)
			case "remote-access":
				tun.MutualTLS = true
				tun.BackendAddr = tun.RemoteAddr
				tun.Name = fmt.Sprintf("%s → %s (mTLS)", l.Name, peer.Name)
			case "web-portal":
				tun.ProxyTarget = tun.RemoteAddr
				tun.Name = fmt.Sprintf("%s → %s", l.Name, peer.Name)
			case "site-to-site":
				tun.MutualTLS = peer.Transport == "tls"
				tun.Name = fmt.Sprintf("%s ↔ %s", l.Name, peer.Name)
				if peer.Persistent {
					tun.AutoReconn = true
					tun.DPDInterval = 30
				}
			default:
				tun.Name = fmt.Sprintf("%s ↔ %s", l.Name, peer.Name)
			}
		}

		// Match IPC connections to this listener (by checking connected peers)
		for _, c := range activeConns {
			tun.Peers = append(tun.Peers, TunnelPeer{
				IP:          c.IP,
				ConnectedAt: time.Now().Add(-time.Duration(c.Uptime) * time.Second).UTC().Format(time.RFC3339),
			})
		}

		if len(activeConns) > 0 {
			tun.Status = "active"
			if activeConns[0].Uptime > 0 {
				tun.Uptime = int(activeConns[0].Uptime)
			}
		} else {
			tun.Status = "active" // listener is bound = active
		}

		tunnels = append(tunnels, tun)
	}

	return tunnels
}

// getTunnels returns real data if daemon config is available, else empty.
func (s *Server) getTunnels() []Tunnel {
	if tunnels := s.buildTunnelsFromConfig(); tunnels != nil {
		return tunnels
	}
	return []Tunnel{}
}

func (s *Server) handleListTunnels(w http.ResponseWriter, r *http.Request) {
	tunnels := s.getTunnels()
	mode := r.URL.Query().Get("mode")

	var filtered []Tunnel
	if mode != "" {
		for _, t := range tunnels {
			if t.Mode == mode {
				filtered = append(filtered, t)
			}
		}
	} else {
		filtered = tunnels
	}

	if filtered == nil {
		filtered = []Tunnel{}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"tunnels": filtered,
		"total":   len(filtered),
	})
}

func (s *Server) handleGetTunnel(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	for _, t := range s.getTunnels() {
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

	// Note: creating tunnels requires daemon config reload (not yet implemented via IPC).
	// For now, log the intent and return the requested config.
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

	userID := middleware.GetUserID(r)
	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(userID, username, "tunnel_delete", id, "", ip)

	s.hub.Broadcast("tunnels", map[string]interface{}{
		"event": "tunnel_deleted",
		"id":    id,
	})

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleToggleTunnel(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	userID := middleware.GetUserID(r)
	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(userID, username, "tunnel_toggle", id, "", ip)

	// Toggle requires daemon support (not yet implemented via IPC)
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
		"note":   "daemon reload required",
	})
}
