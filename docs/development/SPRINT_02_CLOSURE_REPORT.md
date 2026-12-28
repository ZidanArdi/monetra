# Sprint 2 Closure Report & Technical Debt Register

- **Sprint:** Sprint 2 (covering Sprint 1–2 Platform & Authentication Baseline)
- **Phase:** Phase 1 & Early Phase 2 Foundation — Core Infrastructure, Service Skeletons & Hardened Authentication
- **Closure Date:** 2026-12-29
- **Status:** **CLOSED** (`DEC-SPRINT2-CLOSURE` — Product Owner Acceptance: **APPROVED**)
- **Prepared By:** Antigravity (reviewed and accepted by Product Owner)

---

## 1. Sprint Goal

Deliver MONETRA's native Ubuntu 24.04 WSL2 backend runtime (PostgreSQL 16.16, Redis 7.4.12, Go 1.26.1, Python 3.12.3), versioned SQL authentication schema, hardened Argon2id + HS256 JWT + raw-ASCII email authentication API, FastAPI AI service skeleton, Flutter 3.47.5 mobile shell (`com.zidanardi.monetra`) with debug APK compilation, and initial public GitHub CI delivery.

---

## 2. Completed Work (`Done`)

| Deliverable | Component | Verification Evidence |
| :--- | :--- | :--- |
| Full WSL2 native dev infrastructure (`Ubuntu 24.04.5`, `PostgreSQL 16.16`, `Redis 7.4.12`, `Go 1.26.1`, `Python 3.12.3`) | `infrastructure` / WSL2 | Local systemd, loopback bindings (`127.0.0.1`), `SCRAM-SHA-256`, external `0600` env files under `/home/monetra/.config/monetra/` |
| Goose SQL migration `00001_init_auth.sql` (`users`, `auth_sessions`, constraints, indexes, `ON DELETE CASCADE`) | `services/api/migrations` | `up` / `down` / `up` verified against isolated `monetra_test` DB |
| Hardened authentication & session lifecycle (Argon2id `m=65536,t=3,p=2`, HS256 JWT with mandatory numeric `iat`, raw-ASCII email policy, `FOR UPDATE` concurrent refresh rotation, rate limiter, `/health` & `/ready`) | `services/api` | `gofmt`, `go vet`, `go build`, `go test -race -count=1 -v ./...` (`22/22` local tests, `0` races, `0` skips), 15-case live HTTP smoke matrix, 4-state PG/Redis readiness matrix |
| Python 3.12 + FastAPI AI service foundation (`/health`, `/ready`, `/internal/v1/status` with isolated `create_app(Settings)`) | `services/ai-service` | `pip check`, `ruff check`, `ruff format --check`, `pytest -v` (`5/5` passed), live Uvicorn smoke check |
| Flutter mobile foundation (`com.zidanardi.monetra`, Riverpod, GoRouter, Premium Dark Fintech theme, `ApiClient`, debug APK) | `apps/mobile` | `dart format`, `flutter analyze`, `flutter test` (`3/3` passed), `flutter build apk --debug` + `aapt` metadata verification (`1.0.0+1`, debuggable) |
| Initial public Git delivery & remote CI baseline (`120` files across 2 commits) | `.github/workflows/ci-pr.yml` / Git | Commits `5706099082faa47f68020cb847dc7b13c1de285a` and `845a6387ac9cc12174543227b335a5e78faa182b`; GitHub Actions run `52343589205` (`4/4` jobs `success`, with `3` Go DB/Redis integration tests skipped remotely prior to Sprint 2.1) |

---

## 3. Verified Commit Baseline

All commit hashes verified via `git rev-parse` and GitHub REST API (`repos/ZidanArdi/monetra/commits`):

| Commit Role | Short SHA | Exact 40-Character Hexadecimal SHA | Parent SHA | Subject |
| :--- | :--- | :--- | :--- | :--- |
| Repository Foundation | `8a48c6c` | `8a48c6c6f472814c958c37c1851c690a0d9d2047` | *(root commit)* | `chore: initialize MONETRA repository foundation` |
| Sprint 1–2 Platform Baseline | `5706099` | `5706099082faa47f68020cb847dc7b13c1de285a` | `8a48c6c6f472814c958c37c1851c690a0d9d2047` | `feat: add Sprint 1-2 platform foundation and hardened authentication` |
| Sprint 1–2 Setup & Dev Guides | `845a638` | `845a6387ac9cc12174543227b335a5e78faa182b` | `5706099082faa47f68020cb847dc7b13c1de285a` | `docs: update MONETRA Sprint 1-2 setup and development guides` |

---

## 4. Product Owner Decisions Recorded at Closure

- **`DEC-SPRINT2-CLOSURE`:** Sprint 2 is formally **CLOSED** with documented non-blocking technical debt and validation limitations.
- **`DEC-SPRINT2.1`:** Authorize **Sprint 2.1 — CI/CD and Repository Hardening** prior to starting Sprint 3 (provision ephemeral PostgreSQL 16 and Redis 7 CI service containers, enforce non-skipped Go integration + `-race` tests in remote CI, automate debug APK artifact upload with SHA-256 checksum, resolve Node.js 20 GitHub Action deprecations, and audit branch protection).
- **`DEC-DEVDB`:** Defer schema migration of the local `monetra_dev` database until **Sprint 3** (`monetra_dev` remains unmigrated during Sprint 2.1; all automated testing targets `monetra_test` or ephemeral CI containers).
- **`DEC-BRANCH-PROTECTION`:** Audit GitHub branch protection and repository rulesets and document a solo-maintainer fintech recommendation without activating or modifying repository protection settings until separately approved by the Product Owner.
- Preserved architectural ADRs: [DEC-REL-001](../adr/DEC-REL-001-hybrid-release-strategy.md) (Hybrid Release Strategy) and [DEC-TECH-001](../adr/DEC-TECH-001-rust-deferred.md) (Rust Deferred).

---

## 5. Quality, Security & Historical CI/CD Evidence

- **Local Regression (Sprint 2 Closure Baseline):**
  - Go (`services/api` on Ubuntu 24.04 WSL2): `gofmt`, `go vet`, `go build`, and `CGO_ENABLED=1 go test -race -count=1 -v ./...` passed (`22/22` tests across `8` test packages, `0` skips, `0` data races).
  - Python (`services/ai-service` on Ubuntu 24.04 WSL2): `pip check`, `ruff check .`, `ruff format --check app tests`, and `pytest -v` passed (`5/5` tests; `1` non-blocking upstream `StarletteDeprecationWarning`).
  - Flutter (`apps/mobile` on Windows 11, Temurin JDK 21): `dart format`, `flutter analyze`, `flutter test` (`3/3` tests), and `flutter build apk --debug` passed (`com.zidanardi.monetra`, `1.0.0+1`, debuggable).
- **Historical Remote CI Run (`52343589205` on commit `845a6387ac9cc12174543227b335a5e78faa182b`):**
  - URL: https://github.com/ZidanArdi/monetra/actions/runs/52343589205
  - All `4` jobs (`mobile-ci`, `api-ci`, `ai-service-ci`, `infra-ci`) succeeded, **with documented Sprint 2 limitation**: `api-ci` ran `19` unit/HTTP tests and skipped `3` live PostgreSQL/Redis integration tests (`TestPostgresMigrationsAndRepositoryIntegration`, `TestPostgresAuthLifecycleAndConcurrentRefreshIntegration`, `TestRedisIntegrationAndRecovery`) because service containers were not yet configured in `ci-pr.yml` (addressed in Sprint 2.1).
- **Security Hygiene:** Public-repository audit confirmed zero committed `.env` files, credentials, signing keys, APKs, or personal/financial data.

---

## 6. Technical Debt & Validation Limitations Register

| ID | Item & Location | Current Impact | Risk | Proposed Future Resolution | Target |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `TD-API-001` | **In-memory auth rate limiter** (`services/api/internal/auth/delivery/middleware.go` — `NewAuthRateLimiter`) | Rate-limit counters live in Fiber process memory (`1s` window granularity) and reset on restart. | Multi-replica deployments would not share rate-limit state across instances. | Implement Redis-backed distributed rate limiting using `REDIS_URL` (`go-redis`) with safe fallback/fail-closed policy. | Future Backend Hardening Sprint |
| `TD-API-002` | **Syntactic-only Punycode validation** (`services/api/internal/auth/service/service.go` — `isValidEmail`) | Validates ASCII LDH labels and `xn--` length bounds without RFC 5891/5892 Bootstring decoding or DNS lookup. | Syntactically valid `xn--` labels that do not decode to valid IDNA Unicode or lack MX records pass format check until email verification exists. | Add `golang.org/x/net/idna` `Lookup.ToASCII` validation (with dependency approval) alongside email verification workflow. | Future Auth Enhancement Sprint |
| `TD-API-003` | **Duplicate JSON JWT claim keys** (`services/api/internal/auth/security/jwt.go` — `accessTokenClaims`) | Go `encoding/json` uses sequential last-key-wins unmarshaling when duplicate `"iat"` keys exist in raw JSON. | Low risk because payloads must carry a valid server `HS256` HMAC signature (`API_JWT_SECRET`); external callers cannot forge tokens. | Reject duplicate JSON keys using a token-streaming `json.Decoder` check during claim parsing. | Future Security Hardening |
| `TD-CI-001` | **Remote CI PostgreSQL/Redis integration gap** (`.github/workflows/ci-pr.yml` — `api-ci`) | Sprint 2 remote CI skipped `3` live DB/Redis tests. | Regressions in SQL queries, migrations, or Redis wiring could pass remote PR checks if not run locally. | Provision `postgres:16-alpine` (`monetra_test`) and `redis:7-alpine` service containers and enforce zero skipped integration tests + `-race`. | **Sprint 2.1** (`DEC-SPRINT2.1`) |
| `TD-CI-002` | **Missing CI debug APK artifact upload** (`.github/workflows/ci-pr.yml` — `mobile-ci`) | Sprint 2 `mobile-ci` compiled `app-debug.apk` without publishing a downloadable workflow artifact. | Testers cannot download CI-built debug APKs + SHA-256 checksums directly from Actions runs. | Verify APK metadata/SHA-256 and upload `monetra-android-debug-<short-sha>` (`7`-day retention) via `actions/upload-artifact`. | **Sprint 2.1** (`DEC-SPRINT2.1`) |
| `TD-CI-003` | **GitHub Actions Node.js 20 runtime deprecation notices** (`.github/workflows/ci-pr.yml`) | Sprint 2 SHA pins for `checkout@v4`, `setup-java@v4`, `setup-go@v5`, `setup-python@v5` targeted `node20` (forced onto `node24`). | Future runner removal of `node20` compatibility shim could break CI workflows. | Upgrade official `actions/*` SHA pins to verified `node24` releases (`checkout@v7.0.1`, `setup-java@v6.3.0`, `setup-go@v7.1.0`, `setup-python@v7.1.0`, `upload-artifact@v7.0.2`). | **Sprint 2.1** (`DEC-SPRINT2.1`) |
| `TD-GOV-001` | **Unprotected `main` branch** (GitHub Repository Settings) | `main` currently has `protected: false` and `0` rulesets. | Accidental direct force-push, branch deletion, or unvalidated merge could affect `main`. | Audit settings and prepare a solo-maintainer branch protection / ruleset configuration requiring all `4` CI status checks without locking out the owner. | **Sprint 2.1** audit (`DEC-BRANCH-PROTECTION`); activation gated on PO approval |
| `TD-AI-001` | **Starlette/httpx test-client deprecation warning** (`services/ai-service` test venv — `fastapi/testclient.py:1`) | `pytest` emits `StarletteDeprecationWarning: Using httpx with starlette.testclient is deprecated; install httpx2 instead`. | Test-only warning; zero runtime impact today, but a future major Starlette upgrade may drop `httpx` `0.x` support in `TestClient`. | Track upstream FastAPI/Starlette `TestClient` release alignment during a scheduled dependency maintenance update. | Future Dependency Maintenance |
| `TD-DB-001` | **Unmigrated local `monetra_dev` database** (WSL2 PostgreSQL 16 `monetra_dev`) | `monetra_dev` currently has `0` tables; all automated migrations/tests use `monetra_test`. | Local interactive API testing against `monetra_dev` requires applying `cmd/migrate up` first. | Apply `go run ./cmd/migrate up` against `monetra_dev` once feature development begins. | **Sprint 3** (`DEC-DEVDB`) |
| `TD-VAL-001` | **Unexecuted Android device/emulator & live Docker Compose runtime checks** (`apps/mobile`, `infrastructure/compose.yaml`) | Debug APK was verified statically via `aapt` and CI compilation (no physical device/emulator attached); Compose was validated via `docker compose config -q` while native WSL2 ran live PG16/Redis7. | Device-specific Android runtime UI issues or Docker Desktop volume/network quirks are not yet exercised end-to-end. | Execute on-device/emulator Android smoke test when connecting mobile UI to auth API; run live Docker Compose stack when container workflow is exercised. | Sprint 3+ Mobile/Infra Integration |

---

## 7. Retrospective Notes

- **What went well:** Native Ubuntu 24.04 WSL2 infrastructure eliminated Windows Docker Desktop blockers while enabling fast, race-tested (`go test -race`) PostgreSQL 16 and Redis 7 integration testing and clean 2-commit public Git delivery.
- **What to improve:** Remote CI should execute the exact same PostgreSQL, Redis, and `-race` integration checks as local WSL2 and publish downloadable debug APK artifacts with SHA-256 verification.
- **Action items:** Execute **Sprint 2.1** (`DEC-SPRINT2.1`) immediately before Sprint 3 feature work.
