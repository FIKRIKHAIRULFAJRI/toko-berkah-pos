package main

import (
	"errors"
	"net/url"
	"os"
	"strings"
	"time"
	_ "time/tzdata"
)

type config struct {
	httpAddr    string
	databaseURL string
	origin      string
	timezone    string
}

func loadConfig() (config, error) {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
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
	return config{httpAddr: addr, databaseURL: dsn, origin: origin, timezone: zone}, nil
}
