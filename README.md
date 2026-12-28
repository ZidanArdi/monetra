# MONETRA

**AI-Powered Personal Finance Intelligence Ecosystem**

> **Repository Status:** Sprint 2 **CLOSED** ([SPRINT_02_CLOSURE_REPORT.md](docs/development/SPRINT_02_CLOSURE_REPORT.md)) | **Sprint 2.1 — CI/CD & Repository Hardening** active. PostgreSQL/Redis clients, SQL migrations (`users`, `auth_sessions`), hardened Argon2id + HS256 JWT authentication, rate limiting, Flutter `ApiClient` foundation, live CI PostgreSQL/Redis race-tested integration, and automated 7-day debug APK workflow artifacts are in place. Financial ledger and AI business features begin in Sprint 3.

## Architecture Overview

- **Mobile (`apps/mobile`):** Flutter + Dart, Riverpod, GoRouter (`com.zidanardi.monetra`), typed `ApiClient` (`--dart-define=API_BASE_URL`)
- **Core API (`services/api`):** Go + Fiber Modular Monolith (`/health`, `/ready`, `/api/v1/auth/*`, `/api/v1/users/me`), `pgxpool`, `go-redis`, `goose/v3` SQL migrations
- **AI Service (`services/ai-service`):** Python 3.12 + FastAPI (`/health`, `/ready`, `/internal/v1/status`, `X-Internal-API-Key` auth)
- **Infrastructure (`infrastructure`):** Docker Compose for PostgreSQL 16 and Redis 7 (native Ubuntu 24.04 WSL2 used for local backend runtime)
- **CI (`.github/workflows/ci-pr.yml`):** Pull-request & `main` validation for Mobile (with downloadable `monetra-android-debug-<short-sha>` APK + SHA-256 artifact), Go API (ephemeral Postgres 16 + Redis 7 + `-race`), Python AI service, and Docker Compose — see [.github/workflows/README.md](.github/workflows/README.md)

## Quick Start (Local Development)

Copy `.env.example` to `.env` before running services locally (never commit `.env`):

1. **Infrastructure:** See [infrastructure/README.md](infrastructure/README.md) *(requires Docker Engine running)*.
2. **Core API & Migrations:** See [services/api/README.md](services/api/README.md).
3. **AI Service:** See [services/ai-service/README.md](services/ai-service/README.md).
4. **Mobile App:** See [apps/mobile/README.md](apps/mobile/README.md).

## Key Documentation

- [System Architecture](docs/architecture/SYSTEM_ARCHITECTURE.md)
- [Technology Stack](docs/architecture/TECHNOLOGY_STACK.md)
- [Development Management Framework](docs/development/DEVELOPMENT_MANAGEMENT_FRAMEWORK.md)
- [Definition of Ready](docs/development/DEFINITION_OF_READY.md) | [Definition of Done](docs/development/DEFINITION_OF_DONE.md)
- [ADR: Rust Deferred (DEC-TECH-001)](docs/adr/DEC-TECH-001-rust-deferred.md)
- [ADR: Hybrid Release Strategy (DEC-REL-001)](docs/adr/DEC-REL-001-hybrid-release-strategy.md)
- [Security Policy](docs/security/SECURITY_POLICY.md)
- [Roadmap](ROADMAP.md)
