# GitHub Actions CI/CD Design (Planned)

> **Status:** Preparation only. No active `.yml` workflow files are enabled yet because application source files (`apps/mobile`, `services/api`, `services/ai-service`), `Dockerfile`s, and Android release signing keystores do not exist yet.

## Planned Workflows

| Workflow | Trigger | Purpose |
| :--- | :--- | :--- |
| `ci-pr.yml` | `pull_request` (and `push` to `main`) | Path-filtered validation: `flutter analyze` & `flutter test`, `go test ./...` & `go build`, `pytest` (Python 3.12), and `docker build` validation. |
| `release-android.yml` | `push` tags `v*.*.*` | Build signed Android **APK** (mandatory deliverable) and **AAB** (Google Play artifact), publish APK to GitHub Releases. |
| `deploy-play-store.yml` | Manual `workflow_dispatch` / tag with **GitHub Environment approval gate** | Upload AAB to Google Play Console after explicit Product Owner approval. |

## Security & Permissions Rules

1. **Least-Privilege `permissions`:** Every workflow must declare explicit `permissions:` (default `contents: read`; `contents: write` only in the tag-triggered release job).
2. **Fork Pull Request Isolation:** Never expose repository secrets (`ANDROID_KEYSTORE_BASE64`, `KEYSTORE_PASSWORD`, `KEY_ALIAS`, `KEY_PASSWORD`, `PLAY_SERVICE_ACCOUNT_JSON`) to `pull_request` triggers from forks. Use `pull_request` (not `pull_request_target`) for untrusted PR checks.
3. **Action Version Verification Required:** Before activating any workflow YAML, verify and pin exact action versions (prefer commit SHAs or verified major tags) for:
   - `actions/checkout` — *requires version verification before activation*
   - `subosito/flutter-action` — *requires version verification before activation*
   - `actions/setup-go` — *requires version verification before activation*
   - `actions/setup-python` — *requires version verification before activation*
   - `actions/setup-java` — *requires version verification & JDK 17/21 alignment with AGP*
   - `docker/setup-buildx-action` — *requires version verification before activation*
   - `softprops/action-gh-release` (or `gh release create`) — *requires version verification before activation*

## Prerequisites Before Enabling Workflows

1. Initialize `apps/mobile`, `services/api`, `services/ai-service`, and `infrastructure` Dockerfiles.
2. Confirm Android Gradle Plugin (AGP) and Gradle versions to lock JDK 17 or JDK 21 in both local dev and CI.
3. Generate the release keystore securely offline and store signing secrets in GitHub Repository/Environment Secrets.
4. Configure a protected GitHub Environment (e.g., `production`) with required reviewers for Play Store publication.
