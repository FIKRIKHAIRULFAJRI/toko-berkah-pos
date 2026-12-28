package server

import (
	"context"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func routes(pool *pgxpool.Pool, cfg config) http.Handler {
	return routesWithLimiter(pool, cfg, newAuthLimiter())
}

func routesWithLimiter(pool *pgxpool.Pool, cfg config, limiter *authLimiter) http.Handler {
	mux := http.NewServeMux()
	api{pool: pool, origin: cfg.origin, timezone: cfg.timezone, limiter: limiter, trustProxy: cfg.trustProxy}.register(mux)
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
	var spa http.Handler
	if cfg.staticDir != "" {
		spa = newSPAHandler(os.DirFS(cfg.staticDir))
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if spa != nil && !strings.HasPrefix(r.URL.Path, "/api/") {
			spa.ServeHTTP(w, r)
			return
		}
		h, pattern := mux.Handler(r)
		if pattern == "" {
			h.ServeHTTP(routingProblemWriter{w}, r)
			return
		}
		// ServeHTTP populates the values for wildcards such as {sale}.
		mux.ServeHTTP(w, r)
	})
}

func newSPAHandler(fsys fs.FS) http.Handler {
	fileServer := http.FileServerFS(fsys)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			w.Header().Set("Cache-Control", "no-store")
			writeProblem(w, &problem{405, "METHOD_NOT_ALLOWED", "Metode tidak tersedia untuk endpoint ini."})
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")

		cleaned := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if cleaned != "" && cleaned != "." {
			if info, err := fs.Stat(fsys, cleaned); err == nil && !info.IsDir() {
				if strings.HasPrefix(cleaned, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				} else {
					w.Header().Set("Cache-Control", "no-cache")
				}
				fileServer.ServeHTTP(w, r)
				return
			}
		}

		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob: data:; style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self'; font-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
		http.ServeFileFS(w, r, fsys, "index.html")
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
