package api

import (
	"encoding/csv"
	"fmt"
	"net/http"
	"os/exec"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
)

type LogEntry struct {
	ID        string `json:"id"`
	Timestamp string `json:"timestamp"`
	Level     string `json:"level"`
	Category  string `json:"category"`
	Source    string `json:"source"`
	Message   string `json:"message"`
}

// handleGetSystemLogs returns systemd journal entries for mik-gost service.
func (s *Server) handleGetSystemLogs(w http.ResponseWriter, r *http.Request) {
	entries := readJournalLogs("mik-gost", 200)
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"entries": entries,
		"total":   len(entries),
	})
}

// handleGetHandshakeLogs returns TLS handshake log entries filtered from journal,
// falling back to IPC connection data if journalctl is unavailable.
func (s *Server) handleGetHandshakeLogs(w http.ResponseWriter, r *http.Request) {
	entries := readJournalFiltered("mik-gost", []string{"TLS", "handshake", "KEM", "peer", "connect", "cipher"}, 100)

	if len(entries) == 0 {
		if conns, err := s.ipc.Connections(); err == nil {
			now := time.Now()
			for i, c := range conns {
				t := now.Add(-time.Duration(c.Uptime) * time.Second)
				entries = append(entries, LogEntry{
					ID:        fmt.Sprintf("hs-%d-%d", now.Unix(), i),
					Timestamp: t.UTC().Format(time.RFC3339),
					Level:     "info",
					Category:  "handshake",
					Source:    c.IP,
					Message:   fmt.Sprintf("TLS 1.3 handshake completed — peer %s, uptime %ds", c.IP, c.Uptime),
				})
			}
		}
		if status, err := s.ipc.Status(); err == nil {
			entries = append(entries, LogEntry{
				ID:        fmt.Sprintf("hs-daemon-%d", time.Now().Unix()),
				Timestamp: time.Now().UTC().Format(time.RFC3339),
				Level:     "info",
				Category:  "handshake",
				Source:    "mik-gostd",
				Message:   fmt.Sprintf("Daemon active: KEM=%s cipher=%s connections=%d", status.KEM, status.Cipher, status.ActiveConnections),
			})
		}
	}

	if entries == nil {
		entries = []LogEntry{}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"entries": entries,
		"total":   len(entries),
	})
}

// handleGetAnomalyLogs returns anomaly events formatted as log entries.
func (s *Server) handleGetAnomalyLogs(w http.ResponseWriter, r *http.Request) {
	events, _ := detectAnomalies()
	entries := make([]LogEntry, 0, len(events))
	for _, e := range events {
		entries = append(entries, LogEntry{
			ID:        e.ID,
			Timestamp: e.Timestamp,
			Level:     e.Severity,
			Category:  e.Category,
			Source:    e.Source,
			Message:   fmt.Sprintf("[score=%.0f%%] %s — action: %s", e.Score*100, e.Message, e.Action),
		})
	}
	if entries == nil {
		entries = []LogEntry{}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"entries": entries,
		"total":   len(entries),
	})
}

// handleExportLogs exports a log category as CSV.
func (s *Server) handleExportLogs(w http.ResponseWriter, r *http.Request) {
	category := chi.URLParam(r, "category")

	var entries []LogEntry
	switch category {
	case "system":
		entries = readJournalLogs("mik-gost", 1000)
	case "handshake":
		entries = readJournalFiltered("mik-gost", []string{"TLS", "handshake", "KEM", "peer"}, 500)
	case "anomaly":
		events, _ := detectAnomalies()
		for _, e := range events {
			entries = append(entries, LogEntry{
				ID: e.ID, Timestamp: e.Timestamp, Level: e.Severity,
				Category: e.Category, Source: e.Source,
				Message: fmt.Sprintf("[score=%.0f%%] %s", e.Score*100, e.Message),
			})
		}
	case "audit":
		auditEntries, _, _ := s.db.ListAuditLogs(1000, 0)
		for _, a := range auditEntries {
			entries = append(entries, LogEntry{
				ID:        fmt.Sprintf("%d", a.ID),
				Timestamp: a.Timestamp.Format(time.RFC3339),
				Level:     "info",
				Category:  "audit",
				Source:    a.Username,
				Message:   fmt.Sprintf("%s → %s: %s", a.Action, a.Target, a.Details),
			})
		}
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown category"})
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="mikgost_%s_%s.csv"`, category, time.Now().Format("20060102_150405")))

	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"id", "timestamp", "level", "category", "source", "message"})
	for _, e := range entries {
		_ = cw.Write([]string{e.ID, e.Timestamp, e.Level, e.Category, e.Source, e.Message})
	}
	cw.Flush()
}

// readJournalLogs reads up to n lines from journalctl for the given systemd unit.
func readJournalLogs(unit string, n int) []LogEntry {
	cmd := exec.Command("journalctl", "-u", unit, fmt.Sprintf("-n%d", n), "--no-pager", "--output=short-iso")
	out, err := cmd.Output()
	if err != nil || len(out) == 0 {
		return []LogEntry{{
			ID:        "sys-unavail",
			Timestamp: time.Now().UTC().Format(time.RFC3339),
			Level:     "info",
			Category:  "system",
			Source:    "system",
			Message:   "journalctl недоступен — запустите на целевом устройстве",
		}}
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	entries := make([]LogEntry, 0, len(lines))
	now := time.Now()
	total := len(lines)

	for i, line := range lines {
		if line == "" || strings.HasPrefix(line, "--") {
			continue
		}
		level := "info"
		upper := strings.ToUpper(line)
		if strings.Contains(upper, "ERROR") || strings.Contains(upper, "FAILED") || strings.Contains(upper, "CRIT") {
			level = "error"
		} else if strings.Contains(upper, "WARN") {
			level = "warning"
		}
		// Use offset from now as approximate timestamp
		ts := now.Add(-time.Duration(total-i) * time.Second).UTC().Format(time.RFC3339)
		entries = append(entries, LogEntry{
			ID:        fmt.Sprintf("sys-%d-%d", now.Unix(), i),
			Timestamp: ts,
			Level:     level,
			Category:  "system",
			Source:    unit,
			Message:   line,
		})
	}
	return entries
}

// readJournalFiltered returns only lines from the journal that contain any of the keywords.
func readJournalFiltered(unit string, keywords []string, n int) []LogEntry {
	all := readJournalLogs(unit, n*5)
	var filtered []LogEntry
	for _, e := range all {
		upper := strings.ToUpper(e.Message)
		for _, kw := range keywords {
			if strings.Contains(upper, strings.ToUpper(kw)) {
				e.Category = "handshake"
				filtered = append(filtered, e)
				break
			}
		}
		if len(filtered) >= n {
			break
		}
	}
	return filtered
}
