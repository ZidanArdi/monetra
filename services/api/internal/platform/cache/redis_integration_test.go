package cache

import (
	"context"
	"net"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestRedisFailureHandling(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := NewRedisClient(ctx, RedisConfig{RedisURL: ""}); err == nil {
		t.Fatal("expected error for empty redis URL")
	}
	if _, err := NewRedisClient(ctx, RedisConfig{RedisURL: "://bad-url"}); err == nil {
		t.Fatal("expected error for invalid redis URL")
	}

	// Bind and immediately close a local port so connection is reliably refused
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen failed: %v", err)
	}
	closedAddr := ln.Addr().String()
	_ = ln.Close()

	if _, err := NewRedisClient(ctx, RedisConfig{
		RedisURL:    "redis://" + closedAddr + "/0",
		DialTimeout: 500 * time.Millisecond,
	}); err == nil {
		t.Fatal("expected redis ping failure for unreachable endpoint")
	}
}

func TestRedisIntegrationAndRecovery(t *testing.T) {
	redisURL := os.Getenv("MONETRA_TEST_REDIS_URL")
	if redisURL == "" {
		redisURL = os.Getenv("REDIS_URL")
	}
	if redisURL == "" {
		t.Skip("skipping Redis integration test: MONETRA_TEST_REDIS_URL / REDIS_URL not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := NewRedisClient(ctx, RedisConfig{
		RedisURL:     redisURL,
		DialTimeout:  2 * time.Second,
		ReadTimeout:  2 * time.Second,
		WriteTimeout: 2 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewRedisClient failed: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })

	pong, err := client.Ping(ctx).Result()
	if err != nil || pong != "PONG" {
		t.Fatalf("expected PONG, got %q err=%v", pong, err)
	}

	// Unique test key cleanup (never FLUSHDB/FLUSHALL)
	key := "monetra:test:" + uuid.NewString()
	t.Cleanup(func() {
		_ = client.Del(context.Background(), key).Err()
	})

	if err := client.Set(ctx, key, "ok", 30*time.Second).Err(); err != nil {
		t.Fatalf("SET failed: %v", err)
	}
	val, err := client.Get(ctx, key).Result()
	if err != nil || val != "ok" {
		t.Fatalf("GET expected ok, got %q err=%v", val, err)
	}
	if err := client.Del(ctx, key).Err(); err != nil {
		t.Fatalf("DEL failed: %v", err)
	}
}
