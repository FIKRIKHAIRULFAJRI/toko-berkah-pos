package accounts

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInitialized = errors.New("bootstrap ditolak: akun sudah ada")
	ErrInvalid     = errors.New("nama pengguna, nama tampilan, peran, atau kata sandi tidak valid")
	ErrTaken       = errors.New("nama pengguna sudah digunakan")
	ErrLast        = errors.New("Pengelola aktif terakhir tidak dapat dinonaktifkan")
)

type User struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	Role        string    `json:"role"`
	Active      bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
}

const Columns = `id::text, username, display_name, role, is_active, created_at`

func ReadUser(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Username, &u.DisplayName, &u.Role, &u.Active, &u.CreatedAt)
	u.CreatedAt = u.CreatedAt.UTC()
	return u, err
}

type Input struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Role        string `json:"role"`
	Password    string `json:"password"`
}

func (i Input) Hash() ([]byte, error) {
	validText := func(s string, max int) bool {
		s = strings.TrimSpace(s)
		return s != "" && !strings.ContainsRune(s, 0) && utf8.RuneCountInString(s) <= max
	}
	if !validText(i.Username, 80) || !validText(i.DisplayName, 120) || (i.Role != "MANAGER" && i.Role != "CASHIER") || len(i.Password) == 0 || len(i.Password) > 72 {
		return nil, ErrInvalid
	}
	return bcrypt.GenerateFromPassword([]byte(i.Password), bcrypt.DefaultCost)
}

// Shared transaction lock for every account administration operation.
func Lock(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(742308101)`)
	return err
}

func Create(ctx context.Context, tx pgx.Tx, actor string, i Input, hash []byte) (User, error) {
	u, err := ReadUser(tx.QueryRow(ctx, `INSERT INTO pos.app_users(username,display_name,role,password_hash) VALUES($1,$2,$3,$4) RETURNING `+Columns, strings.TrimSpace(i.Username), strings.TrimSpace(i.DisplayName), i.Role, string(hash)))
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.ConstraintName == "app_users_username_key_uq" {
		return User{}, ErrTaken
	}
	if err != nil {
		return User{}, err
	}
	action := "CREATE"
	if actor == "" {
		actor = u.ID
		action = "BOOTSTRAP"
	}
	_, err = tx.Exec(ctx, `INSERT INTO pos.account_events(action,actor_id,target_user_id) VALUES($1,$2,$3)`, action, actor, u.ID)
	return u, err
}

func Bootstrap(ctx context.Context, pool *pgxpool.Pool, i Input) error {
	i.Role = "MANAGER"
	hash, err := i.Hash()
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := Lock(ctx, tx); err != nil {
			return err
		}
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM pos.app_users)`).Scan(&exists); err != nil {
			return err
		}
		if exists {
			return ErrInitialized
		}
		_, err := Create(ctx, tx, "", i, hash)
		return err
	})
}

func Deactivate(ctx context.Context, tx pgx.Tx, actor, target string) error {
	var role string
	var active bool
	err := tx.QueryRow(ctx, `SELECT role,is_active FROM pos.app_users WHERE id=$1 FOR UPDATE`, target).Scan(&role, &active)
	if err != nil || !active {
		return err
	}
	if role == "MANAGER" {
		var other bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM pos.app_users WHERE role='MANAGER' AND is_active AND id<>$1)`, target).Scan(&other); err != nil {
			return err
		}
		if !other {
			return ErrLast
		}
	}
	if _, err = tx.Exec(ctx, `UPDATE pos.app_users SET is_active=false,updated_at=clock_timestamp() WHERE id=$1`, target); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `UPDATE pos.user_sessions SET revoked_at=clock_timestamp() WHERE user_id=$1 AND revoked_at IS NULL`, target); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO pos.account_events(action,actor_id,target_user_id) VALUES('DEACTIVATE',$1,$2)`, actor, target)
	return err
}
