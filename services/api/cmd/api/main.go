package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	authdata "github.com/ZidanArdi/monetra/services/api/internal/auth/data"
	"github.com/ZidanArdi/monetra/services/api/internal/auth/delivery"
	"github.com/ZidanArdi/monetra/services/api/internal/auth/security"
	"github.com/ZidanArdi/monetra/services/api/internal/auth/service"
	"github.com/ZidanArdi/monetra/services/api/internal/config"
	"github.com/ZidanArdi/monetra/services/api/internal/health"
	"github.com/ZidanArdi/monetra/services/api/internal/platform/cache"
	"github.com/ZidanArdi/monetra/services/api/internal/platform/database"
	"github.com/ZidanArdi/monetra/services/api/internal/server"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("config_load_failed", "error", err.Error())
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var pgPool *pgxpool.Pool
	if cfg.DatabaseURL != "" {
		pgPool, err = database.NewPostgresPool(ctx, database.PoolConfig{
			DatabaseURL:     cfg.DatabaseURL,
			MaxConns:        cfg.DBMaxConns,
			MinConns:        cfg.DBMinConns,
			ConnectTimeout:  cfg.DBConnectTimeout,
			MaxConnLifetime: 30 * time.Minute,
			MaxConnIdleTime: 5 * time.Minute,
		})
		if err != nil {
			logger.Error("postgres_connect_failed", "error", err.Error())
			os.Exit(1)
		}
		defer pgPool.Close()
	}

	var redisClient *redis.Client
	if cfg.RedisURL != "" {
		redisClient, err = cache.NewRedisClient(ctx, cache.RedisConfig{
			RedisURL:     cfg.RedisURL,
			DialTimeout:  3 * time.Second,
			ReadTimeout:  2 * time.Second,
			WriteTimeout: 2 * time.Second,
		})
		if err != nil {
			logger.Error("redis_connect_failed", "error", err.Error())
			os.Exit(1)
		}
		defer func() {
			if closeErr := redisClient.Close(); closeErr != nil {
				logger.Error("redis_close_error", "error", closeErr.Error())
			}
		}()
	}

	checks := buildReadinessChecks(cfg, pgPool, redisClient)

	var authWiring *server.AuthWiring
	if pgPool != nil {
		jwtMgr, err := security.NewJWTManager(cfg.JWTSecret, cfg.AccessTokenTTL)
		if err != nil {
			logger.Error("jwt_init_failed", "error", err.Error())
			os.Exit(1)
		}
		repo := authdata.NewPostgresRepository(pgPool)
		authSvc := service.New(repo, jwtMgr, cfg.RefreshTokenTTL)
		authWiring = &server.AuthWiring{
			Handler: delivery.NewHandler(authSvc),
			JWT:     jwtMgr,
		}
	}

	app := server.New(cfg, logger, checks, authWiring)

	go func() {
		logger.Info("api_starting", "address", cfg.Address(), "env", cfg.AppEnv)
		if err := app.Listen(cfg.Address()); err != nil {
			logger.Error("api_listen_error", "error", err.Error())
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("api_shutting_down")
	if err := app.ShutdownWithTimeout(cfg.ShutdownTimeout); err != nil {
		logger.Error("api_shutdown_error", "error", err.Error())
		os.Exit(1)
	}
	logger.Info("api_stopped")
}

func buildReadinessChecks(
	cfg config.Config,
	pgPool *pgxpool.Pool,
	redisClient *redis.Client,
) map[string]health.DependencyChecker {
	checks := make(map[string]health.DependencyChecker)
	if pgPool != nil {
		checks["postgres"] = func(ctx context.Context) error {
			return pgPool.Ping(ctx)
		}
	}
	if redisClient != nil {
		checks["redis"] = func(ctx context.Context) error {
			return redisClient.Ping(ctx).Err()
		}
	}
	if cfg.AIServiceURL != "" {
		checks["ai_service"] = health.TCPCheckFromURL(cfg.AIServiceURL, "8000")
	}
	return checks
}
