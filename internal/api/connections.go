package api

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
)

type ListeningPort struct {
	Protocol string `json:"protocol"`
	Address  string `json:"address"`
	Port     int    `json:"port"`
	PID      int    `json:"pid,omitempty"`
	Process  string `json:"process,omitempty"`
}

type ActiveConnection struct {
	Protocol   string `json:"protocol"`
	LocalAddr  string `json:"local_addr"`
	LocalPort  int    `json:"local_port"`
	RemoteAddr string `json:"remote_addr"`
	RemotePort int    `json:"remote_port"`
	State      string `json:"state"`
}

var tcpStates = map[string]string{
	"01": "ESTABLISHED",
	"02": "SYN_SENT",
	"03": "SYN_RECV",
	"04": "FIN_WAIT1",
	"05": "FIN_WAIT2",
	"06": "TIME_WAIT",
	"07": "CLOSE",
	"08": "CLOSE_WAIT",
	"09": "LAST_ACK",
	"0A": "LISTEN",
	"0B": "CLOSING",
}

// parseHexAddr converts hex-encoded address:port from /proc/net/tcp.
// Format: hex_ip_le:hex_port (e.g. "0100007F:1F90" = 127.0.0.1:8080)
func parseHexAddr(s string) (string, int) {
	parts := strings.SplitN(s, ":", 2)
	if len(parts) != 2 {
		return "", 0
	}

	ipHex := parts[0]
	portHex := parts[1]

	port, _ := strconv.ParseUint(portHex, 16, 16)

	// IPv4 (8 hex chars) or IPv6 (32 hex chars)
	if len(ipHex) == 8 {
		b, err := hex.DecodeString(ipHex)
		if err != nil || len(b) != 4 {
			return "0.0.0.0", int(port)
		}
		// Little-endian on ARM/x86
		ip := fmt.Sprintf("%d.%d.%d.%d", b[3], b[2], b[1], b[0])
		return ip, int(port)
	}

	if len(ipHex) == 32 {
		b, err := hex.DecodeString(ipHex)
		if err != nil || len(b) != 16 {
			return "::", int(port)
		}
		// /proc/net/tcp6 stores IPv6 as 4 groups of 4 bytes, each group in host (LE) order
		for i := 0; i < 16; i += 4 {
			b[i], b[i+1], b[i+2], b[i+3] = b[i+3], b[i+2], b[i+1], b[i]
		}
		ip := net.IP(b)
		return ip.String(), int(port)
	}

	return "?", int(port)
}

// parseProcNetTCP reads /proc/net/tcp or /proc/net/tcp6.
func parseProcNetTCP(path, protocol string) ([]ListeningPort, []ActiveConnection) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil
	}
	defer f.Close()

	var listening []ListeningPort
	var connections []ActiveConnection

	scanner := bufio.NewScanner(f)
	first := true
	for scanner.Scan() {
		if first {
			first = false
			continue // skip header
		}

		line := strings.TrimSpace(scanner.Text())
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}

		localAddr, localPort := parseHexAddr(fields[1])
		remoteAddr, remotePort := parseHexAddr(fields[2])
		stateHex := strings.ToUpper(fields[3])
		state := tcpStates[stateHex]
		if state == "" {
			state = stateHex
		}

		if state == "LISTEN" {
			listening = append(listening, ListeningPort{
				Protocol: protocol,
				Address:  localAddr,
				Port:     localPort,
			})
		} else if state == "ESTABLISHED" || state == "SYN_SENT" || state == "SYN_RECV" {
			connections = append(connections, ActiveConnection{
				Protocol:   protocol,
				LocalAddr:  localAddr,
				LocalPort:  localPort,
				RemoteAddr: remoteAddr,
				RemotePort: remotePort,
				State:      state,
			})
		}
	}

	return listening, connections
}

// parseProcNetUDP reads /proc/net/udp or /proc/net/udp6.
func parseProcNetUDP(path, protocol string) []ListeningPort {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()

	var listening []ListeningPort
	scanner := bufio.NewScanner(f)
	first := true
	for scanner.Scan() {
		if first {
			first = false
			continue
		}
		line := strings.TrimSpace(scanner.Text())
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		localAddr, localPort := parseHexAddr(fields[1])
		stateHex := strings.ToUpper(fields[3])
		// UDP state 07 = listening
		if stateHex == "07" || stateHex == "01" {
			listening = append(listening, ListeningPort{
				Protocol: protocol,
				Address:  localAddr,
				Port:     localPort,
			})
		}
	}
	return listening
}

func (s *Server) handleConnections(w http.ResponseWriter, r *http.Request) {
	var allListening []ListeningPort
	var allConnections []ActiveConnection

	// TCP IPv4
	l, c := parseProcNetTCP("/proc/net/tcp", "tcp")
	allListening = append(allListening, l...)
	allConnections = append(allConnections, c...)

	// TCP IPv6
	l, c = parseProcNetTCP("/proc/net/tcp6", "tcp6")
	allListening = append(allListening, l...)
	allConnections = append(allConnections, c...)

	// UDP IPv4
	allListening = append(allListening, parseProcNetUDP("/proc/net/udp", "udp")...)

	// UDP IPv6
	allListening = append(allListening, parseProcNetUDP("/proc/net/udp6", "udp6")...)

	if allListening == nil {
		allListening = []ListeningPort{}
	}
	if allConnections == nil {
		allConnections = []ActiveConnection{}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"listening":   allListening,
		"connections": allConnections,
		"total_listening":   len(allListening),
		"total_connections": len(allConnections),
	})
}
