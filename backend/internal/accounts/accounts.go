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
	ErrInitialized     = errors.New("bootstrap ditolak: akun sudah ada")
	ErrInvalid         = errors.New("nama pengguna, nama tampilan, peran, kata sandi, atau PIN pemulihan tidak valid")
	ErrTaken           = errors.New("nama pengguna sudah digunakan")
	ErrLast            = errors.New("Minimal satu akun Pengelola harus tetap aktif")
	ErrInvalidRecovery = errors.New("Nama pengguna atau PIN pemulihan salah, atau PIN belum diatur.")
	ErrPINLocked       = errors.New("Terlalu banyak percobaan PIN salah. Coba lagi dalam 15 menit atau hubungi Pengelola.")
)

// Dummy bcrypt hash used to equalize response timing when an account or PIN does not exist.
var dummyPINHash, _ = bcrypt.GenerateFromPassword([]byte("000000"), bcrypt.DefaultCost)

type User struct {
	ID             string    `json:"id"`
	Username       string    `json:"username"`
	DisplayName    string    `json:"display_name"`
	Role           string    `json:"role"`
	Active         bool      `json:"is_active"`
	HasRecoveryPIN bool      `json:"has_recovery_pin"`
	CreatedAt      time.Time `json:"created_at"`
}

const Columns = `id::text, username, display_name, role, is_active, (recovery_pin_hash IS NOT NULL), created_at`

func ReadUser(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Username, &u.DisplayName, &u.Role, &u.Active, &u.HasRecoveryPIN, &u.CreatedAt)
	u.CreatedAt = u.CreatedAt.UTC()
	return u, err
}

type Input struct {
	Username    string  `json:"username"`
	DisplayName string  `json:"display_name"`
	Role        string  `json:"role"`
	Password    string  `json:"password"`
	RecoveryPIN string  `json:"recovery_pin"`
	pinHash     *string `json:"-"`
	pinHashed   bool    `json:"-"`
}

func validProfile(username, displayName, role string) bool {
	validText := func(s string, max int) bool {
		s = strings.TrimSpace(s)
		return s != "" && !strings.ContainsRune(s, 0) && utf8.RuneCountInString(s) <= max
	}
	return validText(username, 80) && validText(displayName, 120) && (role == "MANAGER" || role == "CASHIER")
}

func ValidPIN(pin string) bool {
	if len(pin) != 6 {
		return false
	}
	for i := 0; i < len(pin); i++ {
		if pin[i] < '0' || pin[i] > '9' {
			return false
		}
	}
	return true
}

func ValidPassword(password string) bool {
	return len(password) >= 8 && len(password) <= 72 && strings.TrimSpace(password) != ""
}

func (i Input) Hash() ([]byte, error) {
	if !validProfile(i.Username, i.DisplayName, i.Role) || !ValidPassword(i.Password) {
		return nil, ErrInvalid
	}
	if i.RecoveryPIN != "" && !ValidPIN(i.RecoveryPIN) {
		return nil, ErrInvalid
	}
	return bcrypt.GenerateFromPassword([]byte(i.Password), bcrypt.DefaultCost)
}

func (i Input) HashPIN() (*string, error) {
	if i.RecoveryPIN == "" {
		return nil, nil
	}
	if !ValidPIN(i.RecoveryPIN) {
		return nil, ErrInvalid
	}
	h, err := bcrypt.GenerateFromPassword([]byte(i.RecoveryPIN), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	s := string(h)
	return &s, nil
}

// Shared transaction lock for every account administration operation.
func Lock(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(742308101)`)
	return err
}

func (i *Input) PreparePIN() error {
	h, err := i.HashPIN()
	if err != nil {
		return err
	}
	i.pinHash = h
	i.pinHashed = true
	return nil
}

func Create(ctx context.Context, tx pgx.Tx, actor string, i Input, hash []byte) (User, error) {
	pinHash := i.pinHash
	if !i.pinHashed {
		var err error
		pinHash, err = i.HashPIN()
		if err != nil {
			return User{}, err
		}
	}
	u, err := ReadUser(tx.QueryRow(ctx, `INSERT INTO pos.app_users(username,display_name,role,password_hash,recovery_pin_hash) VALUES($1,$2,$3,$4,$5) RETURNING `+Columns,
		strings.TrimSpace(i.Username), strings.TrimSpace(i.DisplayName), i.Role, string(hash), pinHash))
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

type Profile struct {
	Username     string  `json:"username"`
	DisplayName  string  `json:"display_name"`
	Role         string  `json:"role"`
	Active       *bool   `json:"is_active"`
	Password     string  `json:"password"`
	RecoveryPIN  string  `json:"recovery_pin"`
	passwordHash *string `json:"-"`
	pinHash      *string `json:"-"`
	precomputed  bool    `json:"-"`
}

// PrepareHashes validates and hashes optional Password and RecoveryPIN before entering a DB transaction.
func (p *Profile) PrepareHashes() error {
	if p.Active == nil || !validProfile(p.Username, p.DisplayName, p.Role) {
		return ErrInvalid
	}
	if p.Password != "" {
		if !ValidPassword(p.Password) {
			return ErrInvalid
		}
		h, err := bcrypt.GenerateFromPassword([]byte(p.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		s := string(h)
		p.passwordHash = &s
	}
	if p.RecoveryPIN != "" {
		if !ValidPIN(p.RecoveryPIN) {
			return ErrInvalid
		}
		h, err := bcrypt.GenerateFromPassword([]byte(p.RecoveryPIN), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		s := string(h)
		p.pinHash = &s
	}
	p.precomputed = true
	return nil
}

// Change runs under the administration lock. Deleted identities remain available to historical joins.
// When a manager changes their own password, keepSessionDigest preserves only the caller's active session while revoking others.
func Change(ctx context.Context, tx pgx.Tx, actor, target, action string, profile Profile, keepSessionDigest ...[]byte) error {
	current, err := ReadUser(tx.QueryRow(ctx, `SELECT `+Columns+` FROM pos.app_users WHERE id=$1 AND deleted_at IS NULL FOR UPDATE`, target))
	if err != nil {
		return err
	}
	next := current
	var newPasswordHash *string
	var newPINHash *string
	switch action {
	case "UPDATE":
		if profile.precomputed {
			newPasswordHash = profile.passwordHash
			newPINHash = profile.pinHash
		} else {
			if err := profile.PrepareHashes(); err != nil {
				return err
			}
			newPasswordHash = profile.passwordHash
			newPINHash = profile.pinHash
		}
		next.Username, next.DisplayName = strings.TrimSpace(profile.Username), strings.TrimSpace(profile.DisplayName)
		next.Role, next.Active = profile.Role, *profile.Active
		if next.Active != current.Active {
			if next.Active {
				action = "ACTIVATE"
			} else {
				action = "DEACTIVATE"
			}
		} else if newPasswordHash != nil {
			action = "RESET_PASSWORD"
		}
	case "DEACTIVATE":
		if !current.Active {
			return nil
		}
		next.Active = false
	case "DELETE":
		next.Active = false
	default:
		return ErrInvalid
	}
	if current.Active && current.Role == "MANAGER" && (!next.Active || next.Role != "MANAGER") {
		var other bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT FROM pos.app_users WHERE role='MANAGER' AND is_active AND id<>$1)`, target).Scan(&other); err != nil {
			return err
		}
		if !other {
			return ErrLast
		}
	}
	_, err = tx.Exec(ctx, `UPDATE pos.app_users SET username=$2,display_name=$3,role=$4,is_active=$5,
		password_hash=COALESCE($7, password_hash),
		recovery_pin_hash=COALESCE($8, recovery_pin_hash),
		pin_failed_attempts=CASE WHEN $8 IS NOT NULL THEN 0 ELSE pin_failed_attempts END,
		pin_locked_until=CASE WHEN $8 IS NOT NULL THEN NULL ELSE pin_locked_until END,
		deleted_at=CASE WHEN $6 THEN clock_timestamp() ELSE NULL END,
		updated_at=clock_timestamp() WHERE id=$1`,
		target, next.Username, next.DisplayName, next.Role, next.Active, action == "DELETE", newPasswordHash, newPINHash)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.ConstraintName == "app_users_username_key_uq" {
		return ErrTaken
	}
	if err != nil {
		return err
	}
	if !next.Active || next.Role != current.Role || (newPasswordHash != nil && actor != target) {
		if _, err = tx.Exec(ctx, `UPDATE pos.user_sessions SET revoked_at=clock_timestamp() WHERE user_id=$1 AND revoked_at IS NULL`, target); err != nil {
			return err
		}
	} else if newPasswordHash != nil && actor == target {
		var keep []byte
		if len(keepSessionDigest) > 0 {
			keep = keepSessionDigest[0]
		}
		if len(keep) > 0 {
			if _, err = tx.Exec(ctx, `UPDATE pos.user_sessions SET revoked_at=clock_timestamp() WHERE user_id=$1 AND revoked_at IS NULL AND token_digest<>$2`, target, keep); err != nil {
				return err
			}
		} else {
			if _, err = tx.Exec(ctx, `UPDATE pos.user_sessions SET revoked_at=clock_timestamp() WHERE user_id=$1 AND revoked_at IS NULL`, target); err != nil {
				return err
			}
		}
	}
	_, err = tx.Exec(ctx, `INSERT INTO pos.account_events(action,actor_id,target_user_id) VALUES($1,$2,$3)`, action, actor, target)
	return err
}

// ResetWithPIN verifies a user's recovery PIN and sets a new password.
// Failed PIN attempts are committed even when returning ErrInvalidRecovery so lockout takes effect.
func ResetWithPIN(ctx context.Context, pool *pgxpool.Pool, verifySession func(pgx.Tx) error, username, pin, newPassword string) error {
	trimmed := strings.TrimSpace(username)
	if trimmed == "" || utf8.RuneCountInString(trimmed) > 80 || strings.ContainsRune(trimmed, 0) ||
		!ValidPIN(pin) || !ValidPassword(newPassword) {
		return ErrInvalid
	}
	var outcome error
	txErr := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		if err := verifySession(tx); err != nil {
			return err
		}
		var userID string
		var active bool
		var pinHash *string
		var attempts int16
		var lockedNow, lockExpired bool
		err := tx.QueryRow(ctx, `SELECT id::text, is_active, recovery_pin_hash, pin_failed_attempts,
			(pin_locked_until IS NOT NULL AND pin_locked_until > clock_timestamp()),
			(pin_locked_until IS NOT NULL AND pin_locked_until <= clock_timestamp())
			FROM pos.app_users WHERE username_key=lower($1) AND deleted_at IS NULL FOR UPDATE`, trimmed).
			Scan(&userID, &active, &pinHash, &attempts, &lockedNow, &lockExpired)
		if errors.Is(err, pgx.ErrNoRows) || !active || pinHash == nil {
			_ = bcrypt.CompareHashAndPassword(dummyPINHash, []byte(pin))
			outcome = ErrInvalidRecovery
			return nil
		}
		if err != nil {
			return err
		}
		if lockedNow {
			_ = bcrypt.CompareHashAndPassword(dummyPINHash, []byte(pin))
			outcome = ErrInvalidRecovery
			return nil
		}
		if bcrypt.CompareHashAndPassword([]byte(*pinHash), []byte(pin)) != nil {
			// An expired lock starts a fresh round of 5 attempts.
			if lockExpired {
				attempts = 0
			}
			nextAttempts := attempts + 1
			_, err := tx.Exec(ctx, `UPDATE pos.app_users SET
				pin_failed_attempts = $2::smallint,
				pin_locked_until = CASE WHEN $2::smallint >= 5 THEN clock_timestamp() + interval '15 minutes' ELSE NULL END,
				updated_at = clock_timestamp()
				WHERE id = $1`, userID, nextAttempts)
			if err != nil {
				return err
			}
			if nextAttempts >= 5 {
				outcome = ErrPINLocked
			} else {
				outcome = ErrInvalidRecovery
			}
			return nil
		}
		pwHash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE pos.app_users SET password_hash=$2, pin_failed_attempts=0, pin_locked_until=NULL, updated_at=clock_timestamp() WHERE id=$1`, userID, string(pwHash)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE pos.user_sessions SET revoked_at=clock_timestamp() WHERE user_id=$1 AND revoked_at IS NULL`, userID); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO pos.account_events(action,actor_id,target_user_id) VALUES('RESET_PASSWORD',$1,$1)`, userID)
		return err
	})
	if txErr != nil {
		return txErr
	}
	return outcome
}
