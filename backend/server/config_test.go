package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

const testDSN = "postgresql://dummy@127.0.0.1:5432/dummy?sslmode=disable"

func prepareConfigTest(t *testing.T) {
	t.Helper()

	t.Chdir(t.TempDir())

	keys := []string{
		"HTTP_ADDR",
		"PORT",
		"DATABASE_URL",
		"APP_ORIGIN",
		"STORE_TIMEZONE",
		"TRUST_PROXY",
		"STATIC_DIR",
	}

	for _, key := range keys {
		t.Setenv(key, "")
		if err := os.Unsetenv(key); err != nil {
			t.Fatal(err)
		}
	}
}

func writeTestEnv(t *testing.T, content string) {
	t.Helper()

	if err := os.WriteFile(".env", []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func requireConfigError(t *testing.T, expected string) {
	t.Helper()

	_, err := loadConfig()
	if err == nil || !strings.Contains(err.Error(), expected) {
		t.Fatalf("expected error containing %q, got %v", expected, err)
	}
}

// CFG-001: Valid .env configuration.
func TestLoadConfigFromEnvFile(t *testing.T) {
	prepareConfigTest(t)

	writeTestEnv(t,
		"HTTP_ADDR=127.0.0.1:8081\n"+
			"DATABASE_URL="+testDSN+"\n"+
			"APP_ORIGIN=https://localhost:8443\n"+
			"STORE_TIMEZONE=Asia/Jakarta\n",
	)

	got, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}

	want := config{
		httpAddr:    "127.0.0.1:8081",
		databaseURL: testDSN,
		origin:      "https://localhost:8443",
		timezone:    "Asia/Jakarta",
	}

	if got != want {
		t.Fatalf("expected %+v, got %+v", want, got)
	}
}

// CFG-002: External environment takes precedence.
func TestLoadConfigEnvironmentPrecedence(t *testing.T) {
	prepareConfigTest(t)

	writeTestEnv(t,
		"DATABASE_URL="+testDSN+"\n"+
			"HTTP_ADDR=127.0.0.1:8081\n",
	)

	externalDSN := testDSN + "&application_name=external"

	t.Setenv("DATABASE_URL", externalDSN)
	t.Setenv("HTTP_ADDR", "127.0.0.1:9090")

	cfg, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}

	if cfg.databaseURL != externalDSN {
		t.Fatal("external DATABASE_URL was not preserved")
	}

	if cfg.httpAddr != "127.0.0.1:9090" {
		t.Fatal("external HTTP_ADDR was not preserved")
	}
}

// CFG-003: Missing .env with valid external environment.
func TestLoadConfigWithoutEnvFile(t *testing.T) {
	prepareConfigTest(t)
	t.Setenv("DATABASE_URL", testDSN)

	cfg, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}

	if cfg.databaseURL != testDSN {
		t.Fatal("external DATABASE_URL was not loaded")
	}
}

// CFG-004: Malformed .env file.
func TestLoadConfigMalformedEnvFile(t *testing.T) {
	prepareConfigTest(t)
	t.Setenv("DATABASE_URL", testDSN)

	writeTestEnv(t, "HTTP_ADDR=\"unterminated\n")

	requireConfigError(t, "gagal membaca konfigurasi file .env")
}

// CFG-005: Missing DATABASE_URL.
func TestLoadConfigMissingDatabaseURL(t *testing.T) {
	prepareConfigTest(t)

	requireConfigError(t, "DATABASE_URL wajib diisi")
}

// CFG-006: Invalid APP_ORIGIN.
func TestLoadConfigInvalidOrigin(t *testing.T) {
	prepareConfigTest(t)

	t.Setenv("DATABASE_URL", testDSN)
	t.Setenv("APP_ORIGIN", "http://localhost:8443")

	requireConfigError(t, "APP_ORIGIN wajib berupa origin HTTPS tanpa path")
}

// CFG-007: Invalid timezone.
func TestLoadConfigInvalidTimezone(t *testing.T) {
	prepareConfigTest(t)

	t.Setenv("DATABASE_URL", testDSN)
	t.Setenv("STORE_TIMEZONE", "Invalid/Timezone")

	requireConfigError(t, "STORE_TIMEZONE wajib berupa zona IANA")
}

// CFG-008: Default optional configuration.
func TestLoadConfigDefaults(t *testing.T) {
	prepareConfigTest(t)
	t.Setenv("DATABASE_URL", testDSN)

	got, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}

	want := config{
		httpAddr:    "127.0.0.1:8080",
		databaseURL: testDSN,
		origin:      "https://localhost",
		timezone:    "Asia/Jakarta",
	}

	if got != want {
		t.Fatalf("expected %+v, got %+v", want, got)
	}
}

// CFG-009: Empty or whitespace DATABASE_URL.
func TestLoadConfigEmptyDatabaseURL(t *testing.T) {
	prepareConfigTest(t)
	t.Setenv("DATABASE_URL", "   ")

	requireConfigError(t, "DATABASE_URL wajib diisi")
}

// CFG-010: Invalid .env filesystem object.
func TestLoadConfigUnreadableEnvFile(t *testing.T) {
	prepareConfigTest(t)
	t.Setenv("DATABASE_URL", testDSN)

	if err := os.Mkdir(filepath.Join(".", ".env"), 0700); err != nil {
		t.Fatal(err)
	}

	requireConfigError(t, "gagal membaca konfigurasi file .env")
}

func TestLoadConfigTrustProxy(t *testing.T) {
	for _, tc := range []struct {
		val  string
		want bool
	}{
		{"", false},
		{"false", false},
		{"true", true},
		{"TRUE", true},
		{"1", true},
	} {
		prepareConfigTest(t)
		t.Setenv("DATABASE_URL", testDSN)
		if tc.val != "" {
			t.Setenv("TRUST_PROXY", tc.val)
		}
		got, err := loadConfig()
		if err != nil {
			t.Fatalf("TRUST_PROXY=%q unexpected error: %v", tc.val, err)
		}
		if got.trustProxy != tc.want {
			t.Fatalf("TRUST_PROXY=%q got %v, want %v", tc.val, got.trustProxy, tc.want)
		}
	}
}

func TestLoadConfigPortAndStaticDir(t *testing.T) {
	prepareConfigTest(t)
	t.Setenv("DATABASE_URL", testDSN)
	t.Setenv("PORT", "10000")
	t.Setenv("STATIC_DIR", "/app/static")

	got, err := loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if got.httpAddr != ":10000" {
		t.Fatalf("PORT fallback got %q, want :10000", got.httpAddr)
	}
	if got.staticDir != "/app/static" {
		t.Fatalf("STATIC_DIR got %q, want /app/static", got.staticDir)
	}

	t.Setenv("HTTP_ADDR", "0.0.0.0:9000")
	got, err = loadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if got.httpAddr != "0.0.0.0:9000" {
		t.Fatalf("HTTP_ADDR precedence got %q, want 0.0.0.0:9000", got.httpAddr)
	}
}

func TestStaticSPAHandler(t *testing.T) {
	fsys := fstest.MapFS{
		"index.html":    &fstest.MapFile{Data: []byte("<!doctype html><div id=\"app\"></div>")},
		"assets/app.js": &fstest.MapFile{Data: []byte("console.log('ok')")},
	}
	h := newSPAHandler(fsys)

	// Asset request serves file with immutable cache header.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))
	if rec.Code != 200 || !strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("asset response: code=%d cache=%q", rec.Code, rec.Header().Get("Cache-Control"))
	}

	// SPA client-side route falls back to index.html with CSP and no-cache.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/dashboard", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "id=\"app\"") || rec.Header().Get("Cache-Control") != "no-cache" || rec.Header().Get("Content-Security-Policy") == "" {
		t.Fatalf("spa fallback: code=%d cache=%q csp=%q", rec.Code, rec.Header().Get("Cache-Control"), rec.Header().Get("Content-Security-Policy"))
	}

	// Non-GET method rejected with 405.
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/dashboard", nil))
	if rec.Code != 405 {
		t.Fatalf("POST to SPA route: code=%d, want 405", rec.Code)
	}
}
