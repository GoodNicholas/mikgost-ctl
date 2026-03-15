package api

import (
	"net/http"
	"os"
	"runtime"
	"time"
)

var startTime = time.Now()

func (s *Server) handleSystemInfo(w http.ResponseWriter, r *http.Request) {
	hostname, _ := os.Hostname()
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"hostname":    hostname,
		"model":       "Raspberry Pi 5",
		"version":     "1.0.0-dev",
		"uptime_sec":  int(time.Since(startTime).Seconds()),
		"go_version":  runtime.Version(),
		"arch":        runtime.GOARCH,
		"os":          runtime.GOOS,
		"num_cpu":     runtime.NumCPU(),
	})
}

func (s *Server) handleHealthCheck(w http.ResponseWriter, r *http.Request) {
	ipcConnected := s.ipc.Connected()
	resp := map[string]interface{}{
		"status":        "ok",
		"time":          time.Now().UTC().Format(time.RFC3339),
		"ipc_connected": ipcConnected,
	}
	if ipcConnected {
		if status, err := s.ipc.Status(); err == nil {
			resp["daemon_kem"] = status.KEM
			resp["daemon_cipher"] = status.Cipher
			resp["daemon_hash"] = status.Hash
			resp["active_connections"] = status.ActiveConnections
		}
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleGetAuditLogs(w http.ResponseWriter, r *http.Request) {
	entries, total, err := s.db.ListAuditLogs(100, 0)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"entries": entries,
		"total":   total,
	})
}

func (s *Server) handleVerifyAuditChain(w http.ResponseWriter, r *http.Request) {
	valid, count, err := s.db.VerifyAuditChain()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"valid": valid,
		"count": count,
	})
}

func (s *Server) handleListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.db.ListUsers()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"users": users})
}
