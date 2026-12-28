package security

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// JWTManager issues and validates HS256 access tokens.
type JWTManager struct {
	secret []byte
	ttl    time.Duration
	issuer string
	now    func() time.Time
}

// NewJWTManager creates a JWTManager with a signing secret and token TTL.
func NewJWTManager(secret string, ttl time.Duration) (*JWTManager, error) {
	if len(secret) < 32 {
		return nil, errors.New("jwt secret must be at least 32 characters")
	}
	if ttl <= 0 {
		return nil, errors.New("jwt ttl must be positive")
	}
	return &JWTManager{
		secret: []byte(secret),
		ttl:    ttl,
		issuer: "monetra-api",
		now:    func() time.Time { return time.Now().UTC() },
	}, nil
}

type accessTokenClaims struct {
	jwt.RegisteredClaims
}

// UnmarshalJSON enforces that iat is present and encoded as a positive JSON numeric value
// (rejecting omitted, null, string-quoted, negative, boolean, array, or object values).
func (c *accessTokenClaims) UnmarshalJSON(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	iatRaw, ok := raw["iat"]
	if !ok {
		return errors.New("missing iat claim")
	}
	iatTrimmed := bytes.TrimSpace(iatRaw)
	if len(iatTrimmed) == 0 || iatTrimmed[0] < '0' || iatTrimmed[0] > '9' {
		return errors.New("malformed iat claim")
	}
	return json.Unmarshal(data, &c.RegisteredClaims)
}

// IssueAccessToken creates a signed HS256 JWT with sub, iss, iat, and exp claims.
func (m *JWTManager) IssueAccessToken(userID uuid.UUID, now time.Time) (string, int64, error) {
	claims := jwt.RegisteredClaims{
		Issuer:    m.issuer,
		Subject:   userID.String(),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(m.ttl)),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", 0, fmt.Errorf("sign access token: %w", err)
	}
	return signed, int64(m.ttl.Seconds()), nil
}

// ValidateAccessToken verifies HS256 signature, required claims, and returns the subject user UUID.
func (m *JWTManager) ValidateAccessToken(tokenString string) (uuid.UUID, error) {
	nowFn := m.now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}

	claims := &accessTokenClaims{}
	parsed, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errors.New("unexpected signing method")
			}
			return m.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(m.issuer),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithTimeFunc(nowFn),
	)
	if err != nil || !parsed.Valid {
		return uuid.Nil, errors.New("invalid or expired token")
	}
	if claims.IssuedAt == nil || claims.IssuedAt.Unix() <= 0 {
		return uuid.Nil, errors.New("invalid or expired token")
	}
	if claims.Subject == "" {
		return uuid.Nil, errors.New("missing subject claim")
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, errors.New("invalid subject claim")
	}
	return userID, nil
}
