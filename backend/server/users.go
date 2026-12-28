package server

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"toko-berkah-pos/backend/internal/accounts"
)

func manager(ctx context.Context, q querier, r *http.Request) (identity, error) {
	u, err := current(ctx, q, rawToken(r))
	if err == nil && u.Role != "MANAGER" {
		return u, forbidden
	}
	return u, err
}

func (a api) adminWrite(r *http.Request, action func(pgx.Tx, identity) error) error {
	ctx := r.Context()
	return pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		if err := accounts.Lock(ctx, tx); err != nil {
			return err
		}
		u, err := manager(ctx, tx, r)
		if err != nil {
			return err
		}
		return action(tx, u)
	})
}

func (a api) createUser(w http.ResponseWriter, r *http.Request) error {
	var in accounts.Input
	if err := decode(w, r, &in); err != nil {
		return err
	}
	if _, err := manager(r.Context(), a.pool, r); err != nil {
		return err
	}
	hash, err := in.Hash()
	if err != nil {
		return err
	}
	if err := in.PreparePIN(); err != nil {
		return err
	}
	var u accounts.User
	err = a.adminWrite(r, func(tx pgx.Tx, actor identity) error {
		var err error
		u, err = accounts.Create(r.Context(), tx, actor.ID, in, hash)
		return err
	})
	if err != nil {
		return err
	}
	respond(w, 201, map[string]any{"data": u})
	return nil
}

func positiveID(s string) bool {
	n, err := strconv.ParseInt(s, 10, 64)
	return err == nil && n > 0 && strconv.FormatInt(n, 10) == s
}
func (a api) changeUser(w http.ResponseWriter, r *http.Request) error {
	var profile accounts.Profile
	action := "DEACTIVATE"
	if r.Method == http.MethodPut {
		action = "UPDATE"
		if err := decode(w, r, &profile); err != nil {
			return err
		}
		if _, err := manager(r.Context(), a.pool, r); err != nil {
			return err
		}
		if err := profile.PrepareHashes(); err != nil {
			return err
		}
	} else if hasRequestBody(r) {
		return bad
	} else if r.Method == http.MethodDelete {
		action = "DELETE"
	}
	err := a.adminWrite(r, func(tx pgx.Tx, actor identity) error {
		target := r.PathValue("user_id")
		if !positiveID(target) {
			return bad
		}
		err := accounts.Change(r.Context(), tx, actor.ID, target, action, profile, digest(rawToken(r)))
		if errors.Is(err, pgx.ErrNoRows) {
			return &problem{404, "NOT_FOUND", "Akun tidak ditemukan."}
		}
		return err
	})
	if err != nil {
		return err
	}
	if action == "UPDATE" && profile.RecoveryPIN != "" {
		a.limiter.clearResetForUsername(profile.Username)
	}
	w.WriteHeader(204)
	return nil
}

type userPage struct {
	role, active string
	limit, page  int
	after        string
}

func (p userPage) cursor(id, token string) string {
	mac := hmac.New(sha256.New, []byte(token))
	mac.Write([]byte("users/v1/id-asc/" + p.role + "/" + p.active + "/" + id))
	return base64.RawURLEncoding.EncodeToString([]byte(id + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))))
}

func parsePage(r *http.Request) (userPage, error) {
	q, err := url.ParseQuery(r.URL.RawQuery)
	p := userPage{role: q.Get("role"), active: q.Get("active"), limit: 20, page: 1, after: "0"}
	if err != nil || q.Has("cursor") && q.Has("page") {
		return p, bad
	}
	for key, v := range q {
		if len(v) != 1 || v[0] == "" {
			return p, bad
		}
		switch key {
		case "role":
			if p.role != "MANAGER" && p.role != "CASHIER" {
				return p, bad
			}
		case "active":
			if p.active != "true" && p.active != "false" {
				return p, bad
			}
		case "limit":
			p.limit, err = strconv.Atoi(v[0])
			if err != nil || p.limit < 1 || p.limit > 100 {
				return p, bad
			}
		case "page":
			p.page, err = strconv.Atoi(v[0])
			if err != nil || p.page < 1 || p.page > 100000 {
				return p, bad
			}
		case "cursor":
			raw, err := base64.RawURLEncoding.DecodeString(v[0])
			id, _, ok := strings.Cut(string(raw), ".")
			if err != nil || !ok || !positiveID(id) || !hmac.Equal([]byte(v[0]), []byte(p.cursor(id, rawToken(r)))) {
				return p, bad
			}
			p.after = id
		default:
			return p, bad
		}
	}
	return p, nil
}
func (a api) users(w http.ResponseWriter, r *http.Request) error {
	if _, err := manager(r.Context(), a.pool, r); err != nil {
		return err
	}
	p, err := parsePage(r)
	if err != nil {
		return err
	}
	offset := 0
	if p.page > 1 {
		offset = (p.page - 1) * p.limit
	}
	rows, err := a.pool.Query(r.Context(), `SELECT `+accounts.Columns+`,count(*) OVER() FROM pos.app_users WHERE deleted_at IS NULL AND id>$1 AND ($2::text='' OR role=$2)
		AND ($3::text='' OR is_active=NULLIF($3,'')::boolean) ORDER BY id LIMIT $4 OFFSET $5`, p.after, p.role, p.active, p.limit+1, offset)
	if err != nil {
		return err
	}
	defer rows.Close()
	users := make([]accounts.User, 0, p.limit)
	var next *string
	var total int64
	for rows.Next() {
		if len(users) == p.limit {
			cursor := p.cursor(users[p.limit-1].ID, rawToken(r))
			next = &cursor
			break
		}
		var u accounts.User
		if err := rows.Scan(&u.ID, &u.Username, &u.DisplayName, &u.Role, &u.Active, &u.HasRecoveryPIN, &u.CreatedAt, &total); err != nil {
			return err
		}
		u.CreatedAt = u.CreatedAt.UTC()
		users = append(users, u)
	}
	if len(users) == 0 && p.page > 1 {
		// Window counts need at least one row, so count separately for empty deep pages.
		if err := a.pool.QueryRow(r.Context(), `SELECT count(*) FROM pos.app_users WHERE deleted_at IS NULL AND id>$1 AND ($2::text='' OR role=$2)
			AND ($3::text='' OR is_active=NULLIF($3,'')::boolean)`, p.after, p.role, p.active).Scan(&total); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(p.limit) - 1) / int64(p.limit))
	}
	respond(w, 200, map[string]any{"data": users, "pagination": map[string]any{
		"limit": p.limit, "page": p.page, "total": total, "total_pages": totalPages, "next_cursor": next,
	}})
	return nil
}
