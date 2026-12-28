package server

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"toko-berkah-pos/backend/internal/accounts"
)

// Set POS_TEST_DATABASE_URL only to a freshly migrated disposable database.
func TestAccountLifecycle(t *testing.T) {
	dsn := os.Getenv("POS_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires a freshly migrated disposable PostgreSQL database")
	}
	ctx := t.Context()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal("invalid test database URL")
	}
	defer pool.Close()
	password := rand.Text()
	first := accounts.Input{Username: "owner", DisplayName: "Pemilik", Password: password}
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- accounts.Bootstrap(ctx, pool, first) }()
	}
	e1, e2 := <-results, <-results
	if !(e1 == nil && errors.Is(e2, accounts.ErrInitialized) || e2 == nil && errors.Is(e1, accounts.ErrInitialized)) {
		t.Fatalf("concurrent bootstrap: %v, %v", e1, e2)
	}
	if err := accounts.Bootstrap(ctx, pool, first); !errors.Is(err, accounts.ErrInitialized) {
		t.Fatalf("repeat bootstrap: %v", err)
	}

	server := httptest.NewUnstartedServer(nil)
	origin := "https://" + server.Listener.Addr().String()
	server.Config.Handler = routes(pool, config{origin: origin, timezone: "Asia/Jakarta"})
	server.StartTLS()
	defer server.Close()
	type session struct {
		cookie *http.Cookie
		csrf   string
	}
	type result struct {
		Code       string
		Data       json.RawMessage
		Pagination struct {
			Next string `json:"next_cursor"`
		}
	}
	request := func(s session, method, path, requestOrigin string, body any) (int, result, *http.Cookie) {
		t.Helper()
		var buf bytes.Buffer
		if body != nil {
			if err := json.NewEncoder(&buf).Encode(body); err != nil {
				t.Fatal(err)
			}
		}
		req, err := http.NewRequest(method, origin+"/api/v1/"+path, &buf)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", requestOrigin)
		req.Header.Set("X-CSRF-Token", s.csrf)
		req.Header.Set("Content-Type", "application/json")
		if s.cookie != nil {
			req.AddCookie(s.cookie)
		}
		resp, err := server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var v result
		if resp.StatusCode != 204 {
			if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
				t.Fatal(err)
			}
		}
		var c *http.Cookie
		if cookies := resp.Cookies(); len(cookies) > 0 {
			c = cookies[0]
			if !c.Secure || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.Domain != "" {
				t.Fatal("cookie attributes")
			}
		}
		return resp.StatusCode, v, c
	}
	expect := func(got, want int, r result, code string) {
		t.Helper()
		if got != want || r.Code != code {
			t.Fatalf("got %d %s; want %d %s", got, r.Code, want, code)
		}
	}
	parseSession := func(r result, c *http.Cookie) (session, *identity) {
		t.Helper()
		var data struct {
			CSRF     string `json:"csrf_token"`
			User     *identity
			Timezone string
		}
		if err := json.Unmarshal(r.Data, &data); err != nil || data.CSRF == "" || data.Timezone != "Asia/Jakarta" || c == nil {
			t.Fatal("invalid session response")
		}
		return session{c, data.CSRF}, data.User
	}
	login := func(name string) (session, string) {
		t.Helper()
		status, r, c := request(session{}, "GET", "auth/session", origin, nil)
		expect(status, 200, r, "")
		anon, user := parseSession(r, c)
		if user != nil {
			t.Fatal("expected anonymous session")
		}
		body := map[string]string{"username": name, "password": password}
		status, r, _ = request(session{cookie: c}, "POST", "auth/login", origin, body)
		expect(status, 403, r, "CSRF_INVALID")
		status, r, _ = request(anon, "POST", "auth/login", "https://other.invalid", body)
		expect(status, 403, r, "CSRF_INVALID")
		status, r, _ = request(anon, "POST", "auth/login", origin, map[string]string{"username": name, "password": "wrong"})
		expect(status, 401, r, "INVALID_CREDENTIALS")
		status, r, c = request(anon, "POST", "auth/login", origin, body)
		expect(status, 200, r, "")
		auth, user := parseSession(r, c)
		if user == nil || auth.cookie.Value == anon.cookie.Value || auth.csrf == anon.csrf {
			t.Fatal("session rotation failed")
		}
		status, r, _ = request(anon, "POST", "auth/login", origin, body)
		expect(status, 403, r, "CSRF_INVALID")
		return auth, user.ID
	}
	owner, ownerID := login(" OWNER ")
	create := func(name, role string) accounts.Input {
		return accounts.Input{Username: name, DisplayName: name, Role: role, Password: password}
	}
	status, r, _ := request(owner, "POST", "users", origin, create("cashier", "CASHIER"))
	expect(status, 201, r, "")
	status, r, _ = request(owner, "POST", "users", origin, create(" Cashier ", "CASHIER"))
	expect(status, 409, r, "USERNAME_TAKEN")
	cashier, cashierID := login("cashier")
	status, r, _ = request(cashier, "GET", "users", origin, nil)
	expect(status, 403, r, "FORBIDDEN")
	status, r, _ = request(cashier, "POST", "users", origin, create("other", "MANAGER"))
	expect(status, 403, r, "FORBIDDEN")
	status, r, _ = request(cashier, "POST", "users/"+ownerID+"/deactivate", origin, nil)
	expect(status, 403, r, "FORBIDDEN")
	status, r, c := request(cashier, "POST", "auth/logout", origin, nil)
	expect(status, 204, r, "")
	if c == nil || c.MaxAge >= 0 {
		t.Fatal("logout cookie not cleared")
	}
	status, r, _ = request(cashier, "GET", "users", origin, nil)
	expect(status, 401, r, "UNAUTHENTICATED")
	cashier, _ = login("cashier")
	for range 2 {
		status, r, _ = request(owner, "POST", "users/"+cashierID+"/deactivate", origin, nil)
		expect(status, 204, r, "")
	}
	status, r, _ = request(cashier, "GET", "users", origin, nil)
	expect(status, 401, r, "UNAUTHENTICATED")
	status, r, _ = request(owner, "POST", "users/"+ownerID+"/deactivate", origin, nil)
	expect(status, 409, r, "LAST_ACTIVE_MANAGER")
	profile := func(name, role string, active bool) map[string]any {
		return map[string]any{"username": name, "display_name": "Nama baru", "role": role, "is_active": active}
	}
	denyLogin := func(name string) {
		t.Helper()
		status, r, c := request(session{}, "GET", "auth/session", origin, nil)
		expect(status, 200, r, "")
		anon, _ := parseSession(r, c)
		status, r, _ = request(anon, "POST", "auth/login", origin, map[string]string{"username": name, "password": password})
		expect(status, 401, r, "INVALID_CREDENTIALS")
	}
	denyLogin("cashier")
	status, r, _ = request(owner, "DELETE", "users/"+ownerID, origin, nil)
	expect(status, 409, r, "LAST_ACTIVE_MANAGER")
	status, r, _ = request(owner, "PUT", "users/"+ownerID, origin, profile("owner", "CASHIER", true))
	expect(status, 409, r, "LAST_ACTIVE_MANAGER")
	target := "users/" + cashierID
	status, r, _ = request(owner, "PUT", target, origin, profile("owner", "CASHIER", true))
	expect(status, 409, r, "USERNAME_TAKEN")
	status, r, _ = request(owner, "PUT", target, origin, profile("kasir", "CASHIER", true))
	expect(status, 204, r, "")
	status, r, _ = request(cashier, "GET", "users", origin, nil)
	expect(status, 401, r, "UNAUTHENTICATED")
	cashier, _ = login("kasir")
	status, r, _ = request(cashier, "DELETE", target, origin, nil)
	expect(status, 403, r, "FORBIDDEN")
	status, r, _ = request(owner, "PUT", target, origin, profile("kasir", "CASHIER", false))
	expect(status, 204, r, "")
	denyLogin("kasir")
	status, r, _ = request(owner, "PUT", target, origin, profile("kasir", "CASHIER", true))
	expect(status, 204, r, "")
	cashier, _ = login("kasir")
	status, r, _ = request(owner, "DELETE", target, origin, nil)
	expect(status, 204, r, "")
	denyLogin("kasir")
	status, r, _ = request(cashier, "GET", "users", origin, nil)
	expect(status, 401, r, "UNAUTHENTICATED")
	status, r, _ = request(owner, "PUT", target, origin, profile("kasir", "CASHIER", true))
	expect(status, 404, r, "NOT_FOUND")
	status, r, _ = request(owner, "GET", "users", origin, nil)
	expect(status, 200, r, "")
	var visible []accounts.User
	if err := json.Unmarshal(r.Data, &visible); err != nil || len(visible) != 1 || visible[0].ID != ownerID {
		t.Fatal("deleted account still visible", visible, err)
	}
	status, r, _ = request(owner, "POST", "users", origin, create("second", "MANAGER"))
	expect(status, 201, r, "")
	second, secondID := login("second")
	status, r, _ = request(owner, "GET", "users?role=MANAGER&active=true&limit=1", origin, nil)
	expect(status, 200, r, "")
	if r.Pagination.Next == "" {
		t.Fatal("missing cursor")
	}
	status, r, _ = request(owner, "GET", "users?role=MANAGER&active=true&limit=1&cursor="+r.Pagination.Next, origin, nil)
	expect(status, 200, r, "")
	var page []accounts.User
	if err := json.Unmarshal(r.Data, &page); err != nil || len(page) != 1 || page[0].ID != secondID {
		t.Fatal("unexpected second page")
	}

	var wg sync.WaitGroup
	var statuses [2]int
	start := make(chan struct{})
	for i, pair := range []struct {
		s  session
		id string
	}{{owner, ownerID}, {second, secondID}} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			status, r, _ := request(pair.s, "POST", "users/"+pair.id+"/deactivate", origin, nil)
			statuses[i] = status
			if status == 409 && r.Code != "LAST_ACTIVE_MANAGER" {
				t.Errorf("unexpected conflict: %s", r.Code)
			}
		}()
	}
	close(start)
	wg.Wait()
	sort.Ints(statuses[:])
	if statuses != [2]int{204, 409} {
		t.Fatalf("simultaneous self-deactivations: %v", statuses)
	}
	var active, liveSessions int
	var canReadEvents bool
	err = pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM pos.app_users WHERE is_active AND role='MANAGER'),
		(SELECT count(*) FROM pos.user_sessions WHERE revoked_at IS NULL),
		has_table_privilege(current_user, 'pos.account_events', 'SELECT')`).Scan(&active, &liveSessions, &canReadEvents)
	if err != nil || active != 1 || liveSessions != 1 {
		t.Fatalf("final state: managers=%d sessions=%d err=%v", active, liveSessions, err)
	}
	// pos_runtime may only INSERT audit events, so the count is checked only
	// when the test connects with a role that can read them.
	if !canReadEvents {
		t.Log("skipping account_events count: role cannot read audit events")
		return
	}
	var events int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM pos.account_events`).Scan(&events); err != nil || events != 9 {
		t.Fatalf("account events: %d err=%v", events, err)
	}
}
