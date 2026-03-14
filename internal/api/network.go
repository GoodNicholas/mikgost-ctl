package api

import (
	"encoding/json"
	"net/http"

	"gitea.mikgost.local/Nicholas/mikgost-ctl/internal/middleware"
	"github.com/go-chi/chi/v5"
)

type NetworkInterface struct {
	Name    string   `json:"name"`
	Type    string   `json:"type"`
	MAC     string   `json:"mac"`
	IPv4    string   `json:"ipv4"`
	IPv6    string   `json:"ipv6"`
	MTU     int      `json:"mtu"`
	Speed   string   `json:"speed"`
	Status  string   `json:"status"`
	RxBytes int64    `json:"rx_bytes"`
	TxBytes int64    `json:"tx_bytes"`
	Flags   []string `json:"flags"`
}

type Route struct {
	ID          string `json:"id"`
	Destination string `json:"destination"`
	Gateway     string `json:"gateway"`
	Interface   string `json:"interface"`
	Metric      int    `json:"metric"`
	Type        string `json:"type"`
}

type FirewallRule struct {
	ID       string `json:"id"`
	Chain    string `json:"chain"`
	Priority int    `json:"priority"`
	Action   string `json:"action"`
	Protocol string `json:"protocol"`
	SrcAddr  string `json:"src_addr"`
	DstAddr  string `json:"dst_addr"`
	DstPort  string `json:"dst_port"`
	Comment  string `json:"comment"`
	Packets  int64  `json:"packets"`
	Bytes    int64  `json:"bytes"`
}

var mockInterfaces = []NetworkInterface{
	{Name: "eth0", Type: "ethernet", MAC: "d8:3a:dd:11:22:33", IPv4: "192.168.1.226/24", IPv6: "fe80::da3a:ddff:fe11:2233/64", MTU: 1500, Speed: "1000Mbps", Status: "up", RxBytes: 1073741824, TxBytes: 536870912, Flags: []string{"UP", "BROADCAST", "RUNNING", "MULTICAST"}},
	{Name: "wlan0", Type: "wireless", MAC: "d8:3a:dd:44:55:66", IPv4: "", IPv6: "", MTU: 1500, Speed: "", Status: "down", RxBytes: 0, TxBytes: 0, Flags: []string{"BROADCAST", "MULTICAST"}},
	{Name: "lo", Type: "loopback", MAC: "00:00:00:00:00:00", IPv4: "127.0.0.1/8", IPv6: "::1/128", MTU: 65536, Speed: "", Status: "up", RxBytes: 4096, TxBytes: 4096, Flags: []string{"UP", "LOOPBACK", "RUNNING"}},
	{Name: "tun0", Type: "tunnel", MAC: "", IPv4: "10.0.1.2/30", IPv6: "", MTU: 1400, Speed: "", Status: "up", RxBytes: 268435456, TxBytes: 134217728, Flags: []string{"UP", "POINTOPOINT", "RUNNING", "NOARP"}},
}

var mockRoutes = []Route{
	{ID: "rt-1", Destination: "default", Gateway: "192.168.1.1", Interface: "eth0", Metric: 100, Type: "static"},
	{ID: "rt-2", Destination: "192.168.1.0/24", Gateway: "", Interface: "eth0", Metric: 100, Type: "connected"},
	{ID: "rt-3", Destination: "10.0.1.0/30", Gateway: "", Interface: "tun0", Metric: 50, Type: "connected"},
	{ID: "rt-4", Destination: "10.0.0.0/8", Gateway: "10.0.1.1", Interface: "tun0", Metric: 50, Type: "static"},
}

var mockFirewallRules = []FirewallRule{
	{ID: "fw-1", Chain: "input", Priority: 10, Action: "accept", Protocol: "tcp", SrcAddr: "any", DstAddr: "any", DstPort: "22", Comment: "SSH access", Packets: 15234, Bytes: 1048576},
	{ID: "fw-2", Chain: "input", Priority: 20, Action: "accept", Protocol: "tcp", SrcAddr: "any", DstAddr: "any", DstPort: "8443", Comment: "MIK-GOST panel", Packets: 89012, Bytes: 52428800},
	{ID: "fw-3", Chain: "input", Priority: 30, Action: "accept", Protocol: "tcp", SrcAddr: "any", DstAddr: "any", DstPort: "4433-4440", Comment: "VPN tunnels", Packets: 256789, Bytes: 1073741824},
	{ID: "fw-4", Chain: "input", Priority: 40, Action: "accept", Protocol: "icmp", SrcAddr: "any", DstAddr: "any", DstPort: "", Comment: "ICMP ping", Packets: 5678, Bytes: 454240},
	{ID: "fw-5", Chain: "input", Priority: 100, Action: "drop", Protocol: "any", SrcAddr: "any", DstAddr: "any", DstPort: "", Comment: "Default drop", Packets: 34567, Bytes: 2764536},
	{ID: "fw-6", Chain: "forward", Priority: 10, Action: "accept", Protocol: "any", SrcAddr: "10.0.0.0/8", DstAddr: "10.0.0.0/8", DstPort: "", Comment: "VPN inter-tunnel", Packets: 12345, Bytes: 987654},
}

func (s *Server) handleListInterfaces(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"interfaces": mockInterfaces,
	})
}

func (s *Server) handleListRoutes(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"routes": mockRoutes,
	})
}

func (s *Server) handleAddRoute(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Destination string `json:"destination"`
		Gateway     string `json:"gateway"`
		Interface   string `json:"interface"`
		Metric      int    `json:"metric"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	rt := Route{
		ID:          "rt-new-" + req.Destination,
		Destination: req.Destination,
		Gateway:     req.Gateway,
		Interface:   req.Interface,
		Metric:      req.Metric,
		Type:        "static",
	}
	mockRoutes = append(mockRoutes, rt)

	userID := middleware.GetUserID(r)
	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(userID, username, "route_add", req.Destination, req.Gateway, ip)

	writeJSON(w, http.StatusCreated, rt)
}

func (s *Server) handleDeleteRoute(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	for i, rt := range mockRoutes {
		if rt.ID == id {
			mockRoutes = append(mockRoutes[:i], mockRoutes[i+1:]...)

			userID := middleware.GetUserID(r)
			username := middleware.GetUsername(r)
			ip := middleware.GetClientIP(r)
			s.db.WriteAudit(userID, username, "route_delete", id, rt.Destination, ip)

			writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "route not found"})
}

func (s *Server) handleListFirewallRules(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"rules": mockFirewallRules,
	})
}

func (s *Server) handleAddFirewallRule(w http.ResponseWriter, r *http.Request) {
	var req FirewallRule
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	req.ID = "fw-new-" + req.DstPort
	mockFirewallRules = append(mockFirewallRules, req)

	userID := middleware.GetUserID(r)
	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(userID, username, "firewall_add", req.Comment, req.Action+" "+req.Protocol+" "+req.DstPort, ip)

	writeJSON(w, http.StatusCreated, req)
}

func (s *Server) handleDeleteFirewallRule(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	for i, rule := range mockFirewallRules {
		if rule.ID == id {
			mockFirewallRules = append(mockFirewallRules[:i], mockFirewallRules[i+1:]...)

			userID := middleware.GetUserID(r)
			username := middleware.GetUsername(r)
			ip := middleware.GetClientIP(r)
			s.db.WriteAudit(userID, username, "firewall_delete", id, rule.Comment, ip)

			writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "rule not found"})
}
