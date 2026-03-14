package api

import (
	"archive/tar"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gitea.mikgost.local/Nicholas/mikgost-ctl/internal/middleware"
)

type BackupInfo struct {
	ID        string `json:"id"`
	Filename  string `json:"filename"`
	Size      int64  `json:"size_bytes"`
	CreatedAt string `json:"created_at"`
	Type      string `json:"type"`
}

const backupDir = "/var/lib/mikgost/backups"

func (s *Server) handleListBackups(w http.ResponseWriter, r *http.Request) {
	entries, err := os.ReadDir(backupDir)
	if err != nil {
		// Dir may not exist yet
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"backups": []BackupInfo{},
			"total":   0,
			"backup_dir": backupDir,
		})
		return
	}

	var backups []BackupInfo
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".tar.gz") {
			continue
		}
		info, _ := e.Info()
		backups = append(backups, BackupInfo{
			ID:        e.Name(),
			Filename:  e.Name(),
			Size:      info.Size(),
			CreatedAt: info.ModTime().UTC().Format(time.RFC3339),
			Type:      "full",
		})
	}

	if backups == nil {
		backups = []BackupInfo{}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"backups":    backups,
		"total":      len(backups),
		"backup_dir": backupDir,
	})
}

func (s *Server) handleCreateBackup(w http.ResponseWriter, r *http.Request) {
	os.MkdirAll(backupDir, 0750)

	timestamp := time.Now().Format("20060102-150405")
	filename := fmt.Sprintf("mikgost-backup-%s.tar.gz", timestamp)
	backupPath := filepath.Join(backupDir, filename)

	outFile, err := os.Create(backupPath)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": fmt.Sprintf("cannot create backup file: %v", err),
		})
		return
	}
	defer outFile.Close()

	gzWriter := gzip.NewWriter(outFile)
	defer gzWriter.Close()
	tarWriter := tar.NewWriter(gzWriter)
	defer tarWriter.Close()

	// Backup config files
	configPaths := []string{
		"/etc/mikgost/config.yaml",
		"/var/lib/mikgost/mikgost.db",
	}
	for _, p := range configPaths {
		addFileToTar(tarWriter, p)
	}

	info, _ := outFile.Stat()
	size := int64(0)
	if info != nil {
		size = info.Size()
	}

	userID := middleware.GetUserID(r)
	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(userID, username, "backup_create", filename, "", ip)

	writeJSON(w, http.StatusCreated, BackupInfo{
		ID:        filename,
		Filename:  filename,
		Size:      size,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
		Type:      "full",
	})
}

func addFileToTar(tw *tar.Writer, filePath string) {
	f, err := os.Open(filePath)
	if err != nil {
		return
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return
	}

	header, err := tar.FileInfoHeader(info, "")
	if err != nil {
		return
	}
	header.Name = filepath.Base(filePath)

	if err := tw.WriteHeader(header); err != nil {
		return
	}
	io.Copy(tw, f)
}

func (s *Server) handleDeleteBackup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Filename string `json:"filename"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Filename == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "filename required"})
		return
	}

	// Prevent path traversal
	if strings.Contains(req.Filename, "/") || strings.Contains(req.Filename, "..") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid filename"})
		return
	}

	path := filepath.Join(backupDir, req.Filename)
	if err := os.Remove(path); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "backup not found"})
		return
	}

	userID := middleware.GetUserID(r)
	username := middleware.GetUsername(r)
	ip := middleware.GetClientIP(r)
	s.db.WriteAudit(userID, username, "backup_delete", req.Filename, "", ip)

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ── Firmware ──

type FirmwareInfo struct {
	CurrentVersion string `json:"current_version"`
	BuildDate      string `json:"build_date"`
	GoVersion      string `json:"go_version"`
	Arch           string `json:"arch"`
	Uptime         int64  `json:"uptime_sec"`
	BinaryPath     string `json:"binary_path"`
	BinarySize     int64  `json:"binary_size"`
}

func (s *Server) handleFirmwareInfo(w http.ResponseWriter, r *http.Request) {
	info := FirmwareInfo{
		CurrentVersion: "1.0.0-dev",
		BuildDate:      startTime.Format("2006-01-02"),
		GoVersion:      "go1.22",
		Arch:           "arm64",
		Uptime:         int64(time.Since(startTime).Seconds()),
	}

	// Check actual binary
	binPath, _ := os.Executable()
	info.BinaryPath = binPath
	if fi, err := os.Stat(binPath); err == nil {
		info.BinarySize = fi.Size()
	}

	writeJSON(w, http.StatusOK, info)
}

func (s *Server) handleFirmwareUpload(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"status":  "warning",
		"message": "Обновление ПО: требуется подключение IPC к криптоядру для проверки подписи Ed25519",
	})
}

// ── Licenses ──

type LicenseInfo struct {
	Component string `json:"component"`
	License   string `json:"license"`
	Version   string `json:"version"`
	URL       string `json:"url"`
}

func (s *Server) handleListLicenses(w http.ResponseWriter, r *http.Request) {
	licenses := []LicenseInfo{
		{Component: "wolfSSL", License: "GPLv2+", Version: "5.8.4", URL: "https://www.wolfssl.com"},
		{Component: "Saber KEM", License: "MIT/Public Domain", Version: "1.0", URL: "https://www.esat.kuleuven.be/cosic/pqcrypto/saber/"},
		{Component: "HQC KEM", License: "Public Domain", Version: "4.0", URL: "https://pqc-hqc.org"},
		{Component: "Go (runtime)", License: "BSD-3-Clause", Version: "1.22", URL: "https://go.dev"},
		{Component: "chi (router)", License: "MIT", Version: "5.x", URL: "https://go-chi.io"},
		{Component: "React", License: "MIT", Version: "18.x", URL: "https://react.dev"},
		{Component: "Ant Design", License: "MIT", Version: "5.x", URL: "https://ant.design"},
		{Component: "modernc.org/sqlite", License: "BSD-3-Clause", Version: "1.x", URL: "https://modernc.org/sqlite"},
		{Component: "Кузнечик (ГОСТ 34.12)", License: "Public Domain", Version: "ГОСТ Р 34.12-2015", URL: ""},
		{Component: "Стрибог (ГОСТ 34.11)", License: "Public Domain", Version: "ГОСТ Р 34.11-2012", URL: ""},
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"licenses": licenses,
		"total":    len(licenses),
	})
}
