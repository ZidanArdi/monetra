package service

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ZidanArdi/monetra/services/api/internal/auth/domain"
	"github.com/ZidanArdi/monetra/services/api/internal/auth/security"
)

type memoryRepo struct {
	mu       sync.Mutex
	users    map[uuid.UUID]domain.User
	byEmail  map[string]uuid.UUID
	sessions map[string]domain.AuthSession
}

func newMemoryRepo() *memoryRepo {
	return &memoryRepo{
		users:    make(map[uuid.UUID]domain.User),
		byEmail:  make(map[string]uuid.UUID),
		sessions: make(map[string]domain.AuthSession),
	}
}

func (m *memoryRepo) CreateUser(_ context.Context, user domain.User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.byEmail[user.Email]; exists {
		return domain.ErrEmailExists
	}
	m.users[user.ID] = user
	m.byEmail[user.Email] = user.ID
	return nil
}

func (m *memoryRepo) GetUserByEmail(_ context.Context, email string) (domain.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id, ok := m.byEmail[email]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return m.users[id], nil
}

func (m *memoryRepo) GetUserByID(_ context.Context, id uuid.UUID) (domain.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}

func (m *memoryRepo) CreateSession(_ context.Context, s domain.AuthSession) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[s.RefreshTokenHash] = s
	return nil
}

func (m *memoryRepo) RotateSession(_ context.Context, oldHash string, next domain.AuthSession, now time.Time) (domain.AuthSession, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	existing, ok := m.sessions[oldHash]
	if !ok {
		return domain.AuthSession{}, domain.ErrSessionNotFound
	}
	if existing.RevokedAt != nil {
		return domain.AuthSession{}, domain.ErrSessionRevoked
	}
	if !existing.ExpiresAt.After(now) {
		return domain.AuthSession{}, domain.ErrSessionExpired
	}
	revoked := now
	existing.RevokedAt = &revoked
	m.sessions[oldHash] = existing

	next.UserID = existing.UserID
	m.sessions[next.RefreshTokenHash] = next
	return next, nil
}

func (m *memoryRepo) RevokeSessionByTokenHash(_ context.Context, tokenHash string, now time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	existing, ok := m.sessions[tokenHash]
	if !ok || existing.RevokedAt != nil {
		return domain.ErrSessionNotFound
	}
	revoked := now
	existing.RevokedAt = &revoked
	m.sessions[tokenHash] = existing
	return nil
}

func newTestService(t *testing.T) (*Service, *memoryRepo) {
	t.Helper()
	jwtMgr, err := security.NewJWTManager("test-jwt-secret-key-at-least-32-chars", 15*time.Minute)
	if err != nil {
		t.Fatalf("NewJWTManager failed: %v", err)
	}
	repo := newMemoryRepo()
	return New(repo, jwtMgr, 24*time.Hour), repo
}

func TestRegisterLoginRefreshLogoutLifecycle(t *testing.T) {
	svc, repo := newTestService(t)
	ctx := context.Background()

	// Register with mixed-case email -> normalized
	user, err := svc.Register(ctx, RegisterInput{
		Email:    "  User@Monetra.dev ",
		Password: "StrongPassword123",
		FullName: "Monetra User",
	})
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	if user.Email != "user@monetra.dev" {
		t.Fatalf("expected normalized email, got %q", user.Email)
	}

	// Duplicate email rejected
	if _, err := svc.Register(ctx, RegisterInput{
		Email:    "user@monetra.dev",
		Password: "StrongPassword123",
		FullName: "Duplicate",
	}); !errors.Is(err, domain.ErrEmailExists) {
		t.Fatalf("expected ErrEmailExists, got %v", err)
	}

	// Wrong password fails generically
	if _, err := svc.Login(ctx, LoginInput{
		Email:    "user@monetra.dev",
		Password: "WrongPassword",
	}); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}

	// Valid login
	res, err := svc.Login(ctx, LoginInput{
		Email:    "USER@MONETRA.DEV",
		Password: "StrongPassword123",
	})
	if err != nil {
		t.Fatalf("Login failed: %v", err)
	}
	if res.Tokens.AccessToken == "" || res.Tokens.RefreshToken == "" {
		t.Fatal("expected non-empty access and refresh tokens")
	}

	// Verify stored session contains hash, NOT plaintext refresh token
	if _, rawStored := repo.sessions[res.Tokens.RefreshToken]; rawStored {
		t.Fatal("plaintext refresh token must never be stored")
	}

	// Refresh rotates token
	rotated, err := svc.Refresh(ctx, res.Tokens.RefreshToken)
	if err != nil {
		t.Fatalf("Refresh failed: %v", err)
	}
	if rotated.RefreshToken == res.Tokens.RefreshToken {
		t.Fatal("expected rotated refresh token to differ")
	}

	// Reuse of old refresh token must fail
	if _, err := svc.Refresh(ctx, res.Tokens.RefreshToken); !errors.Is(err, domain.ErrSessionRevoked) {
		t.Fatalf("expected ErrSessionRevoked on reuse, got %v", err)
	}

	// Logout revokes current refresh token
	if err := svc.Logout(ctx, rotated.RefreshToken); err != nil {
		t.Fatalf("Logout failed: %v", err)
	}

	// Refresh after logout fails
	if _, err := svc.Refresh(ctx, rotated.RefreshToken); !errors.Is(err, domain.ErrSessionRevoked) {
		t.Fatalf("expected ErrSessionRevoked after logout, got %v", err)
	}

	// GetProfile succeeds for active user
	profile, err := svc.GetProfile(ctx, user.ID)
	if err != nil || profile.ID != user.ID {
		t.Fatalf("GetProfile failed: profile=%v err=%v", profile, err)
	}
}

func TestRegistrationValidationAndLoginSecurity(t *testing.T) {
	svc, repo := newTestService(t)
	ctx := context.Background()

	// Invalid registration inputs
	invalidRegs := []RegisterInput{
		{Email: "", Password: "StrongPassword123", FullName: "Valid Name"},
		{Email: "not-an-email", Password: "StrongPassword123", FullName: "Valid Name"},
		{Email: "valid@monetra.dev", Password: "short", FullName: "Valid Name"},
		{Email: "valid@monetra.dev", Password: string(make([]byte, 129)), FullName: "Valid Name"},
		{Email: "valid@monetra.dev", Password: "StrongPassword123", FullName: "   "},
		{Email: "valid@monetra.dev", Password: "StrongPassword123", FullName: string(make([]byte, 121))},
	}
	for _, in := range invalidRegs {
		if _, err := svc.Register(ctx, in); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("expected ErrInvalidInput for %+v, got %v", in.Email, err)
		}
	}

	// Register active user and verify Argon2id hash (never plaintext)
	activeUser, err := svc.Register(ctx, RegisterInput{
		Email:    "active@monetra.dev",
		Password: "StrongPassword123",
		FullName: "Active User",
	})
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}
	stored := repo.users[activeUser.ID]
	if stored.PasswordHash == "StrongPassword123" || len(stored.PasswordHash) < 30 || stored.PasswordHash[:10] != "$argon2id$" {
		t.Fatalf("expected argon2id hash in storage, got %q", stored.PasswordHash)
	}

	// Nonexistent user login returns generic ErrInvalidCredentials
	if _, err := svc.Login(ctx, LoginInput{
		Email:    "nobody@monetra.dev",
		Password: "StrongPassword123",
	}); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials for nonexistent user, got %v", err)
	}

	// Inactive user cannot log in or fetch profile
	inactive := stored
	inactive.ID = uuid.New()
	inactive.Email = "inactive@monetra.dev"
	inactive.IsActive = false
	if err := repo.CreateUser(ctx, inactive); err != nil {
		t.Fatalf("CreateUser inactive failed: %v", err)
	}
	if _, err := svc.Login(ctx, LoginInput{
		Email:    "inactive@monetra.dev",
		Password: "StrongPassword123",
	}); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials for inactive user, got %v", err)
	}
	if _, err := svc.GetProfile(ctx, inactive.ID); !errors.Is(err, domain.ErrUserInactive) {
		t.Fatalf("expected ErrUserInactive from GetProfile, got %v", err)
	}
}

func TestRefreshTokenRejectionCases(t *testing.T) {
	svc, repo := newTestService(t)
	ctx := context.Background()

	user, err := svc.Register(ctx, RegisterInput{
		Email:    "refresh@monetra.dev",
		Password: "StrongPassword123",
		FullName: "Refresh User",
	})
	if err != nil {
		t.Fatalf("Register failed: %v", err)
	}

	// Empty and unknown tokens
	for _, raw := range []string{"", "   ", "unknown-token"} {
		if _, err := svc.Refresh(ctx, raw); !errors.Is(err, domain.ErrSessionNotFound) {
			t.Fatalf("expected ErrSessionNotFound for %q, got %v", raw, err)
		}
	}

	// Expired refresh token
	rawExpired, hashExpired, err := security.GenerateRefreshToken()
	if err != nil {
		t.Fatalf("GenerateRefreshToken failed: %v", err)
	}
	if err := repo.CreateSession(ctx, domain.AuthSession{
		ID:               uuid.New(),
		UserID:           user.ID,
		RefreshTokenHash: hashExpired,
		ExpiresAt:        time.Now().UTC().Add(-1 * time.Minute),
		CreatedAt:        time.Now().UTC().Add(-2 * time.Hour),
	}); err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}
	if _, err := svc.Refresh(ctx, rawExpired); !errors.Is(err, domain.ErrSessionExpired) {
		t.Fatalf("expected ErrSessionExpired, got %v", err)
	}

	// Double logout returns ErrSessionNotFound
	if err := svc.Logout(ctx, "unknown-logout-token"); !errors.Is(err, domain.ErrSessionNotFound) {
		t.Fatalf("expected ErrSessionNotFound on unknown logout token, got %v", err)
	}
}

func TestEmailValidationHardening(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	validCases := []struct {
		name     string
		raw      string
		expected string
	}{
		{name: "standard email", raw: "user@example.com", expected: "user@example.com"},
		{name: "leading and trailing whitespace", raw: "  \tuser.one@example.com\n ", expected: "user.one@example.com"},
		{name: "uppercase normalization", raw: "  Alice.Smith+Finance_2026@Sub.Monetra.DEV  ", expected: "alice.smith+finance_2026@sub.monetra.dev"},
		{name: "punycode IDN domain", raw: "user@XN--MNCHEN-3YA.de", expected: "user@xn--mnchen-3ya.de"},
		{name: "punycode IDN TLD", raw: "user@example.xn--p1ai", expected: "user@example.xn--p1ai"},
		{name: "hyphenated domain label", raw: "ops@my-service-01.monetra.io", expected: "ops@my-service-01.monetra.io"},
	}

	for _, tc := range validCases {
		got, err := svc.Register(ctx, RegisterInput{
			Email:    tc.raw,
			Password: "StrongPassword123",
			FullName: "Valid User",
		})
		if err != nil {
			t.Fatalf("expected %s (%q) to succeed, got error: %v", tc.name, tc.raw, err)
		}
		if got.Email != tc.expected {
			t.Fatalf("expected normalized email %q for %s, got %q", tc.expected, tc.name, got.Email)
		}
	}

	longLocal65 := strings.Repeat("a", 65)
	label63 := strings.Repeat("a", 63)
	label64 := strings.Repeat("a", 64)
	domainOver253 := label63 + "." + label63 + "." + label63 + "." + label63 + ".com"
	totalOver254 := strings.Repeat("a", 64) + "@" + label63 + "." + label63 + "." + strings.Repeat("b", 59) + ".com" // 255 bytes

	invalidCases := []struct {
		name string
		raw  string
	}{
		{name: "display name with angle brackets", raw: "Alice Smith <alice@example.com>"},
		{name: "bare angle brackets", raw: "<alice@example.com>"},
		{name: "quoted display name", raw: `"Alice" <alice@example.com>`},
		{name: "comma-separated multiple addresses", raw: "a@example.com, b@example.com"},
		{name: "semicolon-separated multiple addresses", raw: "a@example.com;b@example.com"},
		{name: "multiple at signs", raw: "a@b@example.com"},
		{name: "missing local part", raw: "@example.com"},
		{name: "missing domain after at", raw: "user@"},
		{name: "missing at and domain", raw: "userexample.com"},
		{name: "leading hyphen in domain label", raw: "user@-example.com"},
		{name: "trailing hyphen in domain label", raw: "user@example-.com"},
		{name: "underscore in domain label", raw: "user@ex_ample.com"},
		{name: "domain label over 63 chars", raw: "user@" + label64 + ".com"},
		{name: "domain over 253 chars", raw: "u@" + domainOver253},
		{name: "empty punycode label", raw: "user@xn--.com"},
		{name: "short punycode TLD", raw: "user@example.xn--a"},
		{name: "consecutive dots in local part", raw: "user..name@example.com"},
		{name: "consecutive dots in domain", raw: "user@example..com"},
		{name: "leading dot in local part", raw: ".user@example.com"},
		{name: "trailing dot in local part", raw: "user.@example.com"},
		{name: "leading dot in domain", raw: "user@.example.com"},
		{name: "trailing dot in domain", raw: "user@example.com."},
		{name: "internal space in local part", raw: "user name@example.com"},
		{name: "internal space in domain", raw: "user@exam ple.com"},
		{name: "internal tab in local part", raw: "user\tname@example.com"},
		{name: "quoted local part", raw: `"user.name"@example.com`},
		{name: "single-label domain localhost", raw: "user@localhost"},
		{name: "single-char TLD", raw: "user@example.c"},
		{name: "numeric TLD / IPv4 address", raw: "user@127.0.0.1"},
		{name: "bracketed IP literal", raw: "user@[127.0.0.1]"},
		{name: "domain with port", raw: "user@example.com:8080"},
		{name: "local part over 64 chars", raw: longLocal65 + "@example.com"},
		{name: "total email over 254 chars", raw: totalOver254},
		{name: "non-ASCII UTF-8 local part", raw: "üser@example.com"},
		{name: "non-ASCII UTF-8 domain", raw: "user@münchen.de"},
		{name: "unicode Turkish dotted I U+0130", raw: "user\u0130@example.com"},
		{name: "unicode Kelvin sign U+212A", raw: "user\u212A@example.com"},
		{name: "leading NBSP U+00A0 whitespace", raw: "\u00A0user@example.com"},
		{name: "trailing ideographic space U+3000", raw: "user@example.com\u3000"},
		{name: "leading em space U+2003", raw: "\u2003user@example.com"},
	}

	for _, tc := range invalidCases {
		if _, err := svc.Register(ctx, RegisterInput{
			Email:    tc.raw,
			Password: "StrongPassword123",
			FullName: "Test User",
		}); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("expected ErrInvalidInput for %s (%q), got %v", tc.name, tc.raw, err)
		}
	}

	// Ensure Unicode characters that case-fold to ASCII under Unicode rules (U+0130, U+212A)
	// or outer Unicode whitespace cannot authenticate against existing ASCII accounts.
	for _, asciiEmail := range []string{"useri@example.com", "userk@example.com"} {
		if _, err := svc.Register(ctx, RegisterInput{
			Email:    asciiEmail,
			Password: "StrongPassword123",
			FullName: "ASCII Account",
		}); err != nil {
			t.Fatalf("Register %q failed: %v", asciiEmail, err)
		}
	}
	for _, unicodeAttempt := range []string{
		"user\u0130@example.com",
		"user\u212A@example.com",
		"\u00A0user@example.com",
		"user@example.com\u3000",
	} {
		if _, err := svc.Login(ctx, LoginInput{
			Email:    unicodeAttempt,
			Password: "StrongPassword123",
		}); !errors.Is(err, domain.ErrInvalidCredentials) {
			t.Fatalf("expected ErrInvalidCredentials for non-ASCII login %q, got %v", unicodeAttempt, err)
		}
	}
}
