package database

import (
	"context"
	"net"
	"testing"
	"time"
)

func TestPostgresPoolFailureHandling(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := NewPostgresPool(ctx, PoolConfig{DatabaseURL: ""}); err == nil {
		t.Fatal("expected error for empty database URL")
	}
	if _, err := NewPostgresPool(ctx, PoolConfig{DatabaseURL: "not-a-postgres-dsn://[::1"}); err == nil {
		t.Fatal("expected error for invalid database URL")
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen failed: %v", err)
	}
	closedAddr := ln.Addr().String()
	_ = ln.Close()

	if _, err := NewPostgresPool(ctx, PoolConfig{
		DatabaseURL:    "postgres://monetra_dev:unused@" + closedAddr + "/monetra_test?sslmode=disable",
		ConnectTimeout: 500 * time.Millisecond,
	}); err == nil {
		t.Fatal("expected postgres ping failure for unreachable endpoint")
	}
}
