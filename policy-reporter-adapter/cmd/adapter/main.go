package main

import (
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/sherwin-williams-co/policy-reporter-adapter/internal/config"
	"github.com/sherwin-williams-co/policy-reporter-adapter/internal/logger"
	"github.com/sherwin-williams-co/policy-reporter-adapter/internal/proxy"
)

func main() {
	// Load configuration
	cfg := config.Load()

	log := logger.New(cfg.LogLevel)

	log.Info("Starting Policy Reporter Adapter...")

	// Create proxy
	proxyHandler, err := proxy.New(cfg.ReportsServerURL, cfg.KubernetesURL, cfg.ReportsServerSkipTLS, cfg.KubernetesSkipTLS, log)
	if err != nil {
		log.Fatal("Failed to create proxy: " + err.Error())
	}

	// Check for TLS certificates
	certFile := os.Getenv("TLS_CERT_FILE")
	keyFile := os.Getenv("TLS_KEY_FILE")

	if certFile != "" && keyFile != "" {
		// TLS mode: Run HTTP for health checks on port 8080, HTTPS for main API on port 8443
		log.Info("Starting in TLS mode - HTTP health checks on :8080, HTTPS API on :8443")

		// HTTP server for health checks AND proxy (for ingress)
		httpMux := http.NewServeMux()
		httpMux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("OK"))
		})
		httpMux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("Ready"))
		})
		// Add proxy handler for all other requests (for ingress support)
		httpMux.Handle("/", proxyHandler)

		httpServer := &http.Server{
			Addr:    ":8080",
			Handler: httpMux,
		}

		// HTTPS server for main API
		httpsServer := &http.Server{
			Addr:    ":8443",
			Handler: proxyHandler,
		}

		// Start HTTP server for health checks
		go func() {
			log.Info("Health check server starting on port 8080 (HTTP)")
			if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatal(fmt.Sprintf("Health check server failed: %v", err))
			}
		}()

		// Start HTTPS server for main API
		go func() {
			log.Info("API server starting on port 8443 (HTTPS)")
			if err := httpsServer.ListenAndServeTLS(certFile, keyFile); err != nil && err != http.ErrServerClosed {
				log.Fatal(fmt.Sprintf("HTTPS API server failed: %v", err))
			}
		}()
	} else {
		// HTTP-only mode
		server := &http.Server{
			Addr:    fmt.Sprintf(":%d", cfg.Port),
			Handler: proxyHandler,
		}

		go func() {
			log.Info(fmt.Sprintf("Server starting on port %d (HTTP)", cfg.Port))
			if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatal(fmt.Sprintf("Server failed to start: %v", err))
			}
		}()
	}

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Server shutting down...")
}
