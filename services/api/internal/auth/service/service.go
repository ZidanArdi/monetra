package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ZidanArdi/monetra/services/api/internal/auth/domain"
	"github.com/ZidanArdi/monetra/services/api/internal/auth/security"
)

var (
	ErrInvalidInput = errors.New("invalid input")
)

// RegisterInput carries validated registration data.
type RegisterInput struct {
	Email    string
	Password string
	FullName string
}

// LoginInput carries login credentials.
type LoginInput struct {
	Email    string
	Password string
}

// AuthResult holds authenticated user profile and issued tokens.
type AuthResult struct {
	User   domain.SafeUser  `json:"user"`
	Tokens domain.TokenPair `json:"tokens"`
}

// Service implements MONETRA authentication and session lifecycle logic.
type Service struct {
	repo            domain.Repository
	jwt             *security.JWTManager
	refreshTokenTTL time.Duration
	now             func() time.Time
}

// New creates an authentication Service.
func New(repo domain.Repository, jwtMgr *security.JWTManager, refreshTokenTTL time.Duration) *Service {
	return &Service{
		repo:            repo,
		jwt:             jwtMgr,
		refreshTokenTTL: refreshTokenTTL,
		now:             func() time.Time { return time.Now().UTC() },
	}
}

// NormalizeEmail trims outer ASCII whitespace and lowercases ASCII A-Z characters,
// preserving non-ASCII bytes so raw Unicode input cannot silently fold into ASCII.
func NormalizeEmail(raw string) string {
	trimmed := strings.Trim(raw, " \t\r\n")
	var b strings.Builder
	b.Grow(len(trimmed))
	for i := 0; i < len(trimmed); i++ {
		c := trimmed[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		b.WriteByte(c)
	}
	return b.String()
}

func hasNonASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return true
		}
	}
	return false
}

// isValidEmail enforces MONETRA's normalized mailbox policy:
//   - ASCII-only bare addr-spec (max 254 bytes; rejects display names, angle brackets, quotes, comments, multiple addresses, and internal whitespace).
//   - Local-part: 1..64 bytes of RFC 5322 dot-atom ASCII characters ([a-z0-9!#$%&'*+/=?^_`{|}~-]) with no leading, trailing, or consecutive dots.
//   - Domain: 1..253 bytes consisting of >= 2 dot-separated DNS LDH labels (1..63 bytes of [a-z0-9-], no leading or trailing '-'),
//     where the final TLD label is >= 2 ASCII letters or a valid Punycode A-label (xn--<2+ chars>).
func isValidEmail(email string) bool {
	if len(email) == 0 || len(email) > 254 {
		return false
	}
	at := strings.IndexByte(email, '@')
	if at <= 0 || at == len(email)-1 {
		return false
	}
	local := email[:at]
	domain := email[at+1:]
	if strings.IndexByte(domain, '@') != -1 {
		return false
	}

	if len(local) > 64 || local[0] == '.' || local[len(local)-1] == '.' {
		return false
	}
	prevDot := false
	for i := 0; i < len(local); i++ {
		c := local[i]
		if c == '.' {
			if prevDot {
				return false
			}
			prevDot = true
			continue
		}
		prevDot = false
		if !isLocalAtext(c) {
			return false
		}
	}

	if len(domain) > 253 {
		return false
	}
	labels := strings.Split(domain, ".")
	if len(labels) < 2 {
		return false
	}
	for _, label := range labels {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for i := 0; i < len(label); i++ {
			c := label[i]
			if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-') {
				return false
			}
		}
		if strings.HasPrefix(label, "xn--") && len(label) < 5 {
			return false
		}
	}

	tld := labels[len(labels)-1]
	if len(tld) < 2 {
		return false
	}
	if strings.HasPrefix(tld, "xn--") {
		return len(tld) >= 6
	}
	for i := 0; i < len(tld); i++ {
		if tld[i] < 'a' || tld[i] > 'z' {
			return false
		}
	}
	return true
}

func isLocalAtext(c byte) bool {
	if (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
		return true
	}
	switch c {
	case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '/', '=', '?', '^', '_', '`', '{', '|', '}', '~':
		return true
	default:
		return false
	}
}

// Register creates a new user with an Argon2id password hash.
func (s *Service) Register(ctx context.Context, in RegisterInput) (domain.SafeUser, error) {
	email := NormalizeEmail(in.Email)
	fullName := strings.TrimSpace(in.FullName)

	if !isValidEmail(email) {
		return domain.SafeUser{}, ErrInvalidInput
	}
	if len(in.Password) < 8 || len(in.Password) > 128 {
		return domain.SafeUser{}, ErrInvalidInput
	}
	if fullName == "" || len(fullName) > 120 {
		return domain.SafeUser{}, ErrInvalidInput
	}

	hash, err := security.HashPassword(in.Password)
	if err != nil {
		return domain.SafeUser{}, err
	}

	now := s.now()
	user := domain.User{
		ID:           uuid.New(),
		Email:        email,
		PasswordHash: hash,
		FullName:     fullName,
		IsActive:     true,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.CreateUser(ctx, user); err != nil {
		return domain.SafeUser{}, err
	}
	return user.ToSafe(), nil
}

// Login verifies credentials and issues a short-lived access token + hashed refresh session.
func (s *Service) Login(ctx context.Context, in LoginInput) (AuthResult, error) {
	email := NormalizeEmail(in.Email)
	if email == "" || in.Password == "" || hasNonASCII(email) {
		return AuthResult{}, domain.ErrInvalidCredentials
	}

	user, err := s.repo.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return AuthResult{}, domain.ErrInvalidCredentials
		}
		return AuthResult{}, err
	}
	if !user.IsActive {
		return AuthResult{}, domain.ErrInvalidCredentials
	}

	ok, err := security.VerifyPassword(in.Password, user.PasswordHash)
	if err != nil || !ok {
		return AuthResult{}, domain.ErrInvalidCredentials
	}

	tokens, err := s.issueSessionTokens(ctx, user.ID)
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		User:   user.ToSafe(),
		Tokens: tokens,
	}, nil
}

// Refresh rotates a valid refresh token, revoking the old session and issuing a new pair.
func (s *Service) Refresh(ctx context.Context, rawRefreshToken string) (domain.TokenPair, error) {
	rawRefreshToken = strings.TrimSpace(rawRefreshToken)
	if rawRefreshToken == "" {
		return domain.TokenPair{}, domain.ErrSessionNotFound
	}

	oldHash := security.HashRefreshToken(rawRefreshToken)
	newRaw, newHash, err := security.GenerateRefreshToken()
	if err != nil {
		return domain.TokenPair{}, err
	}

	now := s.now()
	newSession := domain.AuthSession{
		ID:               uuid.New(),
		RefreshTokenHash: newHash,
		ExpiresAt:        now.Add(s.refreshTokenTTL),
		CreatedAt:        now,
	}

	rotated, err := s.repo.RotateSession(ctx, oldHash, newSession, now)
	if err != nil {
		return domain.TokenPair{}, err
	}

	accessToken, expiresIn, err := s.jwt.IssueAccessToken(rotated.UserID, now)
	if err != nil {
		return domain.TokenPair{}, err
	}

	return domain.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: newRaw,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
	}, nil
}

// Logout revokes the session associated with the provided refresh token.
func (s *Service) Logout(ctx context.Context, rawRefreshToken string) error {
	rawRefreshToken = strings.TrimSpace(rawRefreshToken)
	if rawRefreshToken == "" {
		return domain.ErrSessionNotFound
	}
	tokenHash := security.HashRefreshToken(rawRefreshToken)
	return s.repo.RevokeSessionByTokenHash(ctx, tokenHash, s.now())
}

// GetProfile returns the safe profile for the authenticated user ID.
func (s *Service) GetProfile(ctx context.Context, userID uuid.UUID) (domain.SafeUser, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return domain.SafeUser{}, err
	}
	if !user.IsActive {
		return domain.SafeUser{}, domain.ErrUserInactive
	}
	return user.ToSafe(), nil
}

func (s *Service) issueSessionTokens(ctx context.Context, userID uuid.UUID) (domain.TokenPair, error) {
	now := s.now()
	accessToken, expiresIn, err := s.jwt.IssueAccessToken(userID, now)
	if err != nil {
		return domain.TokenPair{}, err
	}

	rawRefresh, hashRefresh, err := security.GenerateRefreshToken()
	if err != nil {
		return domain.TokenPair{}, err
	}

	session := domain.AuthSession{
		ID:               uuid.New(),
		UserID:           userID,
		RefreshTokenHash: hashRefresh,
		ExpiresAt:        now.Add(s.refreshTokenTTL),
		CreatedAt:        now,
	}
	if err := s.repo.CreateSession(ctx, session); err != nil {
		return domain.TokenPair{}, err
	}

	return domain.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: rawRefresh,
		TokenType:    "Bearer",
		ExpiresIn:    expiresIn,
	}, nil
}
