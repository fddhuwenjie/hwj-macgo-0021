package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

//go:embed static/*
var staticFiles embed.FS

const (
	defaultAddr    = `:8080`
	defaultDataDir = `./hwj-data`
)

func main() {
	selfCheck := flag.Bool(`self-check`, false, `run offline self-check and exit`)
	flag.Parse()
	dataDir := envOrDefault(`HWJ_DATA_DIR`, defaultDataDir)
	addr := envOrDefault(`HWJ_ADDR`, `:`+envOrDefault(`PORT`, `8080`))

	if err := runSelfCheck(dataDir); err != nil {
		log.Printf(`self-check failed: %v`, err)
		os.Exit(1)
	}
	if *selfCheck {
		fmt.Println(`self-check passed`)
		return
	}

	mux := http.NewServeMux()
	registerApprovalAPI(mux, newApprovalDashboard(time.Now().UTC()))
	mux.HandleFunc(`/healthz`, handleHealth)
	mux.HandleFunc(`/readyz`, func(w http.ResponseWriter, r *http.Request) {
		handleReady(w, r, dataDir)
	})
	assets, _ := fs.Sub(staticFiles, `static`)
	mux.Handle(`/static/`, http.StripPrefix(`/static/`, http.FileServer(http.FS(assets))))
	mux.HandleFunc(`/`, handleIndex)

	srv := &http.Server{
		Addr:              addr,
		Handler:           logRequests(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf(`hwj-macgo-0021 server listening on %s`, addr)
		errCh <- srv.ListenAndServe()
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-stop:
		log.Printf(`received signal %s, shutting down`, sig)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			log.Printf(`graceful shutdown failed: %v`, err)
			os.Exit(1)
		}
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf(`server error: %v`, err)
			os.Exit(1)
		}
	}
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != `` {
		return value
	}
	return fallback
}

func runSelfCheck(dataDir string) error {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return fmt.Errorf(`create data dir %q: %w`, dataDir, err)
	}
	probe := filepath.Join(dataDir, `.selfcheck`)
	if err := os.WriteFile(probe, []byte(`ok`), 0o600); err != nil {
		return fmt.Errorf(`write data dir %q: %w`, dataDir, err)
	}
	if err := os.Remove(probe); err != nil {
		return fmt.Errorf(`remove probe %q: %w`, probe, err)
	}
	return nil
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `method not allowed`, http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		`status`:  `ok`,
		`service`: `hwj-macgo-0021`,
	})
}

func handleReady(w http.ResponseWriter, r *http.Request, dataDir string) {
	if r.Method != http.MethodGet {
		http.Error(w, `method not allowed`, http.StatusMethodNotAllowed)
		return
	}
	if err := runSelfCheck(dataDir); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			`status`: `unavailable`,
			`reason`: err.Error(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{`status`: `ready`})
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != `/` {
		http.NotFound(w, r)
		return
	}
	data, err := staticFiles.ReadFile(`static/index.html`)
	if err != nil {
		http.Error(w, `asset unavailable`, http.StatusInternalServerError)
		return
	}
	w.Header().Set(`Content-Type`, `text/html; charset=utf-8`)
	_, _ = w.Write(data)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set(`Content-Type`, `application/json; charset=utf-8`)
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf(`%s %s %s`, r.Method, r.URL.Path, time.Since(start))
	})
}
