package config

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds centralized, environment-driven settings for the MONETRA Core API.
type Config struct {
	AppEnv              string
	Host                string
	Port                string
	LogLevel            string
	CORSAllowedOrigins  string
	DatabaseURL         string
	RedisURL            string
	AIServiceURL        string
	AIInternalAPIKey    string
	JWTSecret           string
	AccessTokenTTL      time.Duration
	RefreshTokenTTL     time.Duration
	AuthRateLimitMax    int
	AuthRateLimitWindow time.Duration
	DBMaxConns          int32
	DBMinConns          int32
	DBConnectTimeout    time.Duration
	ReadTimeout         time.Duration
	WriteTimeout        time.Duration
	ShutdownTimeout     time.Duration
}

// Load reads configuration from environment variables with safe development defaults.
func Load() (Config, error) {
	accessTTL, err := getDurationEnv("API_ACCESS_TOKEN_TTL", 15*time.Minute)
	if err != nil {
		return Config{}, err
	}
	refreshTTL, err := getDurationEnv("API_REFRESH_TOKEN_TTL", 7*24*time.Hour)
	if err != nil {
		return Config{}, err
	}
	rateWindow, err := getDurationEnv("API_AUTH_RATE_LIMIT_WINDOW", 1*time.Minute)
	if err != nil {
		return Config{}, err
	}
	rateMax, err := getIntEnv("API_AUTH_RATE_LIMIT_MAX", 20)
	if err != nil {
		return Config{}, err
	}
	dbMaxConns, err := getIntEnv("DB_MAX_CONNS", 10)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		AppEnv:              getEnv("APP_ENV", "development"),
		Host:                getEnv("API_HOST", "0.0.0.0"),
		Port:                getEnv("API_PORT", "8080"),
		LogLevel:            getEnv("LOG_LEVEL", "info"),
		CORSAllowedOrigins:  getEnv("API_CORS_ALLOWED_ORIGINS", "http://localhost:3000,http://localhost:8080"),
		DatabaseURL:         strings.TrimSpace(os.Getenv("DATABASE_URL")),
		RedisURL:            strings.TrimSpace(os.Getenv("REDIS_URL")),
		AIServiceURL:        strings.TrimSpace(os.Getenv("AI_SERVICE_URL")),
		AIInternalAPIKey:    strings.TrimSpace(os.Getenv("AI_INTERNAL_API_KEY")),
		JWTSecret:           getEnv("API_JWT_SECRET", "monetra-local-dev-jwt-secret-min-32-chars"),
		AccessTokenTTL:      accessTTL,
		RefreshTokenTTL:     refreshTTL,
		AuthRateLimitMax:    rateMax,
		AuthRateLimitWindow: rateWindow,
		DBMaxConns:          int32(dbMaxConns),
		DBMinConns:          1,
		DBConnectTimeout:    5 * time.Second,
		ReadTimeout:         10 * time.Second,
		WriteTimeout:        10 * time.Second,
		ShutdownTimeout:     10 * time.Second,
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

// Validate enforces required configuration invariants, especially in production.
func (c Config) Validate() error {
	if c.Port == "" {
		return errors.New("API_PORT must not be empty")
	}
	if strings.TrimSpace(c.CORSAllowedOrigins) == "" || strings.Contains(c.CORSAllowedOrigins, "*") {
		return errors.New("API_CORS_ALLOWED_ORIGINS must specify explicit origins without wildcard '*'")
	}
	if len(c.JWTSecret) < 32 {
		return errors.New("API_JWT_SECRET must be at least 32 characters")
	}
	if c.AccessTokenTTL <= 0 || c.RefreshTokenTTL <= 0 {
		return errors.New("token TTLs must be positive")
	}
	if c.AuthRateLimitMax <= 0 || c.AuthRateLimitWindow <= 0 {
		return errors.New("auth rate limit settings must be positive")
	}
	if c.IsProduction() {
		if c.DatabaseURL == "" {
			return errors.New("DATABASE_URL is required in production")
		}
		if c.RedisURL == "" {
			return errors.New("REDIS_URL is required in production")
		}
		if c.AIServiceURL == "" || c.AIInternalAPIKey == "" {
			return errors.New("AI_SERVICE_URL and AI_INTERNAL_API_KEY are required in production")
		}
		if strings.Contains(c.JWTSecret, "monetra-local-dev") || strings.Contains(c.JWTSecret, "CHANGE_ME") {
			return errors.New("API_JWT_SECRET must be a secure secret in production")
		}
	}
	return nil
}

// IsProduction reports whether the service is running in production mode.
func (c Config) IsProduction() bool {
	return strings.EqualFold(c.AppEnv, "production")
}

// Address returns the host:port listen address.
func (c Config) Address() string {
	return c.Host + ":" + c.Port
}

func getEnv(key, fallback string) string {
	if val := strings.TrimSpace(os.Getenv(key)); val != "" {
		return val
	}
	return fallback
}

func getDurationEnv(key string, fallback time.Duration) (time.Duration, error) {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(val)
	if err != nil {
		return 0, errors.New(key + " must be a valid duration")
	}
	return d, nil
}

func getIntEnv(key string, fallback int) (int, error) {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(val)
	if err != nil {
		return 0, errors.New(key + " must be an integer")
	}
	return n, nil
}
