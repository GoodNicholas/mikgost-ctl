package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"gitea.mikgost.local/Nicholas/mikgost-ctl/internal/service"
)

// ── Export Settings (SNMP/Syslog) ──

type ExportConfig struct {
	SyslogEnabled  bool   `json:"syslog_enabled"`
	SyslogServer   string `json:"syslog_server"`
	SyslogPort     int    `json:"syslog_port"`
	SyslogProtocol string `json:"syslog_protocol"`
	SNMPEnabled    bool   `json:"snmp_enabled"`
	SNMPCommunity  string `json:"snmp_community"`
	SNMPVersion    string `json:"snmp_version"`
	SNMPPort       int    `json:"snmp_port"`
}

var currentExportConfig = ExportConfig{
	SyslogPort:     514,
	SyslogProtocol: "udp",
	SNMPCommunity:  "public",
	SNMPVersion:    "v2c",
	SNMPPort:       161,
}

func (s *Server) handleGetExportConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, currentExportConfig)
}

func (s *Server) handleUpdateExportConfig(w http.ResponseWriter, r *http.Request) {
	var req ExportConfig
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	currentExportConfig = req
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":  "ok",
		"config":  currentExportConfig,
		"warning": "IPC not connected: настройки сохранены локально",
	})
}

// ── Prometheus /metrics endpoint ──

func (s *Server) handlePrometheusMetrics(w http.ResponseWriter, r *http.Request) {
	sessions := s.db.CountActiveSessions()
	m := service.CollectMetrics(activeProfileID, sessions)

	var b strings.Builder
	b.WriteString("# HELP mikgost_cpu_usage_percent Current CPU usage\n")
	b.WriteString("# TYPE mikgost_cpu_usage_percent gauge\n")
	b.WriteString(fmt.Sprintf("mikgost_cpu_usage_percent %.2f\n", m.CPU.Total))

	b.WriteString("# HELP mikgost_ram_used_mb RAM used in MB\n")
	b.WriteString("# TYPE mikgost_ram_used_mb gauge\n")
	b.WriteString(fmt.Sprintf("mikgost_ram_used_mb %d\n", m.RAM.UsedMB))

	b.WriteString("# HELP mikgost_ram_total_mb Total RAM in MB\n")
	b.WriteString("# TYPE mikgost_ram_total_mb gauge\n")
	b.WriteString(fmt.Sprintf("mikgost_ram_total_mb %d\n", m.RAM.TotalMB))

	b.WriteString("# HELP mikgost_ram_usage_percent RAM usage percentage\n")
	b.WriteString("# TYPE mikgost_ram_usage_percent gauge\n")
	b.WriteString(fmt.Sprintf("mikgost_ram_usage_percent %.2f\n", m.RAM.Percent))

	b.WriteString("# HELP mikgost_temperature_celsius CPU temperature\n")
	b.WriteString("# TYPE mikgost_temperature_celsius gauge\n")
	b.WriteString(fmt.Sprintf("mikgost_temperature_celsius %.1f\n", m.Temperature))

	b.WriteString("# HELP mikgost_entropy_avail Available entropy bits\n")
	b.WriteString("# TYPE mikgost_entropy_avail gauge\n")
	b.WriteString(fmt.Sprintf("mikgost_entropy_avail %d\n", m.Entropy))

	b.WriteString("# HELP mikgost_active_sessions Active user sessions\n")
	b.WriteString("# TYPE mikgost_active_sessions gauge\n")
	b.WriteString(fmt.Sprintf("mikgost_active_sessions %d\n", m.ActiveSessions))

	b.WriteString("# HELP mikgost_uptime_seconds System uptime\n")
	b.WriteString("# TYPE mikgost_uptime_seconds gauge\n")
	b.WriteString(fmt.Sprintf("mikgost_uptime_seconds %d\n", m.Uptime))

	for _, iface := range m.Interfaces {
		b.WriteString(fmt.Sprintf("mikgost_interface_tx_bps{name=%q} %d\n", iface.Name, iface.TxBPS))
		b.WriteString(fmt.Sprintf("mikgost_interface_rx_bps{name=%q} %d\n", iface.Name, iface.RxBPS))
	}

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	w.Write([]byte(b.String()))
}
