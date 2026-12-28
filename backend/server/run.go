package server

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func openPool(ctx context.Context, databaseURL string, defaultMaxConns int32) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, errors.New("konfigurasi koneksi PostgreSQL tidak valid")
	}
	if !strings.Contains(databaseURL, "pool_max_conns") {
		poolCfg.MaxConns = defaultMaxConns
	}
	poolCfg.MaxConnLifetime = 30 * time.Minute
	poolCfg.MaxConnIdleTime = 5 * time.Minute
	if poolCfg.ConnConfig.ConnectTimeout == 0 {
		poolCfg.ConnConfig.ConnectTimeout = 5 * time.Second
	}
	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, errors.New("konfigurasi koneksi PostgreSQL tidak valid")
	}
	return pool, nil
}

// Run starts the standalone HTTP server for local development and container deployments.
func Run() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := openPool(ctx, cfg.databaseURL, 10)
	if err != nil {
		return err
	}
	defer pool.Close()

	srv := &http.Server{
		Addr:              cfg.httpAddr,
		Handler:           routes(pool, cfg),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Printf("Menjalankan server HTTP di %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		log.Printf("Menghentikan server HTTP secara aman…")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}

// NewServerlessHandler builds an http.Handler for serverless runtimes such as Vercel.
func NewServerlessHandler() (http.Handler, error) {
	cfg, err := loadConfig()
	if err != nil {
		return nil, err
	}
	if os.Getenv("TRUST_PROXY") == "" && os.Getenv("VERCEL") != "" {
		cfg.trustProxy = true
	}
	pool, err := openPool(context.Background(), cfg.databaseURL, 4)
	if err != nil {
		return nil, err
	}
	return routes(pool, cfg), nil
}
