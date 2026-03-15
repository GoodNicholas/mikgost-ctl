package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"math/big"
	"net"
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

	// TLS 1.3 only — shared config for both cert paths
	baseTLSConfig := &tls.Config{
		MinVersion: tls.VersionTLS13,
		CurvePreferences: []tls.CurveID{
			tls.X25519,
			tls.CurveP256,
		},
		CipherSuites: []uint16{
			tls.TLS_AES_256_GCM_SHA384,
			tls.TLS_CHACHA20_POLY1305_SHA256,
			tls.TLS_AES_128_GCM_SHA256,
		},
	}

	if *certFile != "" && *keyFile != "" {
		srv.TLSConfig = baseTLSConfig
	} else {
		tlsCert, err := generateSelfSignedCert()
		if err != nil {
			slog.Error("failed to generate self-signed cert", "error", err)
			os.Exit(1)
		}
		baseTLSConfig.Certificates = []tls.Certificate{tlsCert}
		srv.TLSConfig = baseTLSConfig
		slog.Info("generated self-signed TLS certificate (valid 1 year)")
	}

	go func() {
		var err error
		if *certFile != "" && *keyFile != "" {
			slog.Info("starting HTTPS server (user cert)", "addr", *bind)
			err = srv.ListenAndServeTLS(*certFile, *keyFile)
		} else {
			// TLS config already has the auto-generated cert
			ln, lnErr := tls.Listen("tcp", *bind, srv.TLSConfig)
			if lnErr != nil {
				slog.Error("listen error", "error", lnErr)
				os.Exit(1)
			}
			slog.Info("starting HTTPS server (auto-TLS)", "addr", *bind)
			err = srv.Serve(ln)
		}
		if err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	fmt.Printf("mikgost-ctl %s listening on https://%s\n", version, *bind)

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

func generateSelfSignedCert() (tls.Certificate, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, err
	}

	serial, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))

	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			Organization: []string{"MIK-GOST"},
			CommonName:   "mikgost-ctl",
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IPAddresses:           []net.IP{net.ParseIP("0.0.0.0"), net.ParseIP("127.0.0.1"), net.ParseIP("192.168.1.226")},
		DNSNames:              []string{"localhost", "mikgost.local"},
	}

	certDER, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, err
	}

	return tls.Certificate{
		Certificate: [][]byte{certDER},
		PrivateKey:  key,
	}, nil
}
