package server

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
	"toko-berkah-pos/backend/internal/accounts"
)

const cookieName = "__Host-pos_session"

var dummyLoginHash, _ = bcrypt.GenerateFromPassword([]byte("toko-berkah-dummy-login"), bcrypt.DefaultCost)

type identity struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
	Role        string `json:"role"`
}

func rawToken(r *http.Request) string {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return ""
	}
	return c.Value
}
func digest(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
func csrfToken(token string) string {
	mac := hmac.New(sha256.New, []byte(token))
	mac.Write([]byte("pos/csrf/v1"))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}
func checkCSRF(r *http.Request) error {
	token := rawToken(r)
	if token == "" || !hmac.Equal([]byte(csrfToken(token)), []byte(r.Header.Get("X-CSRF-Token"))) {
		return csrfInvalid
	}
	return nil
}
func cookie(w http.ResponseWriter, token string, age int) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: token, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, MaxAge: age})
}

type querier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func current(ctx context.Context, q querier, token string) (identity, error) {
	var u identity
	err := q.QueryRow(ctx, `SELECT u.id::text,u.display_name,u.role FROM pos.user_sessions s
		JOIN pos.app_users u ON u.id=s.user_id WHERE s.token_digest=$1 AND s.revoked_at IS NULL
		AND s.expires_at>clock_timestamp() AND u.is_active`, digest(token)).Scan(&u.ID, &u.DisplayName, &u.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return u, unauthenticated
	}
	return u, err
}
func (a api) sessionResponse(w http.ResponseWriter, token string, user *identity) {
	respond(w, 200, map[string]any{"data": map[string]any{"user": user, "csrf_token": csrfToken(token), "timezone": a.timezone}})
}
func (a api) session(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	token := rawToken(r)
	if token != "" {
		u, err := current(ctx, a.pool, token)
		if err == nil {
			a.sessionResponse(w, token, &u)
			return nil
		}
		if err != unauthenticated {
			return err
		}
		var live bool
		err = a.pool.QueryRow(ctx, `SELECT EXISTS(SELECT FROM pos.anonymous_sessions WHERE token_digest=$1 AND expires_at>now())`, digest(token)).Scan(&live)
		if err != nil {
			return err
		}
		if live {
			a.sessionResponse(w, token, nil)
			return nil
		}
	}
	if !a.limiter.allowAnonSession(clientIP(r, a.trustProxy)) {
		return rateLimited
	}
	token = rand.Text()
	if _, err := a.pool.Exec(ctx, `DELETE FROM pos.anonymous_sessions WHERE expires_at<=now()`); err != nil {
		return err
	}
	if _, err := a.pool.Exec(ctx, `INSERT INTO pos.anonymous_sessions VALUES($1,now()+interval '15 minutes')`, digest(token)); err != nil {
		return err
	}
	cookie(w, token, 900)
	a.sessionResponse(w, token, nil)
	return nil
}

func (a api) login(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	ip := clientIP(r, a.trustProxy)
	releaseLogin, ok := a.limiter.acquireLogin(ip, in.Username)
	if !ok {
		return rateLimited
	}
	defer releaseLogin()
	ctx := r.Context()
	old := digest(rawToken(r))
	next := rand.Text()
	var user identity
	err := pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		var live bool
		err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM pos.anonymous_sessions WHERE token_digest=$1 AND expires_at>clock_timestamp()
			UNION ALL SELECT FROM pos.user_sessions WHERE token_digest=$1 AND revoked_at IS NULL AND expires_at>clock_timestamp())`, old).Scan(&live)
		if err != nil {
			return err
		}
		if !live {
			return csrfInvalid
		}

		// Lock the account before any session row, as deactivation does.
		var hash string
		err = tx.QueryRow(ctx, `SELECT id::text,display_name,role,password_hash FROM pos.app_users WHERE username_key=lower($1) AND is_active FOR SHARE`, strings.TrimSpace(in.Username)).Scan(&user.ID, &user.DisplayName, &user.Role, &hash)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		if errors.Is(err, pgx.ErrNoRows) {
			_ = bcrypt.CompareHashAndPassword(dummyLoginHash, []byte(in.Password))
			return &problem{401, "INVALID_CREDENTIALS", "Nama pengguna atau kata sandi salah."}
		}
		if len(in.Password) > 72 || bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
			return &problem{401, "INVALID_CREDENTIALS", "Nama pengguna atau kata sandi salah."}
		}
		// Consume the previous session only if the whole login commits.
		tag, err := tx.Exec(ctx, `DELETE FROM pos.anonymous_sessions WHERE token_digest=$1 AND expires_at>clock_timestamp()`, old)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			tag, err = tx.Exec(ctx, `UPDATE pos.user_sessions SET revoked_at=clock_timestamp() WHERE token_digest=$1 AND revoked_at IS NULL AND expires_at>clock_timestamp()`, old)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return csrfInvalid
			}
		}
		_, err = tx.Exec(ctx, `INSERT INTO pos.user_sessions(user_id,token_digest,expires_at) VALUES($1,$2,clock_timestamp()+interval '8 hours')`, user.ID, digest(next))
		return err
	})
	if err != nil {
		var p *problem
		if errors.As(err, &p) && p.code == "INVALID_CREDENTIALS" {
			a.limiter.recordLoginFailure(ip, in.Username)
		}
		return err
	}
	a.limiter.clearLogin(ip, in.Username)
	cookie(w, next, 8*3600)
	a.sessionResponse(w, next, &user)
	return nil
}
func hasRequestBody(r *http.Request) bool {
	if r.ContentLength > 0 {
		return true
	}
	if r.Body == nil || r.ContentLength == 0 {
		return false
	}
	var b [1]byte
	n, err := r.Body.Read(b[:])
	return n > 0 || (err != nil && !errors.Is(err, io.EOF))
}

func (a api) logout(w http.ResponseWriter, r *http.Request) error {
	if hasRequestBody(r) {
		return bad
	}
	tag, err := a.pool.Exec(r.Context(), `UPDATE pos.user_sessions SET revoked_at=clock_timestamp() WHERE token_digest=$1 AND revoked_at IS NULL AND expires_at>clock_timestamp()`, digest(rawToken(r)))
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return unauthenticated
	}
	cookie(w, "", -1)
	w.WriteHeader(204)
	return nil
}

func (a api) resetPassword(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Username    string `json:"username"`
		RecoveryPIN string `json:"recovery_pin"`
		NewPassword string `json:"new_password"`
	}
	if err := decode(w, r, &in); err != nil {
		return err
	}
	ip := clientIP(r, a.trustProxy)
	releaseReset, ok := a.limiter.acquireReset(ip, in.Username)
	if !ok {
		return accounts.ErrPINLocked
	}
	defer releaseReset()
	sessionDigest := digest(rawToken(r))
	verifySession := func(tx pgx.Tx) error {
		var live bool
		err := tx.QueryRow(r.Context(), `SELECT EXISTS(SELECT FROM pos.anonymous_sessions WHERE token_digest=$1 AND expires_at>clock_timestamp()
			UNION ALL SELECT FROM pos.user_sessions WHERE token_digest=$1 AND revoked_at IS NULL AND expires_at>clock_timestamp())`, sessionDigest).Scan(&live)
		if err != nil {
			return err
		}
		if !live {
			return csrfInvalid
		}
		return nil
	}
	if err := accounts.ResetWithPIN(r.Context(), a.pool, verifySession, in.Username, in.RecoveryPIN, in.NewPassword); err != nil {
		if errors.Is(err, accounts.ErrInvalidRecovery) {
			if a.limiter.recordResetFailure(ip, in.Username) {
				return accounts.ErrPINLocked
			}
		} else if errors.Is(err, accounts.ErrPINLocked) {
			a.limiter.recordResetFailure(ip, in.Username)
		} else if err == csrfInvalid {
			a.limiter.recordResetIPFailure(ip)
		}
		return err
	}
	a.limiter.clearReset(ip, in.Username)
	w.WriteHeader(204)
	return nil
}
