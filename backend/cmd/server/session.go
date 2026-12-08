package main

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

const cookieName = "__Host-pos_session"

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
		if err != nil || len(in.Password) > 72 || bcrypt.CompareHashAndPassword([]byte(hash), []byte(in.Password)) != nil {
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
		return err
	}
	cookie(w, next, 8*3600)
	a.sessionResponse(w, next, &user)
	return nil
}
func (a api) logout(w http.ResponseWriter, r *http.Request) error {
	if r.ContentLength != 0 {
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
