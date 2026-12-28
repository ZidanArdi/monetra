package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "")
	t.Setenv("API_PORT", "")
	t.Setenv("API_CORS_ALLOWED_ORIGINS", "")
	t.Setenv("API_JWT_SECRET", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected default config to load, got error: %v", err)
	}
	if cfg.AppEnv != "development" {
		t.Fatalf("expected development, got %q", cfg.AppEnv)
	}
	if cfg.Address() != "0.0.0.0:8080" {
		t.Fatalf("expected 0.0.0.0:8080, got %q", cfg.Address())
	}
}

func TestValidateRejectsWildcardCORS(t *testing.T) {
	t.Setenv("API_CORS_ALLOWED_ORIGINS", "*")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for wildcard CORS origin")
	}
}

func TestValidateRejectsShortJWTSecret(t *testing.T) {
	t.Setenv("API_JWT_SECRET", "too-short")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for short JWT secret")
	}
}

func TestValidateProductionRequiresDependencies(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("REDIS_URL", "")
	t.Setenv("AI_SERVICE_URL", "")
	t.Setenv("AI_INTERNAL_API_KEY", "")

	if _, err := Load(); err == nil {
		t.Fatal("expected production validation error when dependencies are missing")
	}
}
