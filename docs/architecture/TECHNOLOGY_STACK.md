# MONETRA Technology Stack

## 1. Approved Production Stack

| Layer | Technology | Status | Notes |
| :--- | :--- | :--- | :--- |
| **Mobile Framework** | Flutter + Dart | **Approved** | Cross-platform mobile client (`apps/mobile`) |
| **Mobile State Management** | Riverpod | **Approved** | Declarative, testable state management |
| **Mobile Navigation** | GoRouter | **Approved** | Declarative routing |
| **Core Backend** | Go + Fiber | **Approved** | Modular Monolith (`services/api`) |
| **AI / ML Service** | Python 3.12 + FastAPI | **Approved** | Dedicated AI service (`services/ai-service`) |
| **Primary Database** | PostgreSQL | **Approved** | Relational financial ledger & transactional storage |
| **Cache / Ephemeral Store** | Redis | **Approved** | Caching, rate limiting, and transient state |
| **Containerization** | Docker & Docker Compose | **Approved** | Local orchestration and reproducible builds |
| **CI/CD & Release** | GitHub Actions | **Approved** | CI, build, test, and HYBRID release artifact generation |
| **Systems Language (Rust)** | Rust | **DEFERRED** | Excluded from initial stack; see [DEC-TECH-001](../adr/DEC-TECH-001-rust-deferred.md) |

## 2. Governance Rules

- Do **not** introduce additional frameworks, state managers, ORMs, or languages without documented justification and explicit Product Owner approval.
- Do **not** introduce Rust components or FFI bridges unless a future ADR approves it based on measurable profiling evidence.

## 3. Environment Notes (Audit-Reported)

The Sprint 1 environment audit reported the following local Windows 11 observations (not yet remediated):
- Flutter/Dart and Go are installed.
- Python 3.12 is installed alongside Python 3.13 (default `python` resolves to 3.13; use `py -3.12` explicitly).
- Docker Engine is not running; Android `cmdline-tools` and SDK environment variables are not configured; current `JAVA_HOME` is JDK 24 (JDK 17/21 selection deferred until AGP/Gradle versions are known).
