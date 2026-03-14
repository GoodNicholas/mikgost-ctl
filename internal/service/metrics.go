package service

import (
	"math"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type SystemMetrics struct {
	CPU            CPUMetrics         `json:"cpu"`
	RAM            RAMMetrics         `json:"ram"`
	Temperature    float64            `json:"temperature"`
	Entropy        int                `json:"entropy"`
	NPUUtil        float64            `json:"npu_utilization"`
	Interfaces     []InterfaceMetrics `json:"interfaces"`
	ActiveSessions int                `json:"active_sessions"`
	ActiveKEM      string             `json:"active_kem"`
	Uptime         int64              `json:"uptime_sec"`
}

type CPUMetrics struct {
	Total float64   `json:"total"`
	Cores []float64 `json:"cores,omitempty"`
}

type RAMMetrics struct {
	UsedMB  int     `json:"used_mb"`
	TotalMB int     `json:"total_mb"`
	Percent float64 `json:"percent"`
}

type InterfaceMetrics struct {
	Name    string `json:"name"`
	LinkUp  bool   `json:"link"`
	TxBPS   int64  `json:"tx_bps"`
	RxBPS   int64  `json:"rx_bps"`
	IP      string `json:"ip_address"`
	SpeedMB int    `json:"speed_mbps"`
}

// ── CPU state for delta calculation ──

type cpuSample struct {
	total uint64
	idle  uint64
}

var (
	prevCPU   cpuSample
	prevCores []cpuSample
	cpuMu     sync.Mutex
)

// ── Network state for delta calculation ──

type ifaceBytes struct {
	tx uint64
	rx uint64
	ts time.Time
}

var (
	prevIface = make(map[string]ifaceBytes)
	ifaceMu   sync.Mutex
)

func CollectMetrics(activeKEM string, activeSessions int) SystemMetrics {
	return SystemMetrics{
		ActiveKEM:      activeKEM,
		Uptime:         getSystemUptime(),
		CPU:            getCPU(),
		RAM:            getRAM(),
		Temperature:    getTemperature(),
		Entropy:        getEntropy(),
		NPUUtil:        0,
		Interfaces:     getInterfaces(),
		ActiveSessions: activeSessions,
	}
}

// ── CPU: delta-based /proc/stat ──

func parseProcStat() (total cpuSample, cores []cpuSample, ok bool) {
	data, err := os.ReadFile("/proc/stat")
	if err != nil {
		return cpuSample{}, nil, false
	}

	for _, line := range strings.Split(string(data), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}

		if fields[0] == "cpu" || strings.HasPrefix(fields[0], "cpu") {
			// fields: cpu user nice system idle iowait irq softirq steal [guest guest_nice]
			var vals [10]uint64
			for i := 1; i < len(fields) && i <= 10; i++ {
				vals[i-1], _ = strconv.ParseUint(fields[i], 10, 64)
			}
			// total = all jiffies (user+nice+system+idle+iowait+irq+softirq+steal)
			var allTime uint64
			for i := 0; i < 8 && i < len(fields)-1; i++ {
				allTime += vals[i]
			}
			// idle = idle + iowait
			idleTime := vals[3] + vals[4]

			s := cpuSample{total: allTime, idle: idleTime}
			if fields[0] == "cpu" {
				total = s
			} else {
				cores = append(cores, s)
			}
		}
	}
	return total, cores, true
}

func getCPU() CPUMetrics {
	cur, curCores, ok := parseProcStat()
	if !ok {
		return CPUMetrics{Total: 0}
	}

	cpuMu.Lock()
	prev := prevCPU
	prevC := prevCores
	prevCPU = cur
	prevCores = curCores
	cpuMu.Unlock()

	// First call — no previous sample yet
	if prev.total == 0 {
		return CPUMetrics{Total: 0}
	}

	result := CPUMetrics{}

	// Overall CPU
	deltaTotal := cur.total - prev.total
	deltaIdle := cur.idle - prev.idle
	if deltaTotal > 0 {
		result.Total = math.Round(float64(deltaTotal-deltaIdle)/float64(deltaTotal)*1000) / 10
	}

	// Per-core
	for i := 0; i < len(curCores) && i < len(prevC); i++ {
		dt := curCores[i].total - prevC[i].total
		di := curCores[i].idle - prevC[i].idle
		pct := 0.0
		if dt > 0 {
			pct = math.Round(float64(dt-di)/float64(dt)*1000) / 10
		}
		result.Cores = append(result.Cores, pct)
	}

	return result
}

// ── RAM: /proc/meminfo ──

func getRAM() RAMMetrics {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return RAMMetrics{}
	}

	info := make(map[string]int)
	for _, line := range strings.Split(string(data), "\n") {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			valStr := strings.TrimSpace(parts[1])
			valStr = strings.TrimSuffix(valStr, " kB")
			val, _ := strconv.Atoi(strings.TrimSpace(valStr))
			info[parts[0]] = val
		}
	}

	totalKB := info["MemTotal"]
	availKB := info["MemAvailable"]
	usedKB := totalKB - availKB
	totalMB := totalKB / 1024
	usedMB := usedKB / 1024
	pct := 0.0
	if totalKB > 0 {
		pct = math.Round(float64(usedKB)/float64(totalKB)*1000) / 10
	}
	return RAMMetrics{UsedMB: usedMB, TotalMB: totalMB, Percent: pct}
}

// ── Temperature: /sys/class/thermal ──

func getTemperature() float64 {
	data, err := os.ReadFile("/sys/class/thermal/thermal_zone0/temp")
	if err != nil {
		return 0
	}
	millideg, _ := strconv.Atoi(strings.TrimSpace(string(data)))
	return math.Round(float64(millideg)/100) / 10
}

// ── Entropy: /proc/sys/kernel/random ──

func getEntropy() int {
	data, err := os.ReadFile("/proc/sys/kernel/random/entropy_avail")
	if err != nil {
		return 0
	}
	val, _ := strconv.Atoi(strings.TrimSpace(string(data)))
	return val
}

// ── Uptime: /proc/uptime (system, not process) ──

func getSystemUptime() int64 {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(data))
	if len(fields) < 1 {
		return 0
	}
	sec, _ := strconv.ParseFloat(fields[0], 64)
	return int64(sec)
}

// ── Network interfaces: real sysfs data ──

func readSysfsString(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func readSysfsUint64(path string) uint64 {
	s := readSysfsString(path)
	if s == "" {
		return 0
	}
	val, _ := strconv.ParseUint(s, 10, 64)
	return val
}

func readSysfsInt(path string) int {
	s := readSysfsString(path)
	if s == "" {
		return 0
	}
	val, _ := strconv.Atoi(s)
	return val
}

func getInterfaceIP(name string) string {
	iface, err := net.InterfaceByName(name)
	if err != nil {
		return ""
	}
	addrs, err := iface.Addrs()
	if err != nil {
		return ""
	}
	for _, addr := range addrs {
		if ipNet, ok := addr.(*net.IPNet); ok && ipNet.IP.To4() != nil {
			return ipNet.IP.String()
		}
	}
	return ""
}

func getInterfaces() []InterfaceMetrics {
	entries, err := os.ReadDir("/sys/class/net")
	if err != nil {
		return nil
	}

	now := time.Now()
	var result []InterfaceMetrics

	ifaceMu.Lock()
	defer ifaceMu.Unlock()

	for _, entry := range entries {
		name := entry.Name()
		if name == "lo" {
			continue
		}

		base := filepath.Join("/sys/class/net", name)

		// Link state from operstate
		operstate := readSysfsString(filepath.Join(base, "operstate"))
		linkUp := operstate == "up"

		// Speed (may be -1 or error if link is down)
		speed := readSysfsInt(filepath.Join(base, "speed"))
		if speed < 0 {
			speed = 0
		}

		// Current byte counters
		txBytes := readSysfsUint64(filepath.Join(base, "statistics", "tx_bytes"))
		rxBytes := readSysfsUint64(filepath.Join(base, "statistics", "rx_bytes"))

		// Compute BPS from delta
		var txBPS, rxBPS int64
		if prev, ok := prevIface[name]; ok {
			elapsed := now.Sub(prev.ts).Seconds()
			if elapsed > 0 {
				txBPS = int64(float64(txBytes-prev.tx) * 8 / elapsed) // bits per second
				rxBPS = int64(float64(rxBytes-prev.rx) * 8 / elapsed)
			}
		}
		prevIface[name] = ifaceBytes{tx: txBytes, rx: rxBytes, ts: now}

		// IP address
		ip := getInterfaceIP(name)

		result = append(result, InterfaceMetrics{
			Name:    name,
			LinkUp:  linkUp,
			TxBPS:   txBPS,
			RxBPS:   rxBPS,
			IP:      ip,
			SpeedMB: speed,
		})
	}

	return result
}
