package main

import (
	"context"
	"io"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func routes(pool *pgxpool.Pool, cfg config) http.Handler {
	mux := http.NewServeMux()
	api{pool: pool, origin: cfg.origin, timezone: cfg.timezone}.register(mux)
	mux.HandleFunc("GET /api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"data":{"status":"ok"}}`)
	})
	mux.HandleFunc("GET /api/v1/ready", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			writeProblem(w, &problem{503, "TEMPORARILY_UNAVAILABLE", "Database belum dapat diakses."})
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"data":{"status":"ready"}}`)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h, pattern := mux.Handler(r)
		if pattern == "" {
			h.ServeHTTP(routingProblemWriter{w}, r)
			return
		}
		// ServeHTTP populates the values for wildcards such as {sale}.
		mux.ServeHTTP(w, r)
	})
}

// Translate ServeMux's plain-text routing errors while retaining Allow on 405.
type routingProblemWriter struct{ http.ResponseWriter }

func (w routingProblemWriter) WriteHeader(status int) {
	w.Header().Del("X-Content-Type-Options")
	w.Header().Set("Cache-Control", "no-store")
	if status == http.StatusMethodNotAllowed {
		writeProblem(w.ResponseWriter, &problem{405, "METHOD_NOT_ALLOWED", "Metode tidak tersedia untuk endpoint ini."})
		return
	}
	writeProblem(w.ResponseWriter, notFound)
}

func (w routingProblemWriter) Write(p []byte) (int, error) { return len(p), nil }
