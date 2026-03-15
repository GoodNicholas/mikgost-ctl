package api

import (
	"encoding/json"
	"errors"
	"image/png"
	"net/http"
	"time"

	"gitea.mikgost.local/Nicholas/mikgost-ctl/internal/middleware"
	"gitea.mikgost.local/Nicholas/mikgost-ctl/internal/store"

	"github.com/boombuler/barcode"
	"github.com/boombuler/barcode/qr"
	"github.com/go-chi/chi/v5"
)

func (s *Server) handleListInvitations(w http.ResponseWriter, r *http.Request) {
	invitations, err := s.db.ListInvitations()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if invitations == nil {
		invitations = []store.Invitation{}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"invitations": invitations})
}

func (s *Server) handleCreateInvitation(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Type       string `json:"type"`
		Name       string `json:"name"`
		AllowedIPs string `json:"allowed_ips"`
		KEMProfile string `json:"kem_profile"`
		MaxUses    int    `json:"max_uses"`
		TTLMinutes int    `json:"ttl_minutes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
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
	if req.MaxUses <= 0 {
		req.MaxUses = 1
	}
	if req.TTLMinutes <= 0 {
		req.TTLMinutes = 60 // default 1 hour
	}

	ttl := time.Duration(req.TTLMinutes) * time.Minute
	userID := middleware.GetUserID(r)

	inv, rawToken, err := s.db.CreateInvitation(req.Type, req.Name, req.AllowedIPs, req.KEMProfile, userID, req.MaxUses, ttl)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(userID, username, "invitation_create", inv.ID, req.Type+" ("+req.Name+")", ip)

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"invitation": inv,
		"token":      rawToken,
	})
}

func (s *Server) handleGetInvitation(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	inv, err := s.db.GetInvitationByID(id)
	if err != nil {
		if errors.Is(err, store.ErrInvitationNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "invitation not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, inv)
}

func (s *Server) handleDeleteInvitation(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	inv, err := s.db.GetInvitationByID(id)
	if err != nil {
		if errors.Is(err, store.ErrInvitationNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "invitation not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	if err := s.db.DeleteInvitation(id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	userID := middleware.GetUserID(r)
	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(userID, username, "invitation_delete", id, inv.Type, ip)

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleInvitationQR(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	token := r.URL.Query().Get("token")

	if token == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "token query parameter required"})
		return
	}

	// Verify invitation exists
	_, err := s.db.GetInvitationByID(id)
	if err != nil {
		if errors.Is(err, store.ErrInvitationNotFound) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "invitation not found"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	// Build enrollment URL: mik-connect://enroll?server=<host>&token=<token>
	host := r.Host
	enrollURL := "mik-connect://enroll?server=" + host + "&token=" + token

	qrCode, err := qr.Encode(enrollURL, qr.M, qr.Auto)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to generate QR"})
		return
	}
	qrCode, err = barcode.Scale(qrCode, 300, 300)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to scale QR"})
		return
	}

	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	png.Encode(w, qrCode)
}

func (s *Server) handleGetAddressPool(w http.ResponseWriter, r *http.Request) {
	pool, err := s.db.GetAddressPool()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, pool)
}
