# MONETRA Infrastructure (`infrastructure`)

## Purpose
Local container orchestration for MONETRA's stateful dependencies: **PostgreSQL 16** and **Redis 7**, connected over an internal Docker bridge network (`monetra_internal`) with named persistent volumes and health checks.

## Technology
- Docker & Docker Compose (`compose.yaml`)
- `postgres:16-alpine`
- `redis:7-alpine`

## Required Environment Variables
Defined in root [`.env.example`](../.env.example) (copy to `.env` before starting):
- `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD` (required), `POSTGRES_PORT` (default `5432`)
- `REDIS_PORT` (default `6379`)

## Validation & Run Commands
```powershell
cd D:\Monetra\infrastructure
# Static validation
docker compose --env-file ..\.env.example -f compose.yaml config -q

# Start containers (requires Docker Engine running and root .env)
docker compose --env-file ..\.env -f compose.yaml up -d
docker compose --env-file ..\.env -f compose.yaml ps
```

## Known Limitations / Blockers
- **Docker Engine Stopped:** On the local Windows 11 workstation, Docker Desktop Linux Engine is not running (`npipe:////./pipe/dockerDesktopLinuxEngine` unavailable). Static validation passes; container startup, live migration execution, and PostgreSQL/Redis readiness tests remain blocked until Docker Desktop is started.
