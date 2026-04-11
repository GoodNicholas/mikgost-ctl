package api

import (
	"net/http"
	"time"
)

// handleVPNStatus returns the VPN subsystem status from the daemon.
func (s *Server) handleVPNStatus(w http.ResponseWriter, r *http.Request) {
	status, err := s.ipc.VPNStatus()
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"vpn_enabled": false,
			"error":       err.Error(),
		})
		return
	}
	writeJSON(w, http.StatusOK, status)
}

// vpnPeerResponse is the JSON shape returned by /api/v1/vpn/peers.
type vpnPeerResponse struct {
	SessionID     string `json:"session_id"`
	PeerID        string `json:"peer_id"`
	PeerName      string `json:"peer_name"`
	AssignedIP    string `json:"assigned_ip"`
	PeerAddr      string `json:"peer_addr"`
	BytesRx       uint64 `json:"bytes_rx"`
	BytesTx       uint64 `json:"bytes_tx"`
	PacketsRx     uint64 `json:"packets_rx"`
	PacketsTx     uint64 `json:"packets_tx"`
	ReplayDrops   uint64 `json:"replay_drops"`
	DecryptErrors uint64 `json:"decrypt_errors"`
	ConnectedAt   string `json:"connected_at"`
	LastSeen      string `json:"last_seen"`
	UptimeSec     int64  `json:"uptime_sec"`
}

// handleVPNPeers returns the list of connected VPN peers.
func (s *Server) handleVPNPeers(w http.ResponseWriter, r *http.Request) {
	peers, err := s.ipc.VPNPeers()
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"count": 0,
			"peers": []interface{}{},
			"error": err.Error(),
		})
		return
	}

	now := time.Now().Unix()
	resp := make([]vpnPeerResponse, 0, len(peers))
	for _, p := range peers {
		resp = append(resp, vpnPeerResponse{
			SessionID:     p.SessionID,
			PeerID:        p.PeerID,
			PeerName:      p.PeerName,
			AssignedIP:    p.AssignedIP,
			PeerAddr:      p.PeerAddr,
			BytesRx:       p.BytesRx,
			BytesTx:       p.BytesTx,
			PacketsRx:     p.PacketsRx,
			PacketsTx:     p.PacketsTx,
			ReplayDrops:   p.ReplayDrops,
			DecryptErrors: p.DecryptErrors,
			ConnectedAt:   time.Unix(p.ConnectedAt, 0).UTC().Format(time.RFC3339),
			LastSeen:      time.Unix(p.LastSeen, 0).UTC().Format(time.RFC3339),
			UptimeSec:     now - p.ConnectedAt,
		})
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"count": len(resp),
		"peers": resp,
	})

	// Broadcast to websocket tunnel channel so UI updates in real-time
	s.hub.Broadcast("tunnels", map[string]interface{}{
		"event":       "vpn_peers",
		"active_vpn":  len(resp),
		"peers":       resp,
	})
}
