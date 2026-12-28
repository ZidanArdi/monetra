package data

import (
	"context"
	"errors"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ZidanArdi/monetra/services/api/internal/auth/domain"
	"github.com/ZidanArdi/monetra/services/api/internal/auth/security"
	"github.com/ZidanArdi/monetra/services/api/internal/auth/service"
	"github.com/ZidanArdi/monetra/services/api/internal/platform/database"
	"github.com/ZidanArdi/monetra/services/api/migrations"
)

func openVerifiedTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("MONETRA_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("skipping PostgreSQL integration test: MONETRA_TEST_DATABASE_URL not set")
	}
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("invalid MONETRA_TEST_DATABASE_URL: %v", err)
	}
	if strings.TrimPrefix(parsed.Path, "/") != "monetra_test" {
		t.Fatalf("safety abort: MONETRA_TEST_DATABASE_URL must target monetra_test, got %q", strings.TrimPrefix(parsed.Path, "/"))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	pool, err := database.NewPostgresPool(ctx, database.PoolConfig{
		DatabaseURL:    dsn,
		MaxConns:       8,
		MinConns:       2,
		ConnectTimeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewPostgresPool failed: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := migrations.RunUp(ctx, pool); err != nil {
		t.Fatalf("RunUp failed: %v", err)
	}
	return pool
}

func TestPostgresMigrationsAndRepositoryIntegration(t *testing.T) {
	pool := openVerifiedTestPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	repo := NewPostgresRepository(pool)
	now := time.Now().UTC()
	u := domain.User{
		ID:           uuid.New(),
		Email:        "integration-" + uuid.NewString() + "@monetra.test",
		PasswordHash: "$argon2id$v=19$m=65536,t=3,p=2$salt$hash",
		FullName:     "Integration User",
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, u.ID)
	})

	if err := repo.CreateUser(ctx, u); err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}
	if err := repo.CreateUser(ctx, u); !errors.Is(err, domain.ErrEmailExists) {
		t.Fatalf("expected ErrEmailExists, got %v", err)
	}

	if err := migrations.RunDown(ctx, pool); err != nil {
		t.Fatalf("RunDown failed: %v", err)
	}
	if err := migrations.RunUp(ctx, pool); err != nil {
		t.Fatalf("re-apply RunUp failed: %v", err)
	}
}

func TestPostgresAuthLifecycleAndConcurrentRefreshIntegration(t *testing.T) {
	pool := openVerifiedTestPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	repo := NewPostgresRepository(pool)
	jwtMgr, err := security.NewJWTManager("integration-jwt-secret-min-32-chars!!", 15*time.Minute)
	if err != nil {
		t.Fatalf("NewJWTManager failed: %v", err)
	}
	svc := service.New(repo, jwtMgr, 24*time.Hour)

	email := "Concurrent-" + uuid.NewString() + "@Monetra.Test"
	user, err := svc.Register(ctx, service.RegisterInput{
		Email:    "  " + email + " ",
		Password: "StrongPassword123!",
		FullName: "Concurrent Test User",
	})
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, user.ID)
	})

	// Verify normalized email & Argon2id persistence in PostgreSQL
	persisted, err := repo.GetUserByEmail(ctx, service.NormalizeEmail(email))
	if err != nil {
		t.Fatalf("GetUserByEmail failed: %v", err)
	}
	if !strings.HasPrefix(persisted.PasswordHash, "$argon2id$") {
		t.Fatalf("expected argon2id hash in DB, got %q", persisted.PasswordHash)
	}
	byID, err := repo.GetUserByID(ctx, user.ID)
	if err != nil || byID.ID != user.ID {
		t.Fatalf("GetUserByID failed: %v", err)
	}
	if _, err := repo.GetUserByID(ctx, uuid.New()); !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got %v", err)
	}

	// Login and confirm hashed refresh token is persisted (not raw)
	loginRes, err := svc.Login(ctx, service.LoginInput{
		Email:    email,
		Password: "StrongPassword123!",
	})
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	origHash := security.HashRefreshToken(loginRes.Tokens.RefreshToken)
	var dbStoredHash string
	if err := pool.QueryRow(ctx, `SELECT refresh_token_hash FROM auth_sessions WHERE user_id = $1`, user.ID).Scan(&dbStoredHash); err != nil {
		t.Fatalf("query auth_sessions failed: %v", err)
	}
	if dbStoredHash != origHash || dbStoredHash == loginRes.Tokens.RefreshToken {
		t.Fatalf("expected SHA-256 hash stored in auth_sessions, got %q", dbStoredHash)
	}

	// Concurrent refresh race test: 2 goroutines race with the same refresh token
	start := make(chan struct{})
	var wg sync.WaitGroup
	type refreshAttempt struct {
		tokens domain.TokenPair
		err    error
	}
	results := make([]refreshAttempt, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			toks, err := svc.Refresh(ctx, loginRes.Tokens.RefreshToken)
			results[idx] = refreshAttempt{tokens: toks, err: err}
		}(i)
	}
	close(start)
	wg.Wait()

	var winner domain.TokenPair
	successCount := 0
	revokedCount := 0
	for _, r := range results {
		switch {
		case r.err == nil:
			successCount++
			winner = r.tokens
		case errors.Is(r.err, domain.ErrSessionRevoked):
			revokedCount++
		default:
			t.Fatalf("unexpected concurrent refresh error: %v", r.err)
		}
	}
	if successCount != 1 || revokedCount != 1 {
		t.Fatalf("expected exactly 1 success and 1 ErrSessionRevoked, got success=%d revoked=%d", successCount, revokedCount)
	}

	// Verify DB state: original revoked, exactly 1 active replacement session
	var origRevoked bool
	if err := pool.QueryRow(ctx, `SELECT revoked_at IS NOT NULL FROM auth_sessions WHERE refresh_token_hash = $1`, origHash).Scan(&origRevoked); err != nil {
		t.Fatalf("query original session failed: %v", err)
	}
	if !origRevoked {
		t.Fatal("expected original session to be revoked in PostgreSQL")
	}

	var totalSessions, activeSessions int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*), COUNT(*) FILTER (WHERE revoked_at IS NULL) FROM auth_sessions WHERE user_id = $1`, user.ID).Scan(&totalSessions, &activeSessions); err != nil {
		t.Fatalf("count auth_sessions failed: %v", err)
	}
	if totalSessions != 2 || activeSessions != 1 {
		t.Fatalf("expected total=2 active=1 sessions, got total=%d active=%d", totalSessions, activeSessions)
	}

	var activeHash string
	if err := pool.QueryRow(ctx, `SELECT refresh_token_hash FROM auth_sessions WHERE user_id = $1 AND revoked_at IS NULL`, user.ID).Scan(&activeHash); err != nil {
		t.Fatalf("query active session failed: %v", err)
	}
	if activeHash != security.HashRefreshToken(winner.RefreshToken) {
		t.Fatal("active session hash does not match winning refresh token")
	}

	// Replay of original token must still be rejected
	if _, err := svc.Refresh(ctx, loginRes.Tokens.RefreshToken); !errors.Is(err, domain.ErrSessionRevoked) {
		t.Fatalf("expected ErrSessionRevoked on replay, got %v", err)
	}

	// Expired session in PostgreSQL is rejected
	expRaw, expHash, err := security.GenerateRefreshToken()
	if err != nil {
		t.Fatalf("GenerateRefreshToken failed: %v", err)
	}
	if err := repo.CreateSession(ctx, domain.AuthSession{
		ID:               uuid.New(),
		UserID:           user.ID,
		RefreshTokenHash: expHash,
		ExpiresAt:        time.Now().UTC().Add(-1 * time.Minute),
		CreatedAt:        time.Now().UTC().Add(-1 * time.Hour),
	}); err != nil {
		t.Fatalf("CreateSession expired failed: %v", err)
	}
	if _, err := svc.Refresh(ctx, expRaw); !errors.Is(err, domain.ErrSessionExpired) {
		t.Fatalf("expected ErrSessionExpired, got %v", err)
	}

	// Logout revokes winning session; subsequent logout & refresh fail
	if err := svc.Logout(ctx, winner.RefreshToken); err != nil {
		t.Fatalf("Logout failed: %v", err)
	}
	if err := svc.Logout(ctx, winner.RefreshToken); !errors.Is(err, domain.ErrSessionNotFound) {
		t.Fatalf("expected ErrSessionNotFound on duplicate logout, got %v", err)
	}
	if _, err := svc.Refresh(ctx, winner.RefreshToken); !errors.Is(err, domain.ErrSessionRevoked) {
		t.Fatalf("expected ErrSessionRevoked after logout, got %v", err)
	}
}
