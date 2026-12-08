package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	pool, err := pgxpool.New(context.Background(), cfg.databaseURL)
	if err != nil {
		return errors.New("konfigurasi koneksi PostgreSQL tidak valid")
	}
	defer pool.Close()

	server := &http.Server{
		Addr:              cfg.httpAddr,
		Handler:           routes(pool, cfg),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Menjalankan server HTTP di %s", server.Addr)
	return server.ListenAndServe()
}
