package security

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func signRawHS256JWT(t *testing.T, secret string, payload map[string]any) string {
	t.Helper()
	hdrBytes, err := json.Marshal(map[string]string{"alg": "HS256", "typ": "JWT"})
	if err != nil {
		t.Fatalf("marshal header: %v", err)
	}
	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	signingInput := base64.RawURLEncoding.EncodeToString(hdrBytes) + "." + base64.RawURLEncoding.EncodeToString(bodyBytes)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(signingInput))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return signingInput + "." + sig
}

func TestJWTIssueAndValidate(t *testing.T) {
	mgr, err := NewJWTManager("super-secret-jwt-key-minimum-32-chars", 15*time.Minute)
	if err != nil {
		t.Fatalf("NewJWTManager failed: %v", err)
	}
	fixedNow := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	mgr.now = func() time.Time { return fixedNow }

	userID := uuid.New()
	token, expiresIn, err := mgr.IssueAccessToken(userID, fixedNow)
	if err != nil {
		t.Fatalf("IssueAccessToken failed: %v", err)
	}
	if expiresIn != 900 {
		t.Fatalf("expected 900s expiresIn, got %d", expiresIn)
	}

	gotID, err := mgr.ValidateAccessToken(token)
	if err != nil {
		t.Fatalf("ValidateAccessToken failed: %v", err)
	}
	if gotID != userID {
		t.Fatalf("expected %s, got %s", userID, gotID)
	}
}

func TestJWTRejectsExpiredAndWrongSecretAndNoneAlg(t *testing.T) {
	fixedNow := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	mgr, _ := NewJWTManager("super-secret-jwt-key-minimum-32-chars", 15*time.Minute)
	mgr.now = func() time.Time { return fixedNow }
	otherMgr, _ := NewJWTManager("another-secret-key-minimum-32-chars!!", 15*time.Minute)
	otherMgr.now = func() time.Time { return fixedNow }

	// Expired token
	expired, _, _ := mgr.IssueAccessToken(uuid.New(), fixedNow.Add(-1*time.Hour))
	if _, err := mgr.ValidateAccessToken(expired); err == nil {
		t.Fatal("expected expired token to fail")
	}

	// Wrong secret
	wrongTok, _, _ := otherMgr.IssueAccessToken(uuid.New(), fixedNow)
	if _, err := mgr.ValidateAccessToken(wrongTok); err == nil {
		t.Fatal("expected token signed with wrong secret to fail")
	}

	// Unsigned alg=none token
	noneTok, err := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.RegisteredClaims{
		Issuer:    "monetra-api",
		Subject:   uuid.New().String(),
		IssuedAt:  jwt.NewNumericDate(fixedNow),
		ExpiresAt: jwt.NewNumericDate(fixedNow.Add(10 * time.Minute)),
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatalf("failed to create none token: %v", err)
	}
	if _, err := mgr.ValidateAccessToken(noneTok); err == nil {
		t.Fatal("expected alg=none token to be rejected")
	}
}

func TestJWTRejectsMalformedWrongAlgAndMissingClaims(t *testing.T) {
	secret := "super-secret-jwt-key-minimum-32-chars"
	fixedNow := time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC)
	mgr, err := NewJWTManager(secret, 5*time.Minute)
	if err != nil {
		t.Fatalf("NewJWTManager failed: %v", err)
	}
	mgr.now = func() time.Time { return fixedNow }

	userID := uuid.New()

	// 1. Valid token with valid iat and configured TTL
	validTok, expiresIn, err := mgr.IssueAccessToken(userID, fixedNow)
	if err != nil {
		t.Fatalf("IssueAccessToken failed: %v", err)
	}
	if expiresIn != 300 {
		t.Fatalf("expected 300s expiresIn for 5m TTL, got %d", expiresIn)
	}
	if gotID, err := mgr.ValidateAccessToken(validTok); err != nil || gotID != userID {
		t.Fatalf("expected valid token to succeed, got id=%s err=%v", gotID, err)
	}

	// Malformed token strings & tampered signature
	for _, bad := range []string{"", "not-a-jwt", "a.b", validTok + "tamper"} {
		if _, err := mgr.ValidateAccessToken(bad); err == nil {
			t.Fatalf("expected malformed token %q to be rejected", bad)
		}
	}

	// Wrong signing algorithms (HS384 / HS512)
	for _, method := range []jwt.SigningMethod{jwt.SigningMethodHS384, jwt.SigningMethodHS512} {
		tok, err := jwt.NewWithClaims(method, jwt.RegisteredClaims{
			Issuer:    "monetra-api",
			Subject:   userID.String(),
			IssuedAt:  jwt.NewNumericDate(fixedNow),
			ExpiresAt: jwt.NewNumericDate(fixedNow.Add(5 * time.Minute)),
		}).SignedString([]byte(secret))
		if err != nil {
			t.Fatalf("sign %s failed: %v", method.Alg(), err)
		}
		if _, err := mgr.ValidateAccessToken(tok); err == nil {
			t.Fatalf("expected %s token to be rejected", method.Alg())
		}
	}

	// Missing required claims / future iat / wrong issuer / invalid subject
	badClaims := []struct {
		name   string
		claims jwt.RegisteredClaims
	}{
		{
			name: "missing iat",
			claims: jwt.RegisteredClaims{
				Issuer:    "monetra-api",
				Subject:   userID.String(),
				ExpiresAt: jwt.NewNumericDate(fixedNow.Add(5 * time.Minute)),
			},
		},
		{
			name: "future iat (+1s)",
			claims: jwt.RegisteredClaims{
				Issuer:    "monetra-api",
				Subject:   userID.String(),
				IssuedAt:  jwt.NewNumericDate(fixedNow.Add(1 * time.Second)),
				ExpiresAt: jwt.NewNumericDate(fixedNow.Add(5 * time.Minute)),
			},
		},
		{
			name: "future iat (+10m)",
			claims: jwt.RegisteredClaims{
				Issuer:    "monetra-api",
				Subject:   userID.String(),
				IssuedAt:  jwt.NewNumericDate(fixedNow.Add(10 * time.Minute)),
				ExpiresAt: jwt.NewNumericDate(fixedNow.Add(15 * time.Minute)),
			},
		},
		{
			name: "missing exp",
			claims: jwt.RegisteredClaims{
				Issuer:   "monetra-api",
				Subject:  userID.String(),
				IssuedAt: jwt.NewNumericDate(fixedNow),
			},
		},
		{
			name: "missing issuer",
			claims: jwt.RegisteredClaims{
				Subject:   userID.String(),
				IssuedAt:  jwt.NewNumericDate(fixedNow),
				ExpiresAt: jwt.NewNumericDate(fixedNow.Add(5 * time.Minute)),
			},
		},
		{
			name: "wrong issuer",
			claims: jwt.RegisteredClaims{
				Issuer:    "wrong-issuer",
				Subject:   userID.String(),
				IssuedAt:  jwt.NewNumericDate(fixedNow),
				ExpiresAt: jwt.NewNumericDate(fixedNow.Add(5 * time.Minute)),
			},
		},
		{
			name: "missing sub",
			claims: jwt.RegisteredClaims{
				Issuer:    "monetra-api",
				IssuedAt:  jwt.NewNumericDate(fixedNow),
				ExpiresAt: jwt.NewNumericDate(fixedNow.Add(5 * time.Minute)),
			},
		},
		{
			name: "non-uuid sub",
			claims: jwt.RegisteredClaims{
				Issuer:    "monetra-api",
				Subject:   "not-a-uuid",
				IssuedAt:  jwt.NewNumericDate(fixedNow),
				ExpiresAt: jwt.NewNumericDate(fixedNow.Add(5 * time.Minute)),
			},
		},
	}

	for _, tc := range badClaims {
		tok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, tc.claims).SignedString([]byte(secret))
		if err != nil {
			t.Fatalf("sign %s failed: %v", tc.name, err)
		}
		if _, err := mgr.ValidateAccessToken(tok); err == nil {
			t.Fatalf("expected %s token to be rejected", tc.name)
		}
	}

	// Malformed iat payloads signed with valid HS256 secret
	expUnix := fixedNow.Add(5 * time.Minute).Unix()
	malformedIATCases := []struct {
		name string
		iat  any
	}{
		{name: "null iat", iat: nil},
		{name: "non-numeric string iat", iat: "not-a-timestamp"},
		{name: "numeric string iat", iat: "1798459200"},
		{name: "empty string iat", iat: ""},
		{name: "boolean iat", iat: true},
		{name: "object iat", iat: map[string]any{"sec": 123}},
		{name: "array iat", iat: []int{1798459200}},
		{name: "negative iat", iat: -100},
		{name: "zero epoch iat", iat: 0},
	}

	for _, tc := range malformedIATCases {
		rawTok := signRawHS256JWT(t, secret, map[string]any{
			"iss": "monetra-api",
			"sub": userID.String(),
			"iat": tc.iat,
			"exp": expUnix,
		})
		if _, err := mgr.ValidateAccessToken(rawTok); err == nil {
			t.Fatalf("expected malformed iat (%s) to be rejected", tc.name)
		}
	}
}
