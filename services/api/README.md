# MONETRA Core API (`services/api`)

## Purpose
Modular Monolith core backend for MONETRA. Provides centralized configuration, PostgreSQL (`pgxpool`) and Redis (`go-redis`) integration, versioned SQL migrations (`goose/v3`), Argon2id + HS256 JWT authentication, refresh-token rotation, auth rate limiting, structured JSON logging, security headers, explicit CORS, graceful shutdown, and `/health` + `/ready` probes.

## Technology & Migration Decision
- **Go `1.26.1`** + **Fiber `v2.52.16`**
- **PostgreSQL:** `pgx/v5/pgxpool`
- **Redis:** `redis/go-redis/v9`
- **Migrations:** `pressly/goose/v3` with embedded pure-SQL migrations (`migrations/00001_init_auth.sql`), chosen for zero-ORM overhead, explicit `Up`/`Down` SQL, and native `pgx/v5/stdlib` compatibility.
- **Auth Security:** `golang.org/x/crypto/argon2` (Argon2id: `m=65536, t=3, p=2`) + `golang-jwt/jwt/v5` (strict `HS256` validation).

## Database Schema (`migrations/00001_init_auth.sql`)
- `users`: `id` (UUID PK), `email` (unique, normalized lowercase), `password_hash`, `full_name`, `is_active`, `email_verified_at` (nullable), `created_at`, `updated_at` (UTC).
- `auth_sessions`: `id` (UUID PK), `user_id` (FK → `users.id` ON DELETE CASCADE), `refresh_token_hash` (SHA-256 hex, unique), `expires_at`, `revoked_at` (nullable), `created_at` (UTC).

## Authentication Flow & Endpoints
- `POST /api/v1/auth/register` — Normalizes email, hashes password with Argon2id, returns `SafeUser` (never `password_hash`).
- `POST /api/v1/auth/login` — Verifies Argon2id hash, returns generic `401` on failure, issues short-lived HS256 access token + opaque refresh token (stored as SHA-256 hash).
- `POST /api/v1/auth/refresh` — Atomically revokes old session and issues rotated access + refresh tokens; rejects expired, revoked, or reused tokens.
- `POST /api/v1/auth/logout` — Revokes the active refresh session.
- `GET /api/v1/users/me` — Requires valid `Authorization: Bearer <access_token>`; identity is derived strictly from verified JWT `sub`.
- *Future work:* Password reset and email verification workflows are deferred to a later sprint.

## Required Environment Variables
See root [`.env.example`](../../.env.example):
- `APP_ENV`, `API_HOST`, `API_PORT`, `API_CORS_ALLOWED_ORIGINS`
- `API_JWT_SECRET` (min 32 chars; non-default required in `production`)
- `API_ACCESS_TOKEN_TTL` (default `15m`), `API_REFRESH_TOKEN_TTL` (default `168h`)
- `API_AUTH_RATE_LIMIT_MAX` (default `20`), `API_AUTH_RATE_LIMIT_WINDOW` (default `1m`)
- `DATABASE_URL`, `DB_MAX_CONNS`, `REDIS_URL`, `AI_SERVICE_URL`, `AI_INTERNAL_API_KEY`

## Run, Migrate & Test Commands
```powershell
cd D:\Monetra\services\api

# Run unit & HTTP tests
go test -v ./...
go vet ./...
go build ./...

# Run migrations (requires running PostgreSQL and DATABASE_URL)
go run ./cmd/migrate up
go run ./cmd/migrate down

# Run PostgreSQL integration tests (must target isolated monetra_test DB; never monetra_dev)
# Note: Native Ubuntu 24.04 WSL2 uses role `monetra_dev`; Docker Compose (.env.example) uses `monetra_user`.
$env:MONETRA_TEST_DATABASE_URL="postgres://monetra_dev:CHANGE_ME@localhost:5432/monetra_test?sslmode=disable"
go test -count=1 -v ./internal/auth/data/...

# Start API
go run ./cmd/api
```
