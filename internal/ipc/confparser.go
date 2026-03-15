// Package ipc provides daemon config parsing.
// Parses mik-gostd INI-like config (mik.conf) into listeners/peers.
package ipc

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const DefaultConfigPath = "/etc/mik-gost/mik.conf"

// Listener represents a [listener "name"] section from mik.conf.
type Listener struct {
	Name         string `json:"name"`
	Address      string `json:"address"`
	Port         int    `json:"port"`
	Transport    string `json:"transport"` // "tls" or "plain"
	VerifyClient bool   `json:"verify_client,omitempty"`
}

// Peer represents a [peer "name"] section from mik.conf.
type Peer struct {
	Name        string `json:"name"`
	Address     string `json:"address"`
	Port        int    `json:"port"`
	Transport   string `json:"transport"`
	ConnectFrom string `json:"connect_from"`
	Persistent  bool   `json:"persistent"`
}

// DaemonConfig holds parsed mik.conf data.
type DaemonConfig struct {
	Profile    string     `json:"profile"`
	MaxClients int        `json:"max_clients"`
	Listeners  []Listener `json:"listeners"`
	Peers      []Peer     `json:"peers"`
}

// ParseConfig reads and parses a mik.conf file.
func ParseConfig(path string) (*DaemonConfig, error) {
	if path == "" {
		path = DefaultConfigPath
	}

	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open config: %w", err)
	}
	defer f.Close()

	cfg := &DaemonConfig{MaxClients: 16}

	type section struct {
		kind string // "gateway", "crypto", "listener", "peer", etc.
		name string // name from [listener "name"]
	}

	var cur section
	scanner := bufio.NewScanner(f)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || line[0] == '#' {
			continue
		}

		// Section header
		if line[0] == '[' {
			end := strings.Index(line, "]")
			if end < 0 {
				continue
			}
			header := line[1:end]

			// [listener "tls-gateway"] or [gateway]
			if strings.Contains(header, "\"") {
				parts := strings.SplitN(header, " ", 2)
				kind := strings.TrimSpace(parts[0])
				name := strings.Trim(parts[1], "\"")
				cur = section{kind: kind, name: name}

				switch kind {
				case "listener":
					cfg.Listeners = append(cfg.Listeners, Listener{Name: name})
				case "peer":
					cfg.Peers = append(cfg.Peers, Peer{Name: name})
				}
			} else {
				cur = section{kind: header}
			}
			continue
		}

		// Key = value
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		val := strings.TrimSpace(parts[1])

		switch cur.kind {
		case "gateway":
			if key == "max_clients" {
				cfg.MaxClients, _ = strconv.Atoi(val)
			}
		case "crypto":
			if key == "profile" {
				cfg.Profile = val
			}
		case "listener":
			if len(cfg.Listeners) == 0 {
				continue
			}
			l := &cfg.Listeners[len(cfg.Listeners)-1]
			switch key {
			case "address":
				l.Address = val
			case "port":
				l.Port, _ = strconv.Atoi(val)
			case "transport":
				l.Transport = val
			case "verify_client":
				l.VerifyClient = val == "true" || val == "1"
			}
		case "peer":
			if len(cfg.Peers) == 0 {
				continue
			}
			p := &cfg.Peers[len(cfg.Peers)-1]
			switch key {
			case "address":
				p.Address = val
			case "port":
				p.Port, _ = strconv.Atoi(val)
			case "transport":
				p.Transport = val
			case "connect_from":
				p.ConnectFrom = val
			case "persistent":
				p.Persistent = val == "1" || val == "true"
			}
		}
	}

	return cfg, scanner.Err()
}

// FindPeer returns the peer connected to a given listener, or nil.
func (cfg *DaemonConfig) FindPeer(listenerName string) *Peer {
	for i := range cfg.Peers {
		if cfg.Peers[i].ConnectFrom == listenerName {
			return &cfg.Peers[i]
		}
	}
	return nil
}

// Mode determines the operating mode for a listener+peer combination.
func Mode(listener *Listener, peer *Peer) string {
	if peer == nil {
		return "echo"
	}
	if listener.Transport == "tls" && peer.Transport == "plain" {
		if listener.VerifyClient {
			return "remote-access"
		}
		if isWebPortal(listener.Name, peer.Name) {
			return "web-portal"
		}
		return "tls-reverse-proxy"
	}
	if listener.Transport == "plain" && peer.Transport == "tls" {
		return "site-to-site"
	}
	if listener.Transport == "tls" && peer.Transport == "tls" {
		return "site-to-site"
	}
	return "site-to-site"
}

// isWebPortal detects web-portal mode from naming convention.
func isWebPortal(listenerName, peerName string) bool {
	combined := strings.ToLower(listenerName + " " + peerName)
	return strings.Contains(combined, "portal") || strings.Contains(combined, "webapp")
}
