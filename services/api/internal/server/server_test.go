package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"

	"github.com/ZidanArdi/monetra/services/api/internal/config"
	"github.com/ZidanArdi/monetra/services/api/internal/health"
)

func testLogger() *slog.Logger {
	return slog.New(slog.NewJSONHandler(io.Discard, nil))
}

func testConfig() config.Config {
	return config.Config{
		AppEnv:             "development",
		Host:               "127.0.0.1",
		Port:               "8080",
		CORSAllowedOrigins: "http://localhost:3000",
	}
}

func TestHealthEndpoint(t *testing.T) {
	app := New(testConfig(), testLogger(), nil, nil)

	req := httptest.NewRequest("GET", "/health", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if resp.Header.Get("X-Request-ID") == "" {
		t.Fatal("expected X-Request-ID header to be set")
	}
	if resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatal("expected security header X-Content-Type-Options=nosniff")
	}

	var body map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("expected status=ok, got %v", body["status"])
	}
}

func TestReadinessEndpointDegradedReturns503(t *testing.T) {
	checks := map[string]health.DependencyChecker{
		"postgres": func(ctx context.Context) error {
			return errors.New("connection refused")
		},
	}
	app := New(testConfig(), testLogger(), checks, nil)

	req := httptest.NewRequest("GET", "/ready", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	if resp.StatusCode != 503 {
		t.Fatalf("expected 503 when dependency unavailable, got %d", resp.StatusCode)
	}
}

func TestCORSExplicitOrigin(t *testing.T) {
	app := New(testConfig(), testLogger(), nil, nil)

	req := httptest.NewRequest("GET", "/health", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test failed: %v", err)
	}
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "http://localhost:3000" {
		t.Fatalf("expected explicit CORS origin, got %q", got)
	}
}
