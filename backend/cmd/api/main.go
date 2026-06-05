package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const apiVersion = "0.1.0"

type jsonMap map[string]any

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func main() {
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, jsonMap{"status": "ok"})
	})

	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		// TODO: check DB & Redis once dependencies are wired up.
		writeJSON(w, http.StatusOK, jsonMap{"status": "ready"})
	})

	mux.HandleFunc("GET /v1/version", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, jsonMap{
			"name":    "ocrflow-api",
			"version": apiVersion,
			"env":     os.Getenv("APP_ENV"),
		})
	})

	// Placeholder routes — to be implemented per PRD §9.
	mux.HandleFunc("POST /v1/auth/register", notImplemented)
	mux.HandleFunc("POST /v1/auth/login", notImplemented)
	mux.HandleFunc("GET /v1/auth/google", notImplemented)
	mux.HandleFunc("GET /v1/auth/google/callback", notImplemented)
	mux.HandleFunc("POST /v1/keys", notImplemented)
	mux.HandleFunc("GET /v1/keys", notImplemented)
	mux.HandleFunc("POST /v1/ocr", notImplemented)
	mux.HandleFunc("GET /v1/ocr/jobs", notImplemented)

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           withLogging(mux),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("OcrFlow API listening on :%s (env=%s)", port, os.Getenv("APP_ENV"))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Graceful shutdown.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	log.Println("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}

func notImplemented(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusNotImplemented, jsonMap{
		"error":   "not_implemented",
		"message": "endpoint belum diimplementasi pada skeleton ini",
		"path":    r.URL.Path,
	})
}

func withLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
