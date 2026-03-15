package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"gitea.mikgost.local/Nicholas/mikgost-ctl/internal/middleware"
	"gitea.mikgost.local/Nicholas/mikgost-ctl/internal/store"

	"github.com/go-chi/chi/v5"
)

func (s *Server) handleListPeers(w http.ResponseWriter, r *http.Request) {
	peerType := r.URL.Query().Get("type")
	status := r.URL.Query().Get("status")

	peers, err := s.db.ListPeers(peerType, status)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if peers == nil {
		peers = []store.Peer{}
	}

	total, online := s.db.CountPeers()
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"peers": peers,
		"total": total,
		"online": online,
	})
}

func (s *Server) handleGetPeer(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	peer, err := s.db.GetPeerByID(id)
	if err != nil {
		if errors.Is(err, store.ErrPeerNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "peer not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, peer)
}

func (s *Server) handleCreatePeer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name       string `json:"name"`
		Type       string `json:"type"`
		Endpoint   string `json:"endpoint"`
		AllowedIPs string `json:"allowed_ips"`
		KEMProfile string `json:"kem_profile"`
		Metadata   string `json:"metadata"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	if req.Name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name is required"})
		return
	}
	validTypes := map[string]bool{"gateway": true, "client": true}
	if !validTypes[req.Type] {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "type must be 'gateway' or 'client'"})
		return
	}
	if req.KEMProfile == "" {
		req.KEMProfile = "ml-kem-768"
	}

	assignedIP, err := s.db.AllocateIP()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to allocate IP: " + err.Error()})
		return
	}

	peer, err := s.db.CreatePeer(req.Name, req.Type, "", req.Endpoint, req.AllowedIPs, assignedIP, req.KEMProfile, req.Metadata)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	userID := middleware.GetUserID(r)
	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(userID, username, "peer_create", peer.ID, req.Name+" ("+req.Type+")", ip)

	s.hub.Broadcast("peers", map[string]interface{}{"event": "peer_created", "peer": peer})

	writeJSON(w, http.StatusCreated, peer)
}

func (s *Server) handleUpdatePeer(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	existing, err := s.db.GetPeerByID(id)
	if err != nil {
		if errors.Is(err, store.ErrPeerNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "peer not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	var req map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	allowed := map[string]bool{"name": true, "endpoint": true, "allowed_ips": true, "kem_profile": true, "metadata": true}
	updates := make(map[string]interface{})
	for k, v := range req {
		if allowed[k] {
			updates[k] = v
		}
	}

	if err := s.db.UpdatePeer(id, updates); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	userID := middleware.GetUserID(r)
	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(userID, username, "peer_update", id, existing.Name, ip)

	updated, _ := s.db.GetPeerByID(id)
	s.hub.Broadcast("peers", map[string]interface{}{"event": "peer_updated", "peer": updated})

	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleRevokePeer(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	peer, err := s.db.GetPeerByID(id)
	if err != nil {
		if errors.Is(err, store.ErrPeerNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "peer not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if err := s.db.RevokePeer(id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	s.db.CreatePeerEvent(id, "error", "peer revoked by admin")

	userID := middleware.GetUserID(r)
	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(userID, username, "peer_revoke", id, peer.Name, ip)

	s.hub.Broadcast("peers", map[string]interface{}{"event": "peer_revoked", "peer_id": id})

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleDeletePeer(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	peer, err := s.db.GetPeerByID(id)
	if err != nil {
		if errors.Is(err, store.ErrPeerNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "peer not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if err := s.db.DeletePeer(id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	userID := middleware.GetUserID(r)
	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(userID, username, "peer_delete", id, peer.Name, ip)

	s.hub.Broadcast("peers", map[string]interface{}{"event": "peer_deleted", "peer_id": id})

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleGetPeerEvents(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	if _, err := s.db.GetPeerByID(id); err != nil {
		if errors.Is(err, store.ErrPeerNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "peer not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	limit := 50
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 200 {
			limit = v
		}
	}

	events, err := s.db.ListPeerEvents(id, limit)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if events == nil {
		events = []store.PeerEvent{}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{"events": events})
}

func (s *Server) handleGetPeerHealth(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	peer, err := s.db.GetPeerByID(id)
	if err != nil {
		if errors.Is(err, store.ErrPeerNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "peer not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"peer_id":    peer.ID,
		"name":       peer.Name,
		"status":     peer.Status,
		"last_seen":  peer.LastSeenAt,
		"last_hs":    peer.LastHandshakeAt,
		"bytes_rx":   peer.BytesRx,
		"bytes_tx":   peer.BytesTx,
		"kem":        peer.KEMProfile,
		"assigned_ip": peer.AssignedIP,
	})
}
