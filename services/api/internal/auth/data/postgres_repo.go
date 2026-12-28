package data

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ZidanArdi/monetra/services/api/internal/auth/domain"
)

// PostgresRepository implements domain.Repository using pgxpool.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

// NewPostgresRepository creates a PostgresRepository backed by the given pool.
func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) CreateUser(ctx context.Context, user domain.User) error {
	const q = `
		INSERT INTO users (id, email, password_hash, full_name, is_active, email_verified_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.pool.Exec(ctx, q,
		user.ID,
		user.Email,
		user.PasswordHash,
		user.FullName,
		user.IsActive,
		user.EmailVerifiedAt,
		user.CreatedAt.UTC(),
		user.UpdatedAt.UTC(),
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrEmailExists
		}
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

func (r *PostgresRepository) GetUserByEmail(ctx context.Context, normalizedEmail string) (domain.User, error) {
	const q = `
		SELECT id, email, password_hash, full_name, is_active, email_verified_at, created_at, updated_at
		FROM users
		WHERE email = $1
	`
	var u domain.User
	err := r.pool.QueryRow(ctx, q, normalizedEmail).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.FullName, &u.IsActive, &u.EmailVerifiedAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrUserNotFound
		}
		return domain.User{}, fmt.Errorf("get user by email: %w", err)
	}
	return u, nil
}

func (r *PostgresRepository) GetUserByID(ctx context.Context, userID uuid.UUID) (domain.User, error) {
	const q = `
		SELECT id, email, password_hash, full_name, is_active, email_verified_at, created_at, updated_at
		FROM users
		WHERE id = $1
	`
	var u domain.User
	err := r.pool.QueryRow(ctx, q, userID).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.FullName, &u.IsActive, &u.EmailVerifiedAt, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.User{}, domain.ErrUserNotFound
		}
		return domain.User{}, fmt.Errorf("get user by id: %w", err)
	}
	return u, nil
}

func (r *PostgresRepository) CreateSession(ctx context.Context, session domain.AuthSession) error {
	const q = `
		INSERT INTO auth_sessions (id, user_id, refresh_token_hash, expires_at, revoked_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	_, err := r.pool.Exec(ctx, q,
		session.ID,
		session.UserID,
		session.RefreshTokenHash,
		session.ExpiresAt.UTC(),
		session.RevokedAt,
		session.CreatedAt.UTC(),
	)
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	return nil
}

// RotateSession atomically validates the existing session, revokes it, and inserts the rotated session.
func (r *PostgresRepository) RotateSession(
	ctx context.Context,
	oldTokenHash string,
	newSession domain.AuthSession,
	now time.Time,
) (domain.AuthSession, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return domain.AuthSession{}, fmt.Errorf("begin rotate tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const selectQ = `
		SELECT id, user_id, refresh_token_hash, expires_at, revoked_at, created_at
		FROM auth_sessions
		WHERE refresh_token_hash = $1
		FOR UPDATE
	`
	var existing domain.AuthSession
	err = tx.QueryRow(ctx, selectQ, oldTokenHash).Scan(
		&existing.ID, &existing.UserID, &existing.RefreshTokenHash, &existing.ExpiresAt, &existing.RevokedAt, &existing.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.AuthSession{}, domain.ErrSessionNotFound
		}
		return domain.AuthSession{}, fmt.Errorf("select session: %w", err)
	}

	if existing.RevokedAt != nil {
		return domain.AuthSession{}, domain.ErrSessionRevoked
	}
	if !existing.ExpiresAt.After(now.UTC()) {
		return domain.AuthSession{}, domain.ErrSessionExpired
	}

	const revokeQ = `UPDATE auth_sessions SET revoked_at = $1 WHERE id = $2`
	if _, err := tx.Exec(ctx, revokeQ, now.UTC(), existing.ID); err != nil {
		return domain.AuthSession{}, fmt.Errorf("revoke session: %w", err)
	}

	newSession.UserID = existing.UserID
	const insertQ = `
		INSERT INTO auth_sessions (id, user_id, refresh_token_hash, expires_at, revoked_at, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`
	if _, err := tx.Exec(ctx, insertQ,
		newSession.ID,
		newSession.UserID,
		newSession.RefreshTokenHash,
		newSession.ExpiresAt.UTC(),
		newSession.RevokedAt,
		newSession.CreatedAt.UTC(),
	); err != nil {
		return domain.AuthSession{}, fmt.Errorf("insert rotated session: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return domain.AuthSession{}, fmt.Errorf("commit rotate tx: %w", err)
	}
	return newSession, nil
}

func (r *PostgresRepository) RevokeSessionByTokenHash(ctx context.Context, tokenHash string, now time.Time) error {
	const q = `
		UPDATE auth_sessions
		SET revoked_at = $1
		WHERE refresh_token_hash = $2 AND revoked_at IS NULL
	`
	tag, err := r.pool.Exec(ctx, q, now.UTC(), tokenHash)
	if err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrSessionNotFound
	}
	return nil
}
