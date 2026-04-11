// Package ipc provides a client for communicating with the mik-gostd daemon
// via Unix domain socket. Protocol: 4-byte BE length prefix + JSON body.
package ipc

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"sync"
	"time"
)

const (
	DefaultSocketPath = "/run/mik-gost/ctl.sock"
	DefaultTimeout    = 5 * time.Second
	maxMessageSize    = 64 * 1024 // 64 KB
)

// Client communicates with mik-gostd via IPC Unix socket.
type Client struct {
	sockPath string
	timeout  time.Duration
	mu       sync.Mutex // serializes IPC calls
}

// NewClient creates a new IPC client.
func NewClient(sockPath string, timeout time.Duration) *Client {
	if sockPath == "" {
		sockPath = DefaultSocketPath
	}
	if timeout == 0 {
		timeout = DefaultTimeout
	}
	return &Client{
		sockPath: sockPath,
		timeout:  timeout,
	}
}

// call sends a JSON command and receives a JSON response.
func (c *Client) call(cmd map[string]interface{}) (map[string]interface{}, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	conn, err := net.DialTimeout("unix", c.sockPath, c.timeout)
	if err != nil {
		return nil, fmt.Errorf("ipc connect: %w", err)
	}
	defer conn.Close()

	conn.SetDeadline(time.Now().Add(c.timeout))

	// Marshal command
	data, err := json.Marshal(cmd)
	if err != nil {
		return nil, fmt.Errorf("ipc marshal: %w", err)
	}

	// Send: 4-byte BE length + JSON body
	header := make([]byte, 4)
	binary.BigEndian.PutUint32(header, uint32(len(data)))
	if _, err := conn.Write(header); err != nil {
		return nil, fmt.Errorf("ipc write header: %w", err)
	}
	if _, err := conn.Write(data); err != nil {
		return nil, fmt.Errorf("ipc write body: %w", err)
	}

	// Read response: 4-byte BE length
	respHeader := make([]byte, 4)
	if _, err := io.ReadFull(conn, respHeader); err != nil {
		return nil, fmt.Errorf("ipc read header: %w", err)
	}
	respLen := binary.BigEndian.Uint32(respHeader)
	if respLen == 0 || respLen > maxMessageSize {
		return nil, fmt.Errorf("ipc invalid response length: %d", respLen)
	}

	// Read response body
	respBody := make([]byte, respLen)
	if _, err := io.ReadFull(conn, respBody); err != nil {
		return nil, fmt.Errorf("ipc read body: %w", err)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(respBody, &result); err != nil {
		return nil, fmt.Errorf("ipc unmarshal: %w", err)
	}

	return result, nil
}

// Ping checks if the daemon is reachable.
func (c *Client) Ping() error {
	resp, err := c.call(map[string]interface{}{"cmd": "ping"})
	if err != nil {
		return err
	}
	if ok, _ := resp["ok"].(bool); !ok {
		return fmt.Errorf("daemon returned error: %v", resp["error"])
	}
	return nil
}

// GatewayStatus holds the daemon's current status.
type GatewayStatus struct {
	ActiveConnections int    `json:"active_connections"`
	TotalConnections  int    `json:"total_connections"`
	KEM               string `json:"kem"`
	Cipher            string `json:"cipher"`
	Hash              string `json:"hash"`
	Profile           string `json:"profile"`
	Uptime            int64  `json:"uptime"`
}

// Status returns the current gateway status.
func (c *Client) Status() (*GatewayStatus, error) {
	resp, err := c.call(map[string]interface{}{"cmd": "status"})
	if err != nil {
		return nil, err
	}
	if ok, _ := resp["ok"].(bool); !ok {
		return nil, fmt.Errorf("daemon error: %v", resp["error"])
	}

	data, _ := json.Marshal(resp)
	var s GatewayStatus
	json.Unmarshal(data, &s)
	return &s, nil
}

// Connection represents an active TLS connection on the daemon.
type Connection struct {
	IP     string `json:"ip"`
	Port   int    `json:"port"`
	Uptime int64  `json:"uptime"`
	KEM    string `json:"kem"`
	Cipher string `json:"cipher"`
	Hash   string `json:"hash"`
	CN     string `json:"cn"`
}

// Connections returns the list of active connections.
func (c *Client) Connections() ([]Connection, error) {
	resp, err := c.call(map[string]interface{}{"cmd": "connections"})
	if err != nil {
		return nil, err
	}
	if ok, _ := resp["ok"].(bool); !ok {
		return nil, fmt.Errorf("daemon error: %v", resp["error"])
	}

	conns, ok := resp["connections"].([]interface{})
	if !ok {
		return nil, nil
	}

	var result []Connection
	for _, item := range conns {
		data, _ := json.Marshal(item)
		var conn Connection
		json.Unmarshal(data, &conn)
		result = append(result, conn)
	}
	return result, nil
}

// Algorithms holds lists of available crypto algorithms.
type Algorithms struct {
	KEMs     []string `json:"kems"`
	Hashes   []string `json:"hashes"`
	Ciphers  []string `json:"ciphers"`
	Profiles []string `json:"profiles"`
}

// ListAlgorithms returns all available algorithms from the daemon.
func (c *Client) ListAlgorithms() (*Algorithms, error) {
	resp, err := c.call(map[string]interface{}{"cmd": "algorithms"})
	if err != nil {
		return nil, err
	}
	if ok, _ := resp["ok"].(bool); !ok {
		return nil, fmt.Errorf("daemon error: %v", resp["error"])
	}

	data, _ := json.Marshal(resp)
	var a Algorithms
	json.Unmarshal(data, &a)
	return &a, nil
}

// SetProfile switches the daemon's active crypto profile.
func (c *Client) SetProfile(name string) error {
	resp, err := c.call(map[string]interface{}{"cmd": "set_profile", "name": name})
	if err != nil {
		return err
	}
	if ok, _ := resp["ok"].(bool); !ok {
		return fmt.Errorf("set_profile failed: %v", resp["error"])
	}
	return nil
}

// SetKEM switches the daemon's active KEM algorithm.
func (c *Client) SetKEM(name string) error {
	resp, err := c.call(map[string]interface{}{"cmd": "set_kem", "name": name})
	if err != nil {
		return err
	}
	if ok, _ := resp["ok"].(bool); !ok {
		return fmt.Errorf("set_kem failed: %v", resp["error"])
	}
	return nil
}

// SetCipher switches the daemon's active cipher algorithm.
func (c *Client) SetCipher(name string) error {
	resp, err := c.call(map[string]interface{}{"cmd": "set_cipher", "name": name})
	if err != nil {
		return err
	}
	if ok, _ := resp["ok"].(bool); !ok {
		return fmt.Errorf("set_cipher failed: %v", resp["error"])
	}
	return nil
}

// SetHash switches the daemon's active hash algorithm.
func (c *Client) SetHash(name string) error {
	resp, err := c.call(map[string]interface{}{"cmd": "set_hash", "name": name})
	if err != nil {
		return err
	}
	if ok, _ := resp["ok"].(bool); !ok {
		return fmt.Errorf("set_hash failed: %v", resp["error"])
	}
	return nil
}

// Connected reports whether the daemon socket exists and is reachable.
func (c *Client) Connected() bool {
	return c.Ping() == nil
}

// VPNStatus holds the VPN subsystem status from the daemon.
type VPNStatus struct {
	VPNEnabled     bool   `json:"vpn_enabled"`
	TunName        string `json:"tun_name"`
	GatewayIP      string `json:"gateway_ip"`
	AddressPool    string `json:"address_pool"`
	ControlPort    int    `json:"control_port"`
	DataPort       int    `json:"data_port"`
	MTU            int    `json:"mtu"`
	ActiveSessions int    `json:"active_sessions"`
}

// VPNPeer represents a connected VPN client session.
type VPNPeer struct {
	SessionID    string `json:"session_id"`
	PeerID       string `json:"peer_id"`
	PeerName     string `json:"peer_name"`
	AssignedIP   string `json:"assigned_ip"`
	PeerAddr     string `json:"peer_addr"`
	BytesRx      uint64 `json:"bytes_rx"`
	BytesTx      uint64 `json:"bytes_tx"`
	PacketsRx    uint64 `json:"packets_rx"`
	PacketsTx    uint64 `json:"packets_tx"`
	ReplayDrops  uint64 `json:"replay_drops"`
	DecryptErrors uint64 `json:"decrypt_errors"`
	ConnectedAt  int64  `json:"connected_at"`
	LastSeen     int64  `json:"last_seen"`
}

// VPNStatus returns the VPN subsystem status from the daemon.
func (c *Client) VPNStatus() (*VPNStatus, error) {
	resp, err := c.call(map[string]interface{}{"cmd": "vpn_status"})
	if err != nil {
		return nil, err
	}
	if ok, _ := resp["ok"].(bool); !ok {
		return nil, fmt.Errorf("daemon error: %v", resp["error"])
	}
	data, _ := json.Marshal(resp)
	var s VPNStatus
	json.Unmarshal(data, &s)
	return &s, nil
}

// VPNPeers returns the list of connected VPN peers.
func (c *Client) VPNPeers() ([]VPNPeer, error) {
	resp, err := c.call(map[string]interface{}{"cmd": "vpn_peers"})
	if err != nil {
		return nil, err
	}
	if ok, _ := resp["ok"].(bool); !ok {
		return nil, fmt.Errorf("daemon error: %v", resp["error"])
	}
	peers, ok := resp["peers"].([]interface{})
	if !ok {
		return []VPNPeer{}, nil
	}
	var result []VPNPeer
	for _, item := range peers {
		data, _ := json.Marshal(item)
		var p VPNPeer
		json.Unmarshal(data, &p)
		result = append(result, p)
	}
	return result, nil
}
