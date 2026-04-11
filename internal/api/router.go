package api

import (
	"io/fs"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"gitea.mikgost.local/Nicholas/mikgost-ctl/internal/ipc"
	"gitea.mikgost.local/Nicholas/mikgost-ctl/internal/middleware"
	"gitea.mikgost.local/Nicholas/mikgost-ctl/internal/service"
	"gitea.mikgost.local/Nicholas/mikgost-ctl/internal/store"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
)

type Server struct {
	db      *store.DB
	jwt     *middleware.JWTManager
	hub     *Hub
	ipc     *ipc.Client
	devMode bool
}

func NewRouter(db *store.DB, devMode bool, distFS fs.FS) http.Handler {
	jwtMgr := middleware.NewJWTManager()
	hub := NewHub()

	ipcClient := ipc.NewClient(ipc.DefaultSocketPath, ipc.DefaultTimeout)
	if ipcClient.Connected() {
		slog.Info("IPC connected to mik-gostd daemon")
	} else {
		slog.Warn("IPC not connected (daemon may not be running)")
	}

	s := &Server{
		db:      db,
		jwt:     jwtMgr,
		hub:     hub,
		ipc:     ipcClient,
		devMode: devMode,
	}

	s.seedAdminPassword()

	go s.metricsLoop()

	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Compress(5))

	if devMode {
		r.Use(corsMiddleware)
	}

	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.NewRateLimiter(30, 10*time.Second))
	r.Use(middleware.NewAntiReplay(5 * time.Minute).Middleware)

	// Public routes
	r.Get("/api/v1/health", s.handleHealthCheck)
	r.Post("/api/v1/auth/login", s.handleLogin)
	r.Get("/metrics", s.handlePrometheusMetrics)
	r.Get("/api/v1/openapi.json", s.handleOpenAPISpec)
	r.Get("/api/docs", s.handleSwaggerUI)
	r.Post("/api/v1/enroll", s.handleEnroll) // public: client enrollment via invitation token

	// Authenticated routes
	r.Group(func(r chi.Router) {
		r.Use(jwtMgr.Middleware)

		r.Post("/api/v1/auth/refresh", s.handleRefresh)
		r.Delete("/api/v1/auth/logout", s.handleLogout)
		r.Get("/api/v1/auth/me", s.handleGetMe)
		r.Post("/api/v1/auth/totp/setup", s.handleTOTPSetup)
		r.Post("/api/v1/auth/totp/verify", s.handleTOTPVerify)

		r.Get("/api/v1/crypto/profiles", s.handleGetProfiles)
		r.Get("/api/v1/crypto/profiles/{id}", s.handleGetProfile)
		r.With(middleware.RequireAdmin).Post("/api/v1/crypto/profiles/{id}/activate", s.handleActivateProfile)
		r.With(middleware.RequireAdmin).Post("/api/v1/crypto/benchmark", s.handleRunBenchmark)

		r.Get("/api/v1/system/info", s.handleSystemInfo)
		r.Get("/api/v1/metrics", s.handleMetricsREST)
		r.Get("/api/v1/system/connections", s.handleConnections)

		r.Get("/api/v1/logs/audit", s.handleGetAuditLogs)
		r.Get("/api/v1/logs/audit/verify", s.handleVerifyAuditChain)
		r.Get("/api/v1/logs/system", s.handleGetSystemLogs)
		r.Get("/api/v1/logs/handshake", s.handleGetHandshakeLogs)
		r.Get("/api/v1/logs/anomaly", s.handleGetAnomalyLogs)
		r.With(middleware.RequireRole("auditor")).Get("/api/v1/logs/{category}/export", s.handleExportLogs)

		r.With(middleware.RequireAdmin).Get("/api/v1/users", s.handleListUsers)
		r.With(middleware.RequireAdmin).Post("/api/v1/users", s.handleCreateUser)
		r.With(middleware.RequireAdmin).Put("/api/v1/users/{id}", s.handleUpdateUser)
		r.With(middleware.RequireAdmin).Delete("/api/v1/users/{id}", s.handleDeleteUser)

		r.Get("/ws/metrics", s.handleWebSocket)
		r.Get("/ws/tunnels", s.handleWebSocket)
		r.Get("/ws/anomaly", s.handleWebSocket)
		r.Get("/ws/hwrot", s.handleWebSocket)

		// VPN subsystem
		r.Get("/api/v1/vpn/status", s.handleVPNStatus)
		r.Get("/api/v1/vpn/peers", s.handleVPNPeers)

		// Tunnels
		r.Get("/api/v1/tunnels", s.handleListTunnels)
		r.Get("/api/v1/tunnels/{id}", s.handleGetTunnel)
		r.With(middleware.RequireRole("operator")).Post("/api/v1/tunnels", s.handleCreateTunnel)
		r.With(middleware.RequireRole("operator")).Delete("/api/v1/tunnels/{id}", s.handleDeleteTunnel)
		r.With(middleware.RequireRole("operator")).Post("/api/v1/tunnels/{id}/toggle", s.handleToggleTunnel)

		// Certificates
		r.Get("/api/v1/certs", s.handleListCerts)
		r.Get("/api/v1/certs/{id}", s.handleGetCert)
		r.With(middleware.RequireAdmin).Delete("/api/v1/certs/{id}", s.handleDeleteCert)
		r.With(middleware.RequireAdmin).Post("/api/v1/certs/csr", s.handleGenerateCSR)

		// Network
		r.Get("/api/v1/network/interfaces", s.handleListInterfaces)
		r.Get("/api/v1/network/routes", s.handleListRoutes)
		r.With(middleware.RequireAdmin).Post("/api/v1/network/routes", s.handleAddRoute)
		r.With(middleware.RequireAdmin).Delete("/api/v1/network/routes/{id}", s.handleDeleteRoute)
		r.Get("/api/v1/network/firewall", s.handleListFirewallRules)
		r.With(middleware.RequireAdmin).Post("/api/v1/network/firewall", s.handleAddFirewallRule)
		r.With(middleware.RequireAdmin).Delete("/api/v1/network/firewall/{id}", s.handleDeleteFirewallRule)

		// Security
		r.Get("/api/v1/security/anomaly", s.handleAnomalyDetection)
		r.Get("/api/v1/security/hwrot", s.handleHWRoTStatus)

		// Monitoring export
		r.Get("/api/v1/monitoring/export", s.handleGetExportConfig)
		r.With(middleware.RequireAdmin).Post("/api/v1/monitoring/export", s.handleUpdateExportConfig)

		// System management
		r.Get("/api/v1/system/backups", s.handleListBackups)
		r.With(middleware.RequireAdmin).Post("/api/v1/system/backups", s.handleCreateBackup)
		r.With(middleware.RequireAdmin).Post("/api/v1/system/backups/delete", s.handleDeleteBackup)
		r.Get("/api/v1/system/firmware", s.handleFirmwareInfo)
		r.With(middleware.RequireAdmin).Post("/api/v1/system/firmware/upload", s.handleFirmwareUpload)
		r.Get("/api/v1/system/licenses", s.handleListLicenses)

		// Diagnostics
		r.Post("/api/v1/system/diagnostics/ping", s.handlePing)
		r.Post("/api/v1/system/diagnostics/traceroute", s.handleTraceroute)
		r.Post("/api/v1/system/diagnostics/dns", s.handleDNSLookup)

		// Peers
		r.Get("/api/v1/peers", s.handleListPeers)
		r.Get("/api/v1/peers/{id}", s.handleGetPeer)
		r.With(middleware.RequireRole("operator")).Post("/api/v1/peers", s.handleCreatePeer)
		r.With(middleware.RequireRole("operator")).Put("/api/v1/peers/{id}", s.handleUpdatePeer)
		r.With(middleware.RequireAdmin).Post("/api/v1/peers/{id}/revoke", s.handleRevokePeer)
		r.With(middleware.RequireAdmin).Delete("/api/v1/peers/{id}", s.handleDeletePeer)
		r.Get("/api/v1/peers/{id}/events", s.handleGetPeerEvents)
		r.Get("/api/v1/peers/{id}/health", s.handleGetPeerHealth)

		// Invitations
		r.Get("/api/v1/invitations", s.handleListInvitations)
		r.Get("/api/v1/invitations/{id}", s.handleGetInvitation)
		r.With(middleware.RequireRole("operator")).Post("/api/v1/invitations", s.handleCreateInvitation)
		r.With(middleware.RequireAdmin).Delete("/api/v1/invitations/{id}", s.handleDeleteInvitation)
		r.Get("/api/v1/invitations/{id}/qr", s.handleInvitationQR)

		// Address pool
		r.Get("/api/v1/network/pool", s.handleGetAddressPool)

		// WebSocket for peer events
		r.Get("/ws/peers", s.handleWebSocket)
	})

	// Serve React SPA
	if distFS != nil {
		indexHTML, _ := fs.ReadFile(distFS, "index.html")
		indexHTMLStr := string(indexHTML)
		fileServer := http.FileServer(http.FS(distFS))
		r.Get("/*", func(w http.ResponseWriter, r *http.Request) {
			path := strings.TrimPrefix(r.URL.Path, "/")
			if path != "" {
				if f, err := distFS.Open(path); err == nil {
					f.Close()
					fileServer.ServeHTTP(w, r)
					return
				}
			}
			// SPA fallback: inject CSP nonce into script tags
			nonce := w.Header().Get("X-CSP-Nonce")
			html := indexHTMLStr
			if nonce != "" {
				html = strings.ReplaceAll(html, "<script ", "<script nonce=\""+nonce+"\" ")
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write([]byte(html))
		})
	} else {
		slog.Warn("no embedded frontend, API-only mode")
	}

	return r
}

func (s *Server) seedAdminPassword() {
	user, err := s.db.GetUserByUsername("admin")
	if err != nil {
		return
	}
	if !store.VerifyPassword("admin", user.PasswordHash) {
		if err := s.db.UpdateUserPassword(user.ID, "admin"); err != nil {
			slog.Error("failed to update admin password", "error", err)
		} else {
			slog.Info("admin password initialized")
		}
	}
}

func (s *Server) metricsLoop() {
	ticker := time.NewTicker(1 * time.Second)
	vpnTicker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	defer vpnTicker.Stop()

	for {
		select {
		case <-ticker.C:
			if s.hub.ClientCount() == 0 {
				continue
			}
			kemName := activeProfileID
			if status, err := s.ipc.Status(); err == nil {
				kemName = status.KEM
			}
			sessions := s.db.CountActiveSessions()
			metrics := service.CollectMetrics(kemName, sessions)
			s.hub.Broadcast("metrics", metrics)

		case <-vpnTicker.C:
			if s.hub.ClientCount() == 0 {
				continue
			}
			if peers, err := s.ipc.VPNPeers(); err == nil {
				s.hub.Broadcast("tunnels", map[string]interface{}{
					"event":      "vpn_peers_update",
					"active_vpn": len(peers),
					"peers":      peers,
				})
			}
		}
	}
}

func (s *Server) handleMetricsREST(w http.ResponseWriter, r *http.Request) {
	kemName := activeProfileID
	if status, err := s.ipc.Status(); err == nil {
		kemName = status.KEM
	}
	sessions := s.db.CountActiveSessions()
	metrics := service.CollectMetrics(kemName, sessions)
	writeJSON(w, http.StatusOK, metrics)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Authorization, Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}
