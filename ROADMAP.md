# MONETRA Product & Engineering Roadmap

> **Note:** This roadmap outlines the approved phase-based delivery plan for MONETRA. Phases beyond Phase 0 are **planned** and have not been implemented yet.

## Phase 0 — Repository & Environment Foundation (Current)
- Establish monorepo directory structure (`apps/`, `services/`, `packages/`, `infrastructure/`, `docs/`, `scripts/`, `.github/`).
- Finalize development management framework, ADRs, security policy, and `.gitignore` / `.env.example`.
- Resolve local Windows 11 environment prerequisites (Docker Engine, Android `cmdline-tools` + licenses, `ANDROID_HOME`, JDK 17/21 alignment with AGP, GitHub repo initialization).

## Phase 1 — Core Infrastructure & Service Skeletons (Planned)
- Initialize `infrastructure/` (Docker Compose for PostgreSQL and Redis).
- Bootstrap `services/api` (Go + Fiber Modular Monolith skeleton, health checks, config, migrations).
- Bootstrap `services/ai-service` (Python 3.12 + FastAPI skeleton, health checks).
- Bootstrap `apps/mobile` (Flutter + Dart + Riverpod + GoRouter Feature-first Clean Architecture skeleton).
- Activate PR validation CI workflows in `.github/workflows/`.

## Phase 2 — Core Personal Finance MVP (Planned)
- User authentication & session security.
- Accounts, wallets, and transaction ledger (income, expenses, transfers).
- Categories, budgets, and core mobile dashboard.
- Development & internal testing APK builds via GitHub Actions.

## Phase 3 — AI Financial Intelligence (Planned)
- Transaction categorization and anomaly/spending pattern insights via `services/ai-service`.
- Cash-flow forecasting and personalized financial recommendations.
- Beta distribution via GitHub Releases and Google Play Internal Testing.

## Phase 4 — Production Hardening & Release (Planned)
- Security audit, performance profiling (including evaluation of whether Rust is ever warranted per `DEC-TECH-001`), and observability.
- Production signed APK (GitHub Releases) and AAB (Google Play Store via approval-gated workflow per `DEC-REL-001`).
