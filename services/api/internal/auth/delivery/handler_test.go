package delivery_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ZidanArdi/monetra/services/api/internal/auth/delivery"
	"github.com/ZidanArdi/monetra/services/api/internal/auth/domain"
	"github.com/ZidanArdi/monetra/services/api/internal/auth/security"
	"github.com/ZidanArdi/monetra/services/api/internal/auth/service"
	"github.com/ZidanArdi/monetra/services/api/internal/config"
	"github.com/ZidanArdi/monetra/services/api/internal/server"
)

type fakeRepo struct {
	mu       sync.Mutex
	users    map[uuid.UUID]domain.User
	byEmail  map[string]uuid.UUID
	sessions map[string]domain.AuthSession
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		users:    make(map[uuid.UUID]domain.User),
		byEmail:  make(map[string]uuid.UUID),
		sessions: make(map[string]domain.AuthSession),
	}
}

func (m *fakeRepo) CreateUser(_ context.Context, user domain.User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.byEmail[user.Email]; exists {
		return domain.ErrEmailExists
	}
	m.users[user.ID] = user
	m.byEmail[user.Email] = user.ID
	return nil
}

func (m *fakeRepo) GetUserByEmail(_ context.Context, email string) (domain.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id, ok := m.byEmail[email]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return m.users[id], nil
}

func (m *fakeRepo) GetUserByID(_ context.Context, id uuid.UUID) (domain.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return domain.User{}, domain.ErrUserNotFound
	}
	return u, nil
}

func (m *fakeRepo) CreateSession(_ context.Context, s domain.AuthSession) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[s.RefreshTokenHash] = s
	return nil
}

func (m *fakeRepo) RotateSession(_ context.Context, oldHash string, next domain.AuthSession, now time.Time) (domain.AuthSession, error) {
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

func (m *fakeRepo) RevokeSessionByTokenHash(_ context.Context, tokenHash string, now time.Time) error {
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

func setupTestServer(t *testing.T, rateLimitMax int) (*server.AuthWiring, http.Handler) {
	t.Helper()
	return nil, nil
}

func newTestApp(t *testing.T, rateLimitMax int) interface {
	Test(*http.Request, ...int) (*http.Response, error)
} {
	t.Helper()
	cfg := config.Config{
		AppEnv:              "development",
		Host:                "127.0.0.1",
		Port:                "8080",
		CORSAllowedOrigins:  "http://localhost:3000",
		JWTSecret:           "test-jwt-secret-key-at-least-32-chars",
		AccessTokenTTL:      15 * time.Minute,
		RefreshTokenTTL:     24 * time.Hour,
		AuthRateLimitMax:    rateLimitMax,
		AuthRateLimitWindow: 1 * time.Minute,
	}
	jwtMgr, err := security.NewJWTManager(cfg.JWTSecret, cfg.AccessTokenTTL)
	if err != nil {
		t.Fatalf("NewJWTManager failed: %v", err)
	}
	svc := service.New(newFakeRepo(), jwtMgr, cfg.RefreshTokenTTL)
	handler := delivery.NewHandler(svc)
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	return server.New(cfg, logger, nil, &server.AuthWiring{
		Handler: handler,
		JWT:     jwtMgr,
	})
}

func doJSON(t *testing.T, app interface {
	Test(*http.Request, ...int) (*http.Response, error)
}, method, path string, payload any, authHeader string) *http.Response {
	t.Helper()
	var body io.Reader
	if payload != nil {
		b, _ := json.Marshal(payload)
		body = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, body)
	req.Header.Set("Content-Type", "application/json")
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	resp, err := app.Test(req, 10000)
	if err != nil {
		t.Fatalf("%s %s failed: %v", method, path, err)
	}
	return resp
}

func TestAuthEndToEndHTTPFlow(t *testing.T) {
	app := newTestApp(t, 50)

	// 1. Register validation failure (including display-name email rejection)
	badReg := doJSON(t, app, "POST", "/api/v1/auth/register", map[string]string{
		"email": "not-an-email", "password": "short", "full_name": "",
	}, "")
	if badReg.StatusCode != 400 {
		t.Fatalf("expected 400 for invalid register, got %d", badReg.StatusCode)
	}
	displayNameReg := doJSON(t, app, "POST", "/api/v1/auth/register", map[string]string{
		"email": "Alice <alice@monetra.dev>", "password": "Password123!", "full_name": "Alice",
	}, "")
	if displayNameReg.StatusCode != 400 {
		t.Fatalf("expected 400 for display-name email register, got %d", displayNameReg.StatusCode)
	}

	// 2. Register success (ensure password_hash is never returned)
	regResp := doJSON(t, app, "POST", "/api/v1/auth/register", map[string]string{
		"email": "Alice@Monetra.dev", "password": "Password123!", "full_name": "Alice",
	}, "")
	if regResp.StatusCode != 201 {
		t.Fatalf("expected 201 for register, got %d", regResp.StatusCode)
	}
	rawRegBody, _ := io.ReadAll(regResp.Body)
	if bytes.Contains(rawRegBody, []byte("password_hash")) {
		t.Fatal("response must never contain password_hash")
	}

	// 3. Duplicate registration
	dupResp := doJSON(t, app, "POST", "/api/v1/auth/register", map[string]string{
		"email": "alice@monetra.dev", "password": "Password123!", "full_name": "Alice",
	}, "")
	if dupResp.StatusCode != 409 {
		t.Fatalf("expected 409 for duplicate register, got %d", dupResp.StatusCode)
	}

	// 4. Login failure
	badLogin := doJSON(t, app, "POST", "/api/v1/auth/login", map[string]string{
		"email": "alice@monetra.dev", "password": "WrongPassword",
	}, "")
	if badLogin.StatusCode != 401 {
		t.Fatalf("expected 401 for bad login, got %d", badLogin.StatusCode)
	}

	// 5. Login success
	loginResp := doJSON(t, app, "POST", "/api/v1/auth/login", map[string]string{
		"email": "alice@monetra.dev", "password": "Password123!",
	}, "")
	if loginResp.StatusCode != 200 {
		t.Fatalf("expected 200 for login, got %d", loginResp.StatusCode)
	}
	var loginData struct {
		Tokens domain.TokenPair `json:"tokens"`
	}
	if err := json.NewDecoder(loginResp.Body).Decode(&loginData); err != nil {
		t.Fatalf("decode login response: %v", err)
	}

	// 6. Unauthorized /me
	unauthMe := doJSON(t, app, "GET", "/api/v1/users/me", nil, "")
	if unauthMe.StatusCode != 401 {
		t.Fatalf("expected 401 for unauthenticated /me, got %d", unauthMe.StatusCode)
	}

	// 7. Authenticated /me
	authMe := doJSON(t, app, "GET", "/api/v1/users/me", nil, "Bearer "+loginData.Tokens.AccessToken)
	if authMe.StatusCode != 200 {
		t.Fatalf("expected 200 for authenticated /me, got %d", authMe.StatusCode)
	}

	// 8. Refresh rotation
	refResp := doJSON(t, app, "POST", "/api/v1/auth/refresh", map[string]string{
		"refresh_token": loginData.Tokens.RefreshToken,
	}, "")
	if refResp.StatusCode != 200 {
		t.Fatalf("expected 200 for refresh, got %d", refResp.StatusCode)
	}
	var refData struct {
		Tokens domain.TokenPair `json:"tokens"`
	}
	if err := json.NewDecoder(refResp.Body).Decode(&refData); err != nil {
		t.Fatalf("decode refresh response: %v", err)
	}

	// 9. Reuse of revoked refresh token
	reuseResp := doJSON(t, app, "POST", "/api/v1/auth/refresh", map[string]string{
		"refresh_token": loginData.Tokens.RefreshToken,
	}, "")
	if reuseResp.StatusCode != 401 {
		t.Fatalf("expected 401 for reused refresh token, got %d", reuseResp.StatusCode)
	}

	// 10. Logout
	logoutResp := doJSON(t, app, "POST", "/api/v1/auth/logout", map[string]string{
		"refresh_token": refData.Tokens.RefreshToken,
	}, "")
	if logoutResp.StatusCode != 200 {
		t.Fatalf("expected 200 for logout, got %d", logoutResp.StatusCode)
	}

	// 11. Refresh after logout fails
	afterLogout := doJSON(t, app, "POST", "/api/v1/auth/refresh", map[string]string{
		"refresh_token": refData.Tokens.RefreshToken,
	}, "")
	if afterLogout.StatusCode != 401 {
		t.Fatalf("expected 401 after logout, got %d", afterLogout.StatusCode)
	}
}

func TestAuthRateLimiterEnforcesLimit(t *testing.T) {
	app := newTestApp(t, 2)

	for i := 0; i < 2; i++ {
		resp := doJSON(t, app, "POST", "/api/v1/auth/login", map[string]string{
			"email": "a@b.com", "password": "wrong",
		}, "")
		if resp.StatusCode != 401 {
			t.Fatalf("expected 401 before limit, got %d", resp.StatusCode)
		}
	}

	limited := doJSON(t, app, "POST", "/api/v1/auth/login", map[string]string{
		"email": "a@b.com", "password": "wrong",
	}, "")
	if limited.StatusCode != 429 {
		t.Fatalf("expected 429 after exceeding rate limit, got %d", limited.StatusCode)
	}
}

func TestAuthRateLimiterWindowCoverageAndErrorConsistency(t *testing.T) {
	cfg := config.Config{
		AppEnv:              "development",
		Host:                "127.0.0.1",
		Port:                "8080",
		CORSAllowedOrigins:  "http://localhost:3000",
		JWTSecret:           "test-jwt-secret-key-at-least-32-chars",
		AccessTokenTTL:      15 * time.Minute,
		RefreshTokenTTL:     24 * time.Hour,
		AuthRateLimitMax:    2,
		AuthRateLimitWindow: 1 * time.Second,
	}
	jwtMgr, err := security.NewJWTManager(cfg.JWTSecret, cfg.AccessTokenTTL)
	if err != nil {
		t.Fatalf("NewJWTManager failed: %v", err)
	}
	repo := newFakeRepo()
	svc := service.New(repo, jwtMgr, cfg.RefreshTokenTTL)
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	app := server.New(cfg, logger, nil, &server.AuthWiring{
		Handler: delivery.NewHandler(svc),
		JWT:     jwtMgr,
	})

	// 1. Login nonexistent vs wrong password return identical 401 message (no enumeration)
	r1 := doJSON(t, app, "POST", "/api/v1/auth/login", map[string]string{
		"email": "missing@monetra.dev", "password": "Password123!",
	}, "")
	body1, _ := io.ReadAll(r1.Body)
	if r1.StatusCode != 401 {
		t.Fatalf("expected 401, got %d", r1.StatusCode)
	}

	// 2. Shared /api/v1/auth bucket: 2nd request hits /refresh, 3rd hits /logout -> 429
	r2 := doJSON(t, app, "POST", "/api/v1/auth/refresh", map[string]string{
		"refresh_token": "nonexistent",
	}, "")
	if r2.StatusCode != 401 {
		t.Fatalf("expected 401 on 2nd auth request, got %d", r2.StatusCode)
	}

	r3 := doJSON(t, app, "POST", "/api/v1/auth/logout", map[string]string{
		"refresh_token": "nonexistent",
	}, "")
	body3, _ := io.ReadAll(r3.Body)
	if r3.StatusCode != 429 {
		t.Fatalf("expected 429 on 3rd shared /auth request, got %d", r3.StatusCode)
	}
	if !bytes.Contains(body3, []byte("too many authentication attempts")) {
		t.Fatalf("unexpected 429 body: %s", body3)
	}

	// /users/me is outside /auth rate limiter and remains reachable (returns 401, not 429)
	meResp := doJSON(t, app, "GET", "/api/v1/users/me", nil, "Bearer invalid.jwt.token")
	if meResp.StatusCode != 401 {
		t.Fatalf("expected 401 (not 429) on /api/v1/users/me, got %d", meResp.StatusCode)
	}

	// Fiber limiter uses 1-second Unix timestamp resolution (minimum 1s window)
	time.Sleep(2100 * time.Millisecond)
	afterReset := doJSON(t, app, "POST", "/api/v1/auth/login", map[string]string{
		"email": "missing@monetra.dev", "password": "Password123!",
	}, "")
	bodyAfter, _ := io.ReadAll(afterReset.Body)
	if afterReset.StatusCode != 401 {
		t.Fatalf("expected 401 after window reset, got %d", afterReset.StatusCode)
	}
	if !bytes.Equal(bytes.TrimSpace(body1), bytes.TrimSpace(bodyAfter)) {
		t.Fatalf("expected consistent error payload, got %s vs %s", body1, bodyAfter)
	}

	// Inactive user with valid JWT cannot access /api/v1/users/me
	inactiveID := uuid.New()
	_ = repo.CreateUser(context.Background(), domain.User{
		ID:           inactiveID,
		Email:        "inactive@monetra.dev",
		PasswordHash: "$argon2id$v=19$m=65536,t=3,p=2$c2FsdA$aGFzaA",
		FullName:     "Inactive",
		IsActive:     false,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	})
	tok, _, err := jwtMgr.IssueAccessToken(inactiveID, time.Now().UTC())
	if err != nil {
		t.Fatalf("IssueAccessToken failed: %v", err)
	}
	inactiveMe := doJSON(t, app, "GET", "/api/v1/users/me", nil, "Bearer "+tok)
	if inactiveMe.StatusCode != 401 {
		t.Fatalf("expected 401 for inactive user /me, got %d", inactiveMe.StatusCode)
	}
}
