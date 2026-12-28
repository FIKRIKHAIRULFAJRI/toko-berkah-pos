package api

import (
	"io"
	"log"
	"net/http"
	"sync"

	"toko-berkah-pos/backend/server"
)

var (
	initOnce sync.Once
	handler  http.Handler
	initErr  error
)

// Handler is the Vercel Go Serverless Function entrypoint for /api/*.
func Handler(w http.ResponseWriter, r *http.Request) {
	initOnce.Do(func() {
		handler, initErr = server.NewServerlessHandler()
		if initErr != nil {
			log.Printf("Inisialisasi server gagal: %v", initErr)
		}
	})
	if initErr != nil {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = io.WriteString(w, `{"code":"TEMPORARILY_UNAVAILABLE","detail":"Konfigurasi server belum siap."}`)
		return
	}
	handler.ServeHTTP(w, r)
}
