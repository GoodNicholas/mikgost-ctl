package api

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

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

// readSysfsFile reads a sysfs file and returns its trimmed content.
func readSysfsFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

// interfaceType determines the type of a network interface by its name.
func interfaceType(name string) string {
	if name == "lo" {
		return "loopback"
	}
	if strings.HasPrefix(name, "wl") {
		return "wireless"
	}
	if strings.HasPrefix(name, "tun") || strings.HasPrefix(name, "tap") {
		return "tunnel"
	}
	return "ethernet"
}

// decodeSysfsFlags converts a hex flags string (e.g. "0x1003") to human-readable flag names.
func decodeSysfsFlags(flagsHex string) []string {
	flagsHex = strings.TrimPrefix(flagsHex, "0x")
	val, err := strconv.ParseUint(flagsHex, 16, 32)
	if err != nil {
		return []string{}
	}

	type flagDef struct {
		bit  uint64
		name string
	}
	defs := []flagDef{
		{0x1, "UP"},
		{0x2, "BROADCAST"},
		{0x8, "LOOPBACK"},
		{0x10, "POINTOPOINT"},
		{0x40, "RUNNING"},
		{0x80, "NOARP"},
		{0x1000, "MULTICAST"},
	}

	var flags []string
	for _, d := range defs {
		if val&d.bit != 0 {
			flags = append(flags, d.name)
		}
	}
	if flags == nil {
		flags = []string{}
	}
	return flags
}

// readRealInterfaces reads network interface data from /sys/class/net and the net package.
func readRealInterfaces() []NetworkInterface {
	sysNetDir := "/sys/class/net"
	entries, err := os.ReadDir(sysNetDir)
	if err != nil {
		return []NetworkInterface{}
	}

	var interfaces []NetworkInterface

	for _, entry := range entries {
		name := entry.Name()
		ifDir := filepath.Join(sysNetDir, name)

		iface := NetworkInterface{
			Name:  name,
			Type:  interfaceType(name),
			Flags: []string{},
		}

		// MAC address
		if mac, err := readSysfsFile(filepath.Join(ifDir, "address")); err == nil {
			iface.MAC = mac
		}

		// MTU
		if mtuStr, err := readSysfsFile(filepath.Join(ifDir, "mtu")); err == nil {
			if mtu, err := strconv.Atoi(mtuStr); err == nil {
				iface.MTU = mtu
			}
		}

		// Speed (may be -1 or fail for virtual/down interfaces)
		if speedStr, err := readSysfsFile(filepath.Join(ifDir, "speed")); err == nil {
			speedVal, parseErr := strconv.Atoi(speedStr)
			if parseErr == nil && speedVal > 0 {
				iface.Speed = fmt.Sprintf("%dMbps", speedVal)
			}
		}

		// Operational state
		if state, err := readSysfsFile(filepath.Join(ifDir, "operstate")); err == nil {
			iface.Status = state
		}

		// RX bytes
		if rxStr, err := readSysfsFile(filepath.Join(ifDir, "statistics", "rx_bytes")); err == nil {
			if rx, err := strconv.ParseInt(rxStr, 10, 64); err == nil {
				iface.RxBytes = rx
			}
		}

		// TX bytes
		if txStr, err := readSysfsFile(filepath.Join(ifDir, "statistics", "tx_bytes")); err == nil {
			if tx, err := strconv.ParseInt(txStr, 10, 64); err == nil {
				iface.TxBytes = tx
			}
		}

		// Flags
		if flagsHex, err := readSysfsFile(filepath.Join(ifDir, "flags")); err == nil {
			iface.Flags = decodeSysfsFlags(flagsHex)
		}

		// IPv4 and IPv6 addresses via net package
		if netIf, err := net.InterfaceByName(name); err == nil {
			if addrs, err := netIf.Addrs(); err == nil {
				for _, addr := range addrs {
					addrStr := addr.String()
					if ip, _, err := net.ParseCIDR(addrStr); err == nil {
						if ip.To4() != nil && iface.IPv4 == "" {
							iface.IPv4 = addrStr
						} else if ip.To4() == nil && iface.IPv6 == "" {
							iface.IPv6 = addrStr
						}
					}
				}
			}
		}

		interfaces = append(interfaces, iface)
	}

	if interfaces == nil {
		interfaces = []NetworkInterface{}
	}
	return interfaces
}

// hexToIPv4 converts a hex-encoded little-endian 32-bit value to a dotted IPv4 string.
func hexToIPv4(h string) string {
	h = strings.TrimSpace(h)
	if len(h) != 8 {
		return "0.0.0.0"
	}
	b, err := hex.DecodeString(h)
	if err != nil || len(b) != 4 {
		return "0.0.0.0"
	}
	// /proc/net/route stores IPs as host-order uint32 printed in hex.
	// On little-endian (ARM/x86), bytes are reversed vs network order.
	return fmt.Sprintf("%d.%d.%d.%d", b[3], b[2], b[1], b[0])
}

// maskToCIDR converts a hex mask from /proc/net/route to CIDR prefix length.
func maskToCIDR(h string) int {
	h = strings.TrimSpace(h)
	if len(h) != 8 {
		return 0
	}
	b, err := hex.DecodeString(h)
	if err != nil || len(b) != 4 {
		return 0
	}
	mask := binary.LittleEndian.Uint32(b)
	bits := 0
	for mask != 0 {
		bits += int(mask & 1)
		mask >>= 1
	}
	return bits
}

// readRealRoutes reads the routing table from /proc/net/route.
func readRealRoutes() []Route {
	f, err := os.Open("/proc/net/route")
	if err != nil {
		return []Route{}
	}
	defer f.Close()

	var routes []Route
	scanner := bufio.NewScanner(f)
	index := 0

	for scanner.Scan() {
		line := scanner.Text()
		// Skip the header line
		if index == 0 {
			index++
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 11 {
			index++
			continue
		}

		iface := fields[0]
		destHex := fields[1]
		gwHex := fields[2]
		// fields[3] = Flags
		// fields[6] = Metric
		maskHex := fields[7]

		dest := hexToIPv4(destHex)
		gw := hexToIPv4(gwHex)
		cidr := maskToCIDR(maskHex)

		metric := 0
		if m, err := strconv.Atoi(fields[6]); err == nil {
			metric = m
		}

		var destination string
		if dest == "0.0.0.0" && cidr == 0 {
			destination = "default"
		} else {
			destination = fmt.Sprintf("%s/%d", dest, cidr)
		}

		routeType := "static"
		if gw == "0.0.0.0" {
			routeType = "connected"
			gw = ""
		}

		routes = append(routes, Route{
			ID:          fmt.Sprintf("rt-%d", index),
			Destination: destination,
			Gateway:     gw,
			Interface:   iface,
			Metric:      metric,
			Type:        routeType,
		})
		index++
	}

	if routes == nil {
		routes = []Route{}
	}
	return routes
}

// readNftFirewallRules attempts to parse nftables JSON output into FirewallRule entries.
func readNftFirewallRules() []FirewallRule {
	out, err := exec.Command("nft", "-j", "list", "ruleset").Output()
	if err != nil {
		return nil
	}

	var top struct {
		Nftables []json.RawMessage `json:"nftables"`
	}
	if err := json.Unmarshal(out, &top); err != nil {
		return nil
	}

	var rules []FirewallRule
	ruleIndex := 1

	for _, raw := range top.Nftables {
		var wrapper map[string]json.RawMessage
		if err := json.Unmarshal(raw, &wrapper); err != nil {
			continue
		}

		ruleJSON, ok := wrapper["rule"]
		if !ok {
			continue
		}

		var ruleObj struct {
			Family string `json:"family"`
			Table  string `json:"table"`
			Chain  string `json:"chain"`
			Handle int    `json:"handle"`
			Expr   []json.RawMessage `json:"expr"`
			Comment string `json:"comment"`
		}
		if err := json.Unmarshal(ruleJSON, &ruleObj); err != nil {
			continue
		}

		rule := FirewallRule{
			ID:       fmt.Sprintf("fw-%d", ruleIndex),
			Chain:    ruleObj.Chain,
			Priority: ruleIndex,
			Protocol: "any",
			SrcAddr:  "any",
			DstAddr:  "any",
			Comment:  ruleObj.Comment,
		}

		// Parse expressions to extract protocol, addresses, ports, action, counters
		for _, exprRaw := range ruleObj.Expr {
			var exprMap map[string]json.RawMessage
			if err := json.Unmarshal(exprRaw, &exprMap); err != nil {
				continue
			}

			// Action: accept, drop, reject
			if _, ok := exprMap["accept"]; ok {
				rule.Action = "accept"
			}
			if _, ok := exprMap["drop"]; ok {
				rule.Action = "drop"
			}
			if _, ok := exprMap["reject"]; ok {
				rule.Action = "reject"
			}

			// Counter
			if counterRaw, ok := exprMap["counter"]; ok {
				var counter struct {
					Packets int64 `json:"packets"`
					Bytes   int64 `json:"bytes"`
				}
				if err := json.Unmarshal(counterRaw, &counter); err == nil {
					rule.Packets = counter.Packets
					rule.Bytes = counter.Bytes
				}
			}

			// Match expressions for protocol, addresses, ports
			if matchRaw, ok := exprMap["match"]; ok {
				var match struct {
					Op    string          `json:"op"`
					Left  json.RawMessage `json:"left"`
					Right json.RawMessage `json:"right"`
				}
				if err := json.Unmarshal(matchRaw, &match); err == nil {
					// Try to parse the left side as a payload
					var left struct {
						Payload struct {
							Protocol string `json:"protocol"`
							Field    string `json:"field"`
						} `json:"payload"`
					}
					if err := json.Unmarshal(match.Left, &left); err == nil {
						rightStr := strings.Trim(string(match.Right), "\"")

						switch {
						case left.Payload.Field == "protocol":
							rule.Protocol = rightStr
						case left.Payload.Field == "saddr":
							rule.SrcAddr = rightStr
						case left.Payload.Field == "daddr":
							rule.DstAddr = rightStr
						case left.Payload.Field == "dport":
							rule.DstPort = rightStr
						}
					}

					// Try to parse left side as meta (for protocol matching via meta)
					var leftMeta struct {
						Meta struct {
							Key string `json:"key"`
						} `json:"meta"`
					}
					if err := json.Unmarshal(match.Left, &leftMeta); err == nil {
						if leftMeta.Meta.Key == "l4proto" {
							rightStr := strings.Trim(string(match.Right), "\"")
							rule.Protocol = rightStr
						}
					}
				}
			}
		}

		if rule.Action == "" {
			rule.Action = "accept"
		}

		rules = append(rules, rule)
		ruleIndex++
	}

	return rules
}

// readRealFirewallRules attempts nft first, returns empty list on failure.
func readRealFirewallRules() []FirewallRule {
	rules := readNftFirewallRules()
	if rules != nil {
		return rules
	}
	return []FirewallRule{}
}

func (s *Server) handleListInterfaces(w http.ResponseWriter, r *http.Request) {
	interfaces := readRealInterfaces()
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"interfaces": interfaces,
	})
}

func (s *Server) handleListRoutes(w http.ResponseWriter, r *http.Request) {
	routes := readRealRoutes()
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"routes": routes,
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

	userID := middleware.GetUserID(r)
	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(userID, username, "route_add", req.Destination, req.Gateway, ip)

	// Mock response: IPC to daemon is not connected, route not actually added.
	rt := Route{
		ID:          "rt-new-" + req.Destination,
		Destination: req.Destination,
		Gateway:     req.Gateway,
		Interface:   req.Interface,
		Metric:      req.Metric,
		Type:        "static",
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"route":   rt,
		"warning": "IPC not connected: route was not actually applied to the system",
	})
}

func (s *Server) handleDeleteRoute(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	// Look up the route in current real routes to log what was requested.
	routes := readRealRoutes()
	var found *Route
	for _, rt := range routes {
		if rt.ID == id {
			found = &rt
			break
		}
	}

	userID := middleware.GetUserID(r)
	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)

	if found == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "route not found"})
		return
	}

	s.db.WriteAudit(userID, username, "route_delete", id, found.Destination, ip)

	// Mock response: IPC to daemon is not connected, route not actually deleted.
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":  "ok",
		"warning": "IPC not connected: route was not actually removed from the system",
	})
}

func (s *Server) handleListFirewallRules(w http.ResponseWriter, r *http.Request) {
	rules := readRealFirewallRules()
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"rules": rules,
	})
}

func (s *Server) handleAddFirewallRule(w http.ResponseWriter, r *http.Request) {
	var req FirewallRule
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}
	req.ID = "fw-new-" + req.DstPort

	userID := middleware.GetUserID(r)
	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(userID, username, "firewall_add", req.Comment, req.Action+" "+req.Protocol+" "+req.DstPort, ip)

	// Mock response: IPC to daemon is not connected, rule not actually added.
	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"rule":    req,
		"warning": "IPC not connected: firewall rule was not actually applied to the system",
	})
}

func (s *Server) handleDeleteFirewallRule(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	// Look up the rule in current real rules.
	rules := readRealFirewallRules()
	var found *FirewallRule
	for _, rule := range rules {
		if rule.ID == id {
			found = &rule
			break
		}
	}

	userID := middleware.GetUserID(r)
	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)

	if found == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "rule not found"})
		return
	}

	s.db.WriteAudit(userID, username, "firewall_delete", id, found.Comment, ip)

	// Mock response: IPC to daemon is not connected, rule not actually deleted.
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":  "ok",
		"warning": "IPC not connected: firewall rule was not actually removed from the system",
	})
}
