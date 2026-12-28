# MONETRA Product & Engineering Roadmap

> **Note:** Status reflects verified repository milestones as of 2026-12-29. Phases and sprints marked **Planned** have not been implemented yet.

## Phase 0 — Repository & Environment Foundation (Completed)
- Established monorepo directory structure (`apps/`, `services/`, `packages/`, `infrastructure/`, `docs/`, `scripts/`, `.github/`).
- Finalized development management framework, ADRs ([DEC-TECH-001](docs/adr/DEC-TECH-001-rust-deferred.md), [DEC-REL-001](docs/adr/DEC-REL-001-hybrid-release-strategy.md)), security policy, and `.gitignore` / `.env.example`.
- Established Full Ubuntu 24.04 WSL2 native backend environment (PostgreSQL 16, Redis 7, Go 1.26.1, Python 3.12) alongside Windows 11 Flutter 3.47.5 + Temurin JDK 21 + Android SDK.

## Phase 1 & Early Phase 2 Foundation — Core Service Skeletons & Authentication (Closed — Sprint 2)
- Formally **CLOSED** per `DEC-SPRINT2-CLOSURE` (see [SPRINT_02_CLOSURE_REPORT.md](docs/development/SPRINT_02_CLOSURE_REPORT.md)).
- Initialized `infrastructure/compose.yaml` (PostgreSQL 16 and Redis 7 static orchestration).
- Bootstrapped `services/api` (Go 1.26.1 + Fiber Modular Monolith, `/health`, `/ready`, `goose/v3` SQL migrations `users` & `auth_sessions`, Argon2id, hardened HS256 JWT `iat` & raw-ASCII email validation, atomic `FOR UPDATE` refresh-token rotation, rate limiting).
- Bootstrapped `services/ai-service` (Python 3.12 + FastAPI skeleton, `/health`, `/ready`, `/internal/v1/status` with `X-Internal-API-Key` auth).
- Bootstrapped `apps/mobile` (`com.zidanardi.monetra`, Flutter + Dart + Riverpod + GoRouter Feature-first Clean Architecture shell, Premium Dark Fintech theme, typed `ApiClient`, debug APK compilation).
- Activated `.github/workflows/ci-pr.yml` on GitHub Actions.

## Sprint 2.1 — CI/CD & Repository Hardening (Current — `DEC-SPRINT2.1`)
- Provision ephemeral PostgreSQL 16 (`monetra_test`) and Redis 7 service containers in `api-ci` and enforce zero-skip integration + `-race` execution.
- Automate verified Android debug APK + SHA-256 checksum artifact uploads (`monetra-android-debug-<short-sha>`, 7-day retention) in `mobile-ci`.
- Update pinned GitHub Actions to Node.js 24-compatible SHA pins and document solo-maintainer branch protection recommendations (`DEC-BRANCH-PROTECTION`).

## Phase 2 (Continued) — Core Personal Finance MVP (Planned — Sprint 3+)
- Apply development schema migrations to local `monetra_dev` (`DEC-DEVDB`) and connect mobile authentication flows.
- Accounts, wallets, and transaction ledger (income, expenses, transfers).
- Categories, budgets, and core mobile dashboard.

## Phase 3 — AI Financial Intelligence (Planned)
- Transaction categorization and anomaly/spending pattern insights via `services/ai-service`.
- Cash-flow forecasting and personalized financial recommendations.
- Beta distribution via GitHub Releases and Google Play Internal Testing.

## Phase 4 — Production Hardening & Release (Planned)
- Security audit, distributed Redis rate limiting, performance profiling (including evaluation of whether Rust is ever warranted per `DEC-TECH-001`), and observability.
- Production signed APK (GitHub Releases) and AAB (Google Play Store via approval-gated workflow per `DEC-REL-001`).
