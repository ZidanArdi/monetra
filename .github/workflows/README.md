# MONETRA GitHub Actions CI/CD & Repository Protection Guide

> **Status:** `ci-pr.yml` (**PR Validation CI**) is **active** (`Sprint 2.1`). Production release and Play Store deployment workflows (`release-android.yml`, `deploy-play-store.yml`) remain **planned** per [DEC-REL-001](../../docs/adr/DEC-REL-001-hybrid-release-strategy.md) and are **not** implemented yet.

---

## 1. Active Workflow: `PR Validation CI` (`.github/workflows/ci-pr.yml`)

- **Triggers:** `pull_request` targeting `main` and `push` to `main` (uses `pull_request`, never `pull_request_target`, keeping fork PRs unprivileged and isolated from secrets).
- **Permissions & Concurrency:** Least-privilege `contents: read` at workflow and job levels; `concurrency` cancels superseded in-progress runs per ref; explicit `timeout-minutes` on every job.
- **Immutable Action Pinning (Node.js 24 runtime):**
  - `actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1` (`v7.0.1`, `node24`)
  - `actions/setup-java@d1374f8ac74474200d16ef8ecee22c7ae7a51880` (`v6.3.0`, `node24`)
  - `subosito/flutter-action@65e5822761c45b7f5db6a348c78e39e77e3ff2dc` (`v2.24.0`, `composite`)
  - `actions/upload-artifact@cf430e030ddbb5b0abf93d22962f4752f3646cd9` (`v7.0.2`, `node24`)
  - `actions/setup-go@d8cbb8045d7f43706b9177cceb36c1f91a6644d5` (`v7.1.0`, `node24`)
  - `actions/setup-python@6d4fd22b20465ccc0f7354476588e8df7c9ca0e0` (`v7.1.0`, `node24`)

### Four-Job Pipeline

| Job ID | Status Check Name | Runner & Timeout | Validation & Deliverables |
| :--- | :--- | :--- | :--- |
| `mobile-ci` | `Mobile (Flutter & Android Debug APK)` | `ubuntu-latest` (`25m`) | Temurin JDK `21` + Flutter `3.47.5`, `flutter pub get`, `dart format`, `flutter analyze`, `flutter test`, `flutter build apk --debug`, `aapt` manifest verification, SHA-256 checksum, and `monetra-android-debug-<short-sha>` artifact upload (`7`-day retention). |
| `api-ci` | `Core API (Go + Fiber)` | `ubuntu-latest` (`15m`) | Go `1.26.1` + ephemeral `postgres:16-alpine` (`monetra_test`) and `redis:7-alpine` service containers, `gofmt`, `go vet`, service connectivity pre-check, `CGO_ENABLED=1 go test -race -count=1 -json ./...` verified via `scripts/verify_go_test_json.py`, and `go build ./...`. |
| `ai-service-ci` | `AI Service (Python 3.12 + FastAPI)` | `ubuntu-latest` (`10m`) | Python `3.12`, `ruff check app tests`, `ruff format --check app tests`, and `pytest -v`. |
| `infra-ci` | `Infrastructure (Docker Compose Validation)` | `ubuntu-latest` (`5m`) | Static Compose validation: `docker compose --env-file ../.env.example -f compose.yaml config -q` *(static config validation only, not live container startup)*. |

---

## 2. PostgreSQL & Redis CI Service Isolation & Mandatory Integration Enforcement

- **Ephemeral CI Services (`api-ci`):**
  - `postgres:16-alpine` bound strictly to `127.0.0.1:5432` with healthcheck `pg_isready -U monetra_ci_test -d monetra_test` and disposable CI-only credentials (`monetra_ci_test`). Never uses `monetra_dev` or local/production secrets.
  - `redis:7-alpine` bound strictly to `127.0.0.1:6379` with healthcheck `redis-cli ping`.
- **Zero-Skip Integration & Race Enforcement:**
  - `api-ci` validates `MONETRA_TEST_DATABASE_URL` (must target `monetra_test`, matching `openVerifiedTestPool`'s safety guard) and `MONETRA_TEST_REDIS_URL` (`redis://127.0.0.1:6379/0`) plus live TCP/RESP `PONG` reachability before running tests.
  - Tests run with `CGO_ENABLED=1 go test -race -count=1 -json ./...` and are audited by [`scripts/verify_go_test_json.py`](../../scripts/verify_go_test_json.py), which fails the job if any test fails or if any mandatory integration test (`TestPostgresMigrationsAndRepositoryIntegration`, `TestPostgresAuthLifecycleAndConcurrentRefreshIntegration`, `TestRedisIntegrationAndRecovery`) is skipped.
  - Local developers running `go test ./...` without `MONETRA_TEST_*` set still retain fast unit-only test execution locally.

---

## 3. Android Debug APK Workflow Artifacts

### Artifact Structure & Retention
- **Artifact Name:** `monetra-android-debug-<commit-short-sha>` (7-character Git commit prefix, e.g., `monetra-android-debug-a1b2c3d`).
- **Retention Period:** **`7` days** (temporary development artifact retention).
- **Pre-Upload Verification (`aapt`):** Enforces non-empty file size, `package: name='com.zidanardi.monetra'`, `versionCode='1'`, `versionName='1.0.0'`, `application-label:'MONETRA'`, and `application-debuggable`.
- **Bundled Files (3 files only — zero secrets or `.env` files):**
  1. `app-debug.apk` — Compiled debug APK.
  2. `app-debug.apk.sha256` — Standard SHA-256 checksum file (`<sha256>  app-debug.apk`).
  3. `BUILD_METADATA.txt` — Exact `commit_sha`, `commit_short_sha`, `application_id`, version, byte size, SHA-256 digest, and UTC build timestamp.

### How to Download & Verify the Debug APK
> **Authentication Note:** GitHub requires signing in to a GitHub account to download Actions workflow artifacts (even on public repositories), or using an authenticated `gh` CLI session.

1. **Via GitHub Web UI:**
   - Open https://github.com/ZidanArdi/monetra/actions and select **PR Validation CI**.
   - Click the successful workflow run for the desired branch/commit.
   - Scroll to the **Artifacts** section at the bottom of the run summary page and click **`monetra-android-debug-<short-sha>`** to download the `.zip` archive, then extract it.
2. **Via GitHub CLI (`gh`):**
   ```bash
   gh run download <run-id> -R ZidanArdi/monetra -n monetra-android-debug-<short-sha> -D ./monetra-apk
   ```
3. **Identify Source Commit & Verify SHA-256 Integrity:**
   - Inspect `BUILD_METADATA.txt` (`commit_sha` matches `git rev-parse HEAD` of the tested revision).
   - **Linux / macOS / WSL2:**
     ```bash
     cd ./monetra-apk
     sha256sum -c app-debug.apk.sha256
     ```
   - **Windows PowerShell:**
     ```powershell
     Set-Location .\monetra-apk
     $expected = (Get-Content .\app-debug.apk.sha256).Split(' ')[0].Trim().ToLower()
     $actual   = (Get-FileHash .\app-debug.apk -Algorithm SHA256).Hash.ToLower()
     if ($actual -ne $expected) { throw "SHA-256 mismatch!" } else { "SHA-256 OK: $actual" }
     ```

### Debug Keystore & Distribution Boundary Caveats
- **Ephemeral Debug Keystore Caveat:** Each GitHub-hosted runner generates a fresh ephemeral Android debug keystore (`~/.android/debug.keystore`). Installing a newer CI-built `app-debug.apk` over an existing installation on an Android device may fail with `INSTALL_FAILED_UPDATE_INCOMPATIBLE` — uninstall the previous debug build on the device before installing a new CI debug APK.
- **Strict Distribution Boundary ([DEC-REL-001](../../docs/adr/DEC-REL-001-hybrid-release-strategy.md)):**
  - **Development Distribution (Active):** Untrusted/internal testing via temporary 7-day **GitHub Actions debug APK artifacts** (`ci-pr.yml`).
  - **Production Distribution (Planned — Not Yet Implemented):** Versioned **GitHub Releases** distributing a production-signed release APK alongside an approval-gated **Google Play Store** signed AAB. Note: GitHub Actions and GitHub Releases are CI/CD and client binary distribution mechanisms only — never backend API/AI hosting.

---

## 4. Branch Protection & Ruleset Audit and Recommendation (`DEC-BRANCH-PROTECTION`)

### Current Verified Repository State (Read-Only Audit — 2026-12-29)
- **Visibility & Plan Support:** Public repository (`ZidanArdi/monetra`, owner type `User`, sole admin maintainer `ZidanArdi`). GitHub Free supports classic branch protection and repository rulesets on public repositories.
- **Current Protection Status:** Classic branch protection on `main` is **disabled** (`protected: false`), and `0` repository rulesets exist (`[]`). **No protection settings were modified during Sprint 2.1.**

### Recommended Configuration for Solo-Maintainer Public Fintech Repo (Proposed — Requires PO Approval to Activate)

| Control | Recommended Setting | Solo-Maintainer Rationale & Trade-Off |
| :--- | :--- | :--- |
| **Target Branch** | `main` (default branch) | Protects the primary integration and release trunk. |
| **Require a Pull Request Before Merging** | **Enabled** | Prevents unreviewed direct commits to `main` once daily feature development starts in Sprint 3. |
| **Required Approvals** | **`0` required independent approvals** | **Critical lockout safeguard:** Because `ZidanArdi` is the sole maintainer and GitHub prohibits self-approving one's own PR, requiring `>= 1` approval would permanently block merges unless bypassed. Increase to `>= 1` only after a second maintainer joins. |
| **Require Conversation Resolution** | **Enabled** | Ensures review checklist comments or automated audit notes are resolved before merge. |
| **Require Status Checks to Pass** | **Enabled (`strict: true` — branch up to date)** | Blocks merging broken builds or skipped DB/Redis integration tests. |
| **Exact Required Status Check Names** | 1. `Mobile (Flutter & Android Debug APK)`<br>2. `Core API (Go + Fiber)`<br>3. `AI Service (Python 3.12 + FastAPI)`<br>4. `Infrastructure (Docker Compose Validation)` | Exact check-run names verified from live GitHub Actions API (`commits/HEAD/check-runs`). |
| **Require Linear History** | **Enabled** (Squash or Rebase merge) | Keeps fintech audit history clean and bisectable. |
| **Block Force Pushes** | **Enabled** | Prevents rewriting public commit history on `main`. |
| **Block Branch Deletion** | **Enabled** | Prevents accidental deletion of `main`. |
| **Do Not Allow Bypassing (`enforce_admins`)** | **Keep admin emergency bypass disabled (`enforce_admins: true`) OR use Ruleset with explicit Repository Admin bypass only for incident recovery** | Enforcing checks on admin pushes prevents accidental direct `git push origin main`, while the owner retains repository settings control if GitHub Actions experiences an outage. |

---

## 5. Known Technical Debt & Limitations

See the authoritative register in [docs/development/SPRINT_02_CLOSURE_REPORT.md](../../docs/development/SPRINT_02_CLOSURE_REPORT.md#6-technical-debt--validation-limitations-register) (covering `TD-API-001`..`003`, `TD-AI-001`, `TD-DB-001`, and `TD-VAL-001`).
