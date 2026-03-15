package api

import (
	"encoding/json"
	"net/http"

	"gitea.mikgost.local/Nicholas/mikgost-ctl/internal/middleware"

	"github.com/go-chi/chi/v5"
)

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	if req.Username == "" || req.Password == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "username and password required"})
		return
	}

	validRoles := map[string]bool{"admin": true, "operator": true, "auditor": true, "api": true}
	if !validRoles[req.Role] {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid role, must be: admin, operator, auditor, api"})
		return
	}

	if existing, _ := s.db.GetUserByUsername(req.Username); existing != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "username already exists"})
		return
	}

	user, err := s.db.CreateUser(req.Username, req.Password, req.Role)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	userID := middleware.GetUserID(r)
	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(userID, username, "user_create", req.Username, req.Role, ip)

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"user": map[string]interface{}{
			"id":       user.ID,
			"username": user.Username,
			"role":     user.Role,
		},
	})
}

func (s *Server) handleUpdateUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req struct {
		Role     string `json:"role,omitempty"`
		Password string `json:"password,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	user, err := s.db.GetUserByID(id)
	if err != nil || user == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
		return
	}

	if req.Role != "" {
		validRoles := map[string]bool{"admin": true, "operator": true, "auditor": true, "api": true}
		if !validRoles[req.Role] {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid role"})
			return
		}
		if err := s.db.UpdateUserRole(user.ID, req.Role); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
	}

	if req.Password != "" {
		if err := s.db.UpdateUserPassword(user.ID, req.Password); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
	}

	callerID := middleware.GetUserID(r)
	callerName := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(callerID, callerName, "user_update", user.Username, "", ip)

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleDeleteUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	user, err := s.db.GetUserByID(id)
	if err != nil || user == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
		return
	}

	// Prevent deleting the last admin
	if user.Role == "admin" {
		users, _ := s.db.ListUsers()
		adminCount := 0
		for _, u := range users {
			if u.Role == "admin" {
				adminCount++
			}
		}
		if adminCount <= 1 {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "cannot delete the last admin"})
			return
		}
	}

	if err := s.db.DeleteUser(id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	callerID := middleware.GetUserID(r)
	callerName := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(callerID, callerName, "user_delete", user.Username, "", ip)

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
