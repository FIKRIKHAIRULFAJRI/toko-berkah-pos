package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestAuthLimiterLogin(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	l := newAuthLimiter()
	l.now = func() time.Time { return now }

	for i := 0; i < loginFailPerKey; i++ {
		if !l.allowLogin("192.0.2.1", "pengelola") {
			t.Fatalf("attempt %d unexpectedly blocked", i+1)
		}
		l.recordLoginFailure("192.0.2.1", "pengelola")
	}
	if l.allowLogin("192.0.2.1", "PENGELOLA") {
		t.Fatal("login should be rate-limited after max failures")
	}
	if !l.allowLogin("192.0.2.2", "pengelola") {
		t.Fatal("different IP should not be blocked by per-key limit")
	}

	now = now.Add(loginFailWindow + time.Second)
	if !l.allowLogin("192.0.2.1", "pengelola") {
		t.Fatal("login should be allowed after window expires")
	}
}

func TestAuthLimiterResetAndAnon(t *testing.T) {
	now := time.Date(2026, 12, 26, 10, 0, 0, 0, time.UTC)
	l := newAuthLimiter()
	l.now = func() time.Time { return now }

	for i := 1; i < resetFailPerKey; i++ {
		if locked := l.recordResetFailure("192.0.2.1", "unknown-user"); locked {
			t.Fatalf("attempt %d locked too early", i)
		}
	}
	if locked := l.recordResetFailure("192.0.2.1", "unknown-user"); !locked {
		t.Fatal("5th reset failure should trigger uniform lockout")
	}
	if l.allowReset("192.0.2.1", "unknown-user") {
		t.Fatal("subsequent reset attempt should be blocked")
	}
	l.clearResetForUsername("UNKNOWN-USER")
	if !l.allowReset("192.0.2.1", "unknown-user") {
		t.Fatal("clearResetForUsername should unblock the username")
	}

	for i := 0; i < anonSessionPerIP; i++ {
		if !l.allowAnonSession("192.0.2.9") {
			t.Fatalf("anon session %d unexpectedly blocked", i+1)
		}
	}
	if l.allowAnonSession("192.0.2.9") {
		t.Fatal("anon session creation should be rate-limited after cap")
	}
}

func TestClientIP(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/session", nil)
	req.RemoteAddr = "10.0.0.5:41234"
	// Leftmost is client-spoofed, rightmost is appended by the trusted reverse proxy.
	req.Header.Set("X-Forwarded-For", "198.51.100.7, 203.0.113.10")

	if got := clientIP(req, false); got != "10.0.0.5" {
		t.Fatalf("trustProxy=false got %q, want 10.0.0.5", got)
	}
	if got := clientIP(req, true); got != "203.0.113.10" {
		t.Fatalf("trustProxy=true got %q, want rightmost 203.0.113.10", got)
	}

	multi := httptest.NewRequest(http.MethodGet, "/api/v1/auth/session", nil)
	multi.RemoteAddr = "10.0.0.5:41234"
	multi.Header.Add("X-Forwarded-For", "198.51.100.7")
	multi.Header.Add("X-Forwarded-For", "203.0.113.99")
	if got := clientIP(multi, true); got != "203.0.113.99" {
		t.Fatalf("multiple XFF headers got %q, want 203.0.113.99", got)
	}

	invalid := httptest.NewRequest(http.MethodGet, "/api/v1/auth/session", nil)
	invalid.RemoteAddr = "10.0.0.5:41234"
	invalid.Header.Set("X-Forwarded-For", "not-an-ip")
	if got := clientIP(invalid, true); got != "10.0.0.5" {
		t.Fatalf("invalid XFF got %q, want fallback 10.0.0.5", got)
	}
}

func TestAuthLimiterInFlightPreventsBurst(t *testing.T) {
	l := newAuthLimiter()
	releases := make([]func(), 0, loginFailPerKey)
	for i := 0; i < loginFailPerKey; i++ {
		rel, ok := l.acquireLogin("192.0.2.1", "pengelola")
		if !ok {
			t.Fatalf("in-flight login %d unexpectedly blocked", i+1)
		}
		releases = append(releases, rel)
	}
	if _, ok := l.acquireLogin("192.0.2.1", "pengelola"); ok {
		t.Fatal("burst exceeding loginFailPerKey should be blocked while in-flight")
	}
	for _, rel := range releases {
		rel()
	}
	rel, ok := l.acquireLogin("192.0.2.1", "pengelola")
	if !ok {
		t.Fatal("login should be allowed again after in-flight requests release")
	}
	rel()

	resetReleases := make([]func(), 0, resetFailPerKey)
	for i := 0; i < resetFailPerKey; i++ {
		rel, ok := l.acquireReset("192.0.2.1", "kasir")
		if !ok {
			t.Fatalf("in-flight reset %d unexpectedly blocked", i+1)
		}
		resetReleases = append(resetReleases, rel)
	}
	if _, ok := l.acquireReset("192.0.2.1", "kasir"); ok {
		t.Fatal("burst exceeding resetFailPerKey should be blocked while in-flight")
	}
	for _, rel := range resetReleases {
		rel()
	}
}
