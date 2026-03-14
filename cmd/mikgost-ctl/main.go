package main

import (
	"context"
	"crypto/tls"
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"gitea.mikgost.local/Nicholas/mikgost-ctl/internal/api"
	"gitea.mikgost.local/Nicholas/mikgost-ctl/internal/store"
)

//go:embed all:dist
var embeddedDist embed.FS

var version = "dev"

func main() {
	bind := flag.String("bind", "0.0.0.0:8443", "address to listen on")
	dbPath := flag.String("db", "./mikgost.db", "SQLite database path")
	certFile := flag.String("cert", "", "TLS certificate file")
	keyFile := flag.String("key", "", "TLS key file")
	devMode := flag.Bool("dev-mode", false, "development mode (HTTP, CORS)")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	slog.Info("starting mikgost-ctl", "version", version, "bind", *bind, "dev_mode", *devMode)

	db, err := store.New(*dbPath)
	if err != nil {
		slog.Error("failed to open database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Get embedded frontend FS
	var distFS fs.FS
	distFS, err = fs.Sub(embeddedDist, "dist")
	if err != nil {
		slog.Warn("embedded frontend not available", "error", err)
		distFS = nil
	}

	router := api.NewRouter(db, *devMode, distFS)

	srv := &http.Server{
		Addr:         *bind,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	if !*devMode && *certFile != "" && *keyFile != "" {
		srv.TLSConfig = &tls.Config{
			MinVersion: tls.VersionTLS13,
		}
	}

	go func() {
		var err error
		if *devMode || *certFile == "" {
			slog.Info("starting HTTP server (dev mode)", "addr", *bind)
			err = srv.ListenAndServe()
		} else {
			slog.Info("starting HTTPS server", "addr", *bind)
			err = srv.ListenAndServeTLS(*certFile, *keyFile)
		}
		if err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	fmt.Printf("mikgost-ctl %s listening on %s\n", version, *bind)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("shutdown error", "error", err)
	}
	slog.Info("server stopped")
}
