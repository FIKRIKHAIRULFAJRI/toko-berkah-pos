package server

import (
	"errors"
	"net/url"
	"os"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/joho/godotenv"
)

type config struct {
	httpAddr    string
	databaseURL string
	origin      string
	timezone    string
	trustProxy  bool
	staticDir   string
}

func loadConfig() (config, error) {
	// Load local development configuration when available.
	// Existing environment variables take precedence.
	if err := godotenv.Load(".env"); err != nil && !errors.Is(err, os.ErrNotExist) {
		return config{}, errors.New("gagal membaca konfigurasi file .env")
	}

	addr := strings.TrimSpace(os.Getenv("HTTP_ADDR"))
	if addr == "" {
		if port := strings.TrimSpace(os.Getenv("PORT")); port != "" {
			addr = ":" + port
		} else {
			addr = "127.0.0.1:8080"
		}
	}

	dsn := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dsn == "" {
		return config{}, errors.New("DATABASE_URL wajib diisi")
	}

	origin := os.Getenv("APP_ORIGIN")
	if origin == "" {
		origin = "https://localhost"
	}

	u, err := url.Parse(origin)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || origin != "https://"+u.Host {
		return config{}, errors.New("APP_ORIGIN wajib berupa origin HTTPS tanpa path")
	}

	zone := os.Getenv("STORE_TIMEZONE")
	if zone == "" {
		zone = "Asia/Jakarta"
	}

	if _, err := time.LoadLocation(zone); err != nil || zone == "Local" {
		return config{}, errors.New("STORE_TIMEZONE wajib berupa zona IANA")
	}

	trustProxy := strings.EqualFold(strings.TrimSpace(os.Getenv("TRUST_PROXY")), "true") || strings.TrimSpace(os.Getenv("TRUST_PROXY")) == "1"
	staticDir := strings.TrimSpace(os.Getenv("STATIC_DIR"))

	return config{
		httpAddr:    addr,
		databaseURL: dsn,
		origin:      origin,
		timezone:    zone,
		trustProxy:  trustProxy,
		staticDir:   staticDir,
	}, nil
}
