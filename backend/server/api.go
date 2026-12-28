package server

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"toko-berkah-pos/backend/internal/accounts"
)

type api struct {
	pool             *pgxpool.Pool
	origin, timezone string
	limiter          *authLimiter
	trustProxy       bool
}
type problem struct {
	status       int
	code, detail string
}

func (p *problem) Error() string { return p.detail }

var (
	bad             = &problem{400, "INVALID_REQUEST", "Permintaan tidak valid."}
	invalid         = &problem{422, "VALIDATION_FAILED", "Periksa nilai field yang dikirim."}
	csrfInvalid     = &problem{403, "CSRF_INVALID", "Origin atau token CSRF tidak sesuai sesi."}
	unauthenticated = &problem{401, "UNAUTHENTICATED", "Sesi aktif diperlukan."}
	forbidden       = &problem{403, "FORBIDDEN", "Operasi khusus Pengelola."}
	rateLimited     = &problem{429, "RATE_LIMITED", "Terlalu banyak permintaan. Coba lagi dalam beberapa menit."}
)

type endpoint func(http.ResponseWriter, *http.Request) error

func (a api) register(mux *http.ServeMux) {
	routes := map[string]endpoint{
		"GET /api/v1/auth/session":                a.session,
		"POST /api/v1/auth/login":                 a.login,
		"POST /api/v1/auth/logout":                a.logout,
		"POST /api/v1/auth/reset-password":        a.resetPassword,
		"GET /api/v1/users":                       a.users,
		"POST /api/v1/users":                      a.createUser,
		"POST /api/v1/users/{user_id}/deactivate": a.changeUser,
		"PUT /api/v1/users/{user_id}":             a.changeUser,
		"DELETE /api/v1/users/{user_id}":          a.changeUser,
	}
	a.catalogRoutes(routes)
	for route, h := range routes {
		mux.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				if r.Header.Get("Origin") != a.origin || checkCSRF(r) != nil {
					writeProblem(w, csrfInvalid)
					return
				}
			}
			if err := h(w, r); err != nil {
				writeProblem(w, err)
			}
		})
	}
}
func writeProblem(w http.ResponseWriter, err error) {
	id := rand.Text()
	var p *problem
	switch {
	case errors.As(err, &p):
	case errors.Is(err, accounts.ErrInvalid):
		p = invalid
	case errors.Is(err, accounts.ErrTaken):
		p = &problem{409, "USERNAME_TAKEN", err.Error()}
	case errors.Is(err, accounts.ErrLast):
		p = &problem{409, "LAST_ACTIVE_MANAGER", err.Error()}
	case errors.Is(err, accounts.ErrInvalidRecovery):
		p = &problem{401, "INVALID_RECOVERY_PIN", err.Error()}
	case errors.Is(err, accounts.ErrPINLocked):
		p = &problem{429, "PIN_LOCKED", err.Error()}
	default:
		log.Printf("ERROR request_id=%s err=%v", id, err)
		p = &problem{500, "INTERNAL_ERROR", "Operasi tidak dapat diselesaikan."}
	}
	w.Header().Set("X-Request-Id", id)
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(p.status)
	body := map[string]any{"type": "about:blank", "title": http.StatusText(p.status), "status": p.status, "code": p.code, "detail": p.detail, "request_id": id}
	var conflict *revisionConflict
	var saleErr *saleConflict
	if errors.As(err, &saleErr) {
		body["context"] = saleErr.context
	}
	if errors.As(err, &conflict) {
		body["context"] = map[string]string{"current_stock_revision": conflict.revision, "current_quantity": conflict.quantity}
	}
	json.NewEncoder(w).Encode(body)
}
func decode(w http.ResponseWriter, r *http.Request, out any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(out); err != nil {
		return bad
	}
	if dec.Decode(new(any)) != io.EOF {
		return bad
	}
	return nil
}
func respond(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(body)
}
