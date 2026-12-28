package server

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"toko-berkah-pos/backend/internal/accounts"
)

// Set POS_RECOVERY_TEST_DATABASE_URL only to a freshly migrated (through 012)
// disposable database, connected as pos_runtime.
func TestPasswordRecoveryPIN(t *testing.T) {
	dsn := os.Getenv("POS_RECOVERY_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set POS_RECOVERY_TEST_DATABASE_URL to an empty database migrated through 012")
	}
	ctx := t.Context()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal("invalid test database URL")
	}
	defer pool.Close()
	var runtime bool
	err = pool.QueryRow(ctx, `SELECT current_user='pos_runtime' AND NOT has_schema_privilege(current_user,'pos','CREATE')`).Scan(&runtime)
	if err != nil || !runtime {
		t.Fatalf("test must connect as pos_runtime: %v", err)
	}
	ownerPW := rand.Text()
	if err := accounts.Bootstrap(ctx, pool, accounts.Input{Username: "owner", DisplayName: "Pengelola", Password: ownerPW}); err != nil {
		t.Fatal(err)
	}

	limiter := newAuthLimiter()
	clock := time.Now()
	limiter.now = func() time.Time { return clock }
	server := httptest.NewUnstartedServer(nil)
	origin := "https://" + server.Listener.Addr().String()
	server.Config.Handler = routesWithLimiter(pool, config{origin: origin, timezone: "Asia/Jakarta"}, limiter)
	server.StartTLS()
	defer server.Close()

	type session struct {
		cookie *http.Cookie
		csrf   string
	}
	type result struct {
		Code   string
		Detail string
		Data   json.RawMessage
	}
	request := func(s session, method, path, requestOrigin string, body any) (int, result, *http.Cookie) {
		t.Helper()
		var buf bytes.Buffer
		if body != nil {
			if err := json.NewEncoder(&buf).Encode(body); err != nil {
				t.Fatal(err)
			}
		}
		req, err := http.NewRequestWithContext(ctx, method, origin+"/api/v1/"+path, &buf)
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
		}
		return resp.StatusCode, v, c
	}
	expect := func(step string, got int, r result, want int, code string) {
		t.Helper()
		if got != want || r.Code != code {
			t.Fatalf("%s: got %d %q; want %d %q (%s)", step, got, r.Code, want, code, r.Detail)
		}
	}
	csrfFrom := func(r result) string {
		t.Helper()
		var data struct {
			CSRF string `json:"csrf_token"`
		}
		if err := json.Unmarshal(r.Data, &data); err != nil || data.CSRF == "" {
			t.Fatal("session response without CSRF token")
		}
		return data.CSRF
	}
	anonymous := func() session {
		t.Helper()
		status, r, c := request(session{}, "GET", "auth/session", origin, nil)
		expect("anonymous session", status, r, 200, "")
		if c == nil {
			t.Fatal("anonymous session without cookie")
		}
		return session{c, csrfFrom(r)}
	}
	login := func(name, pw string) (session, int, string) {
		t.Helper()
		status, r, c := request(anonymous(), "POST", "auth/login", origin, map[string]string{"username": name, "password": pw})
		if status != 200 {
			return session{}, status, r.Code
		}
		return session{c, csrfFrom(r)}, status, ""
	}
	mustLogin := func(name, pw string) session {
		t.Helper()
		s, status, code := login(name, pw)
		if status != 200 {
			t.Fatalf("login %s: %d %s", name, status, code)
		}
		return s
	}
	denyLogin := func(name, pw string) {
		t.Helper()
		if _, status, code := login(name, pw); status != 401 || code != "INVALID_CREDENTIALS" {
			t.Fatalf("login %s should fail: %d %s", name, status, code)
		}
	}
	anon := anonymous()
	reset := func(name, pin, pw string) (int, result) {
		t.Helper()
		status, r, _ := request(anon, "POST", "auth/reset-password", origin,
			map[string]string{"username": name, "recovery_pin": pin, "new_password": pw})
		return status, r
	}
	pinState := func(name string) (attempts int, locked bool) {
		t.Helper()
		err := pool.QueryRow(ctx, `SELECT pin_failed_attempts,
			(pin_locked_until IS NOT NULL AND pin_locked_until > clock_timestamp())
			FROM pos.app_users WHERE username_key=lower($1)`, name).Scan(&attempts, &locked)
		if err != nil {
			t.Fatal(err)
		}
		return attempts, locked
	}
	expectPINState := func(step, name string, attempts int, locked bool) {
		t.Helper()
		if a, l := pinState(name); a != attempts || l != locked {
			t.Fatalf("%s: %s attempts=%d locked=%v; want attempts=%d locked=%v", step, name, a, l, attempts, locked)
		}
	}
	liveSessions := func(name string) int {
		t.Helper()
		var n int
		err := pool.QueryRow(ctx, `SELECT count(*) FROM pos.user_sessions s JOIN pos.app_users u ON u.id=s.user_id
			WHERE u.username_key=lower($1) AND s.revoked_at IS NULL AND s.expires_at > clock_timestamp()`, name).Scan(&n)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}

	owner := mustLogin("owner", ownerPW)
	kasirPW := rand.Text()

	// 1. PIN pemulihan saat membuat akun harus 6 digit angka.
	newCashier := func(pin string) map[string]string {
		return map[string]string{"username": "kasir", "display_name": "Kasir", "role": "CASHIER", "password": kasirPW, "recovery_pin": pin}
	}
	for _, pin := range []string{"123", "1234", "12345", "1234567", "12345a", " 123456", "ï¼‘ï¼’ï¼“ï¼”ï¼•ï¼–"} {
		status, r, _ := request(owner, "POST", "users", origin, newCashier(pin))
		expect("create with PIN "+pin, status, r, 422, "VALIDATION_FAILED")
	}
	status, r, _ := request(owner, "POST", "users", origin, newCashier("432109"))
	expect("create cashier with PIN", status, r, 201, "")
	if strings.Contains(string(r.Data), "$2") || strings.Contains(string(r.Data), "432109") {
		t.Fatal("create response leaks the PIN or its hash")
	}

	// 2. Daftar akun hanya menampilkan status PIN, bukan PIN atau hash-nya.
	status, r, _ = request(owner, "GET", "users", origin, nil)
	expect("list users", status, r, 200, "")
	if strings.Contains(string(r.Data), "$2") || strings.Contains(string(r.Data), "432109") {
		t.Fatal("user list leaks the PIN or its hash")
	}
	var list []accounts.User
	if err := json.Unmarshal(r.Data, &list); err != nil {
		t.Fatal(err)
	}
	var kasirID string
	hasPIN := map[string]bool{}
	for _, u := range list {
		hasPIN[u.Username] = u.HasRecoveryPIN
		if u.Username == "kasir" {
			kasirID = u.ID
		}
	}
	if kasirID == "" || !hasPIN["kasir"] || hasPIN["owner"] {
		t.Fatalf("has_recovery_pin: %v", hasPIN)
	}

	// 3. Reset kata sandi tetap wajib origin dan token CSRF yang sah.
	body := map[string]string{"username": "kasir", "recovery_pin": "432109", "new_password": rand.Text()}
	status, r, _ = request(session{cookie: anon.cookie}, "POST", "auth/reset-password", origin, body)
	expect("reset without CSRF token", status, r, 403, "CSRF_INVALID")
	status, r, _ = request(anon, "POST", "auth/reset-password", "https://other.invalid", body)
	expect("reset from other origin", status, r, 403, "CSRF_INVALID")
	status, r, _ = request(session{}, "POST", "auth/reset-password", origin, body)
	expect("reset without session", status, r, 403, "CSRF_INVALID")

	// 4. Input tidak valid ditolak dan tidak dihitung sebagai percobaan PIN.
	for _, c := range []struct{ step, name, pin, pw string }{
		{"short PIN", "kasir", "1234", "Baru1234"},
		{"non-digit PIN", "kasir", "12345a", "Baru1234"},
		{"empty new password", "kasir", "432109", ""},
		{"short new password", "kasir", "432109", "Baru123"},
		{"new password over 72 bytes", "kasir", "432109", strings.Repeat("a", 73)},
		{"empty username", "", "432109", "Baru1234"},
	} {
		status, r = reset(c.name, c.pin, c.pw)
		expect(c.step, status, r, 422, "VALIDATION_FAILED")
	}
	status, r, _ = request(anon, "POST", "auth/reset-password", origin,
		map[string]any{"username": "kasir", "recovery_pin": "432109", "new_password": "Baru1234", "role": "MANAGER"})
	expect("unknown field", status, r, 400, "INVALID_REQUEST")
	expectPINState("after invalid input", "kasir", 0, false)
	denyLogin("kasir", "Baru1234")

	// 5. Akun tidak ada, akun tanpa PIN, dan PIN salah memberi respons yang sama.
	_, unknown := reset("tidak-ada", "432109", rand.Text())
	status, noPIN := reset("owner", "432109", rand.Text())
	expect("owner without PIN", status, noPIN, 401, "INVALID_RECOVERY_PIN")
	status, wrong := reset("kasir", "000000", rand.Text())
	expect("wrong PIN", status, wrong, 401, "INVALID_RECOVERY_PIN")
	if unknown.Code != "INVALID_RECOVERY_PIN" || unknown.Detail != noPIN.Detail || noPIN.Detail != wrong.Detail {
		t.Fatalf("responses reveal account state: %q / %q / %q", unknown.Detail, noPIN.Detail, wrong.Detail)
	}
	mustLogin("owner", ownerPW)
	expectPINState("owner without PIN", "owner", 0, false)
	expectPINState("first wrong PIN", "kasir", 1, false)

	// 6. Percobaan salah tersimpan; PIN benar mengganti sandi dan mencabut sesi lama.
	kasirSession := mustLogin("kasir", kasirPW)
	for i := 2; i <= 4; i++ {
		status, r = reset("kasir", "111111", rand.Text())
		expect("wrong PIN", status, r, 401, "INVALID_RECOVERY_PIN")
	}
	expectPINState("after 4 wrong PINs", "kasir", 4, false)
	newPW := rand.Text()
	status, r = reset(" KASIR ", "432109", newPW)
	expect("reset with correct PIN", status, r, 204, "")
	expectPINState("after successful reset", "kasir", 0, false)
	if n := liveSessions("kasir"); n != 0 {
		t.Fatalf("old sessions still active after reset: %d", n)
	}
	status, r, _ = request(kasirSession, "GET", "users", origin, nil)
	expect("old session after reset", status, r, 401, "UNAUTHENTICATED")
	denyLogin("kasir", kasirPW)
	kasirPW = newPW
	mustLogin("kasir", kasirPW)

	// 7. Lima kali salah mengunci PIN selama 15 menit.
	for i := 1; i <= 4; i++ {
		status, r = reset("kasir", "111111", rand.Text())
		expect("wrong PIN before lock", status, r, 401, "INVALID_RECOVERY_PIN")
	}
	status, r = reset("kasir", "111111", rand.Text())
	expect("fifth wrong PIN", status, r, 429, "PIN_LOCKED")
	expectPINState("after lock", "kasir", 5, true)
	var window bool
	err = pool.QueryRow(ctx, `SELECT pin_locked_until BETWEEN clock_timestamp()+interval '14 minutes' AND clock_timestamp()+interval '15 minutes'
		FROM pos.app_users WHERE username_key='kasir'`).Scan(&window)
	if err != nil || !window {
		t.Fatalf("lock duration is not about 15 minutes: %v", err)
	}
	status, r = reset("kasir", "432109", rand.Text())
	expect("correct PIN while locked", status, r, 429, "PIN_LOCKED")
	expectPINState("correct PIN while locked", "kasir", 5, true)
	mustLogin("kasir", kasirPW)

	// 8. Setelah masa kunci habis, Kasir mendapat 5 kesempatan baru.
	expireLock := func() {
		t.Helper()
		clock = clock.Add(16 * time.Minute)
		if _, err := pool.Exec(ctx, `UPDATE pos.app_users SET pin_locked_until=clock_timestamp()-interval '1 second' WHERE username_key='kasir'`); err != nil {
			t.Fatal(err)
		}
	}
	expireLock()
	for i := 1; i <= 4; i++ {
		status, r = reset("kasir", "111111", rand.Text())
		expect("wrong PIN after lock expired", status, r, 401, "INVALID_RECOVERY_PIN")
		expectPINState("wrong PIN after lock expired", "kasir", i, false)
	}
	status, r = reset("kasir", "111111", rand.Text())
	expect("fifth wrong PIN after lock expired", status, r, 429, "PIN_LOCKED")
	expectPINState("locked after fresh round", "kasir", 5, true)

	// Setelah kunci kedua habis, PIN benar dapat dipakai lagi.
	expireLock()
	newPW = rand.Text()
	status, r = reset("kasir", "432109", newPW)
	expect("reset after lock expired", status, r, 204, "")
	expectPINState("after lock expired", "kasir", 0, false)
	denyLogin("kasir", kasirPW)
	kasirPW = newPW
	mustLogin("kasir", kasirPW)

	// 9. Pengelola mengganti PIN: kunci dibuka, PIN lama tidak berlaku.
	for i := 1; i <= 5; i++ {
		reset("kasir", "111111", rand.Text())
	}
	expectPINState("locked again", "kasir", 5, true)
	profile := func(extra map[string]any) map[string]any {
		p := map[string]any{"username": "kasir", "display_name": "Kasir", "role": "CASHIER", "is_active": true}
		for k, v := range extra {
			p[k] = v
		}
		return p
	}
	status, r, _ = request(owner, "PUT", "users/"+kasirID, origin, profile(map[string]any{"recovery_pin": "98765a"}))
	expect("manager sets invalid PIN", status, r, 422, "VALIDATION_FAILED")
	expectPINState("after invalid manager PIN", "kasir", 5, true)
	status, r, _ = request(owner, "PUT", "users/"+kasirID, origin, profile(map[string]any{"recovery_pin": "987654"}))
	expect("manager sets new PIN", status, r, 204, "")
	expectPINState("after manager PIN change", "kasir", 0, false)
	status, r = reset("kasir", "432109", rand.Text())
	expect("old PIN after manager change", status, r, 401, "INVALID_RECOVERY_PIN")
	newPW = rand.Text()
	status, r = reset("kasir", "987654", newPW)
	expect("new PIN after manager change", status, r, 204, "")
	kasirPW = newPW

	// 10. Pengelola mereset sandi langsung: sesi lama dicabut, PIN tetap ada.
	kasirSession = mustLogin("kasir", kasirPW)
	managerPW := rand.Text()
	status, r, _ = request(owner, "PUT", "users/"+kasirID, origin, profile(map[string]any{"password": managerPW}))
	expect("manager resets password", status, r, 204, "")
	if n := liveSessions("kasir"); n != 0 {
		t.Fatalf("sessions still active after manager reset: %d", n)
	}
	status, r, _ = request(kasirSession, "GET", "users", origin, nil)
	expect("old session after manager reset", status, r, 401, "UNAUTHENTICATED")
	denyLogin("kasir", kasirPW)
	kasirPW = managerPW
	mustLogin("kasir", kasirPW)
	var keepsPIN bool
	if err := pool.QueryRow(ctx, `SELECT recovery_pin_hash IS NOT NULL FROM pos.app_users WHERE id=$1`, kasirID).Scan(&keepsPIN); err != nil || !keepsPIN {
		t.Fatalf("password reset must keep the recovery PIN: %v", err)
	}
	if n := liveSessions("owner"); n == 0 {
		t.Fatal("manager session must stay active")
	}

	// 11. Akun nonaktif tidak bisa memakai PIN dan tidak membocorkan statusnya.
	status, r, _ = request(owner, "PUT", "users/"+kasirID, origin, profile(map[string]any{"is_active": false}))
	expect("deactivate cashier", status, r, 204, "")
	status, inactive := reset("kasir", "987654", rand.Text())
	expect("inactive account", status, inactive, 401, "INVALID_RECOVERY_PIN")
	if inactive.Detail != unknown.Detail {
		t.Fatalf("inactive account response differs: %q", inactive.Detail)
	}
	expectPINState("inactive account", "kasir", 0, false)
	denyLogin("kasir", kasirPW)
}
