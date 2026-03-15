package api

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// ── Ping ──

func (s *Server) handlePing(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Host  string `json:"host"`
		Count int    `json:"count"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Host == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "host required"})
		return
	}

	if !isValidHost(req.Host) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid host"})
		return
	}

	count := req.Count
	if count <= 0 || count > 10 {
		count = 4
	}

	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, "ping", "-c", fmt.Sprintf("%d", count), "-W", "3", req.Host).CombinedOutput()
	result := string(out)
	success := err == nil

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"host":    req.Host,
		"success": success,
		"output":  result,
	})
}

// ── Traceroute ──

func (s *Server) handleTraceroute(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Host string `json:"host"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Host == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "host required"})
		return
	}

	if !isValidHost(req.Host) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid host"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	// Try traceroute first, fall back to tracepath
	cmd := exec.CommandContext(ctx, "traceroute", "-m", "15", "-w", "2", req.Host)
	out, err := cmd.CombinedOutput()
	if err != nil {
		// Fallback to tracepath (available on most Linux)
		cmd = exec.CommandContext(ctx, "tracepath", req.Host)
		out, err = cmd.CombinedOutput()
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"host":    req.Host,
		"success": err == nil,
		"output":  string(out),
	})
}

// ── DNS Lookup ──

func (s *Server) handleDNSLookup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Host string `json:"host"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Host == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "host required"})
		return
	}

	if !isValidHost(req.Host) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid host"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	resolver := &net.Resolver{}
	addrs, err := resolver.LookupHost(ctx, req.Host)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"host":    req.Host,
			"success": false,
			"error":   err.Error(),
			"records": []string{},
		})
		return
	}

	// Also try MX, TXT, NS records
	mx, _ := resolver.LookupMX(ctx, req.Host)
	ns, _ := resolver.LookupNS(ctx, req.Host)
	txt, _ := resolver.LookupTXT(ctx, req.Host)

	mxStrs := make([]string, 0, len(mx))
	for _, m := range mx {
		mxStrs = append(mxStrs, fmt.Sprintf("%s (pri %d)", m.Host, m.Pref))
	}
	nsStrs := make([]string, 0, len(ns))
	for _, n := range ns {
		nsStrs = append(nsStrs, n.Host)
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"host":    req.Host,
		"success": true,
		"a":       addrs,
		"mx":      mxStrs,
		"ns":      nsStrs,
		"txt":     txt,
	})
}

var hostRegex = regexp.MustCompile(`^[a-zA-Z0-9._:-]+$`)

func isValidHost(host string) bool {
	if len(host) > 253 || len(host) == 0 {
		return false
	}
	// Prevent command injection
	if strings.ContainsAny(host, ";|&$`\"'\\(){}[]<>!#%^*~") {
		return false
	}
	return hostRegex.MatchString(host)
}
