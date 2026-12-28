package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrEmailExists        = errors.New("email already registered")
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrSessionNotFound    = errors.New("session not found")
	ErrSessionRevoked     = errors.New("session revoked")
	ErrSessionExpired     = errors.New("session expired")
	ErrUserInactive       = errors.New("user account is inactive")
)

// Repository defines persistence operations required by the authentication service.
type Repository interface {
	CreateUser(ctx context.Context, user User) error
	GetUserByEmail(ctx context.Context, normalizedEmail string) (User, error)
	GetUserByID(ctx context.Context, userID uuid.UUID) (User, error)
	CreateSession(ctx context.Context, session AuthSession) error
	RotateSession(ctx context.Context, oldTokenHash string, newSession AuthSession, now time.Time) (AuthSession, error)
	RevokeSessionByTokenHash(ctx context.Context, tokenHash string, now time.Time) error
}
