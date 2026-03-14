package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"gitea.mikgost.local/Nicholas/mikgost-ctl/internal/middleware"
	"gitea.mikgost.local/Nicholas/mikgost-ctl/internal/store"

	"github.com/pquerna/otp/totp"
)

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginResponse struct {
	AccessToken  string   `json:"access_token"`
	RefreshToken string   `json:"refresh_token"`
	User         userInfo `json:"user"`
}

type userInfo struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

type totpVerifyRequest struct {
	Code string `json:"code"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	user, err := s.db.GetUserByUsername(req.Username)
	if err != nil {
		slog.Warn("login failed: user not found", "username", req.Username)
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		return
	}

	if user.LockedUntil != nil && user.LockedUntil.After(time.Now()) {
		writeJSON(w, http.StatusTooManyRequests, map[string]string{"error": "account locked"})
		return
	}

	if !store.VerifyPassword(req.Password, user.PasswordHash) {
		s.db.IncrementFailedAttempts(user.ID)
		if user.FailedAttempts >= 4 {
			lockUntil := time.Now().Add(15 * time.Minute)
			s.db.LockUser(user.ID, lockUntil)
			slog.Warn("user locked", "username", user.Username)
		}
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		return
	}

	s.db.ResetFailedAttempts(user.ID)

	accessToken, err := s.jwt.GenerateAccessToken(user.ID, user.Username, user.Role)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "token generation failed"})
		return
	}

	refreshToken, err := s.jwt.GenerateRefreshToken(user.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "token generation failed"})
		return
	}

	sessionID := store.GenID()
	err = s.db.CreateSession(sessionID, user.ID, refreshToken,
		middleware.GetClientIP(r), r.UserAgent(), time.Now().Add(s.jwt.RefreshTTL()))
	if err != nil {
		slog.Error("session create failed", "error", err)
	}

	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(user.ID, user.Username, "login", "session", "", ip)

	writeJSON(w, http.StatusOK, loginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User: userInfo{
			ID:       user.ID,
			Username: user.Username,
			Role:     user.Role,
		},
	})
}

func (s *Server) handleRefresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	userID, err := s.jwt.ValidateRefreshToken(req.RefreshToken)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid refresh token"})
		return
	}

	user, err := s.db.GetUserByID(userID)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "user not found"})
		return
	}

	accessToken, err := s.jwt.GenerateAccessToken(user.ID, user.Username, user.Role)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "token generation failed"})
		return
	}

	newRefresh, err := s.jwt.GenerateRefreshToken(user.ID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "token generation failed"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"access_token":  accessToken,
		"refresh_token": newRefresh,
	})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)

	s.db.DeleteUserSessions(userID)
	s.db.WriteAudit(userID, username, "logout", "session", "", ip)

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleTOTPSetup(w http.ResponseWriter, r *http.Request) {
	username := middleware.GetUsername(r)
	userID := middleware.GetUserID(r)

	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "MIK-GOST",
		AccountName: username,
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to generate TOTP"})
		return
	}

	s.db.UpdateUserTOTP(userID, key.Secret(), false)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"secret": key.Secret(),
		"url":    key.URL(),
	})
}

func (s *Server) handleTOTPVerify(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)

	var req totpVerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	user, err := s.db.GetUserByID(userID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "user not found"})
		return
	}

	if !totp.Validate(req.Code, user.TOTPSecret) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid TOTP code"})
		return
	}

	if !user.TOTPEnabled {
		s.db.UpdateUserTOTP(userID, user.TOTPSecret, true)
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleGetMe(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r)
	user, err := s.db.GetUserByID(userID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "user not found"})
		return
	}
	writeJSON(w, http.StatusOK, userInfo{
		ID:       user.ID,
		Username: user.Username,
		Role:     user.Role,
	})
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
