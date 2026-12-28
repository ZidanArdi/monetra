package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/ZidanArdi/monetra/services/api/internal/config"
	"github.com/ZidanArdi/monetra/services/api/internal/platform/database"
	"github.com/ZidanArdi/monetra/services/api/migrations"
)

func main() {
	if len(os.Args) < 2 || (os.Args[1] != "up" && os.Args[1] != "down") {
		fmt.Fprintln(os.Stderr, "usage: migrate [up|down]")
		os.Exit(1)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config error: %v\n", err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := database.NewPostgresPool(ctx, database.PoolConfig{
		DatabaseURL:     cfg.DatabaseURL,
		MaxConns:        2,
		MinConns:        1,
		ConnectTimeout:  5 * time.Second,
		MaxConnLifetime: 5 * time.Minute,
		MaxConnIdleTime: 1 * time.Minute,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "postgres connection failed: %v\n", err)
		os.Exit(1)
	}
	defer pool.Close()

	switch os.Args[1] {
	case "up":
		if err := migrations.RunUp(ctx, pool); err != nil {
			fmt.Fprintf(os.Stderr, "migration up failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("migrations up completed")
	case "down":
		if err := migrations.RunDown(ctx, pool); err != nil {
			fmt.Fprintf(os.Stderr, "migration down failed: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("migration down completed")
	}
}
