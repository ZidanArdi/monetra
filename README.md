# MONETRA

**AI-Powered Personal Finance Intelligence Ecosystem**

> **Repository Status:** Phase 0 (Foundation Preparation). This repository currently contains the monorepo structure, documentation, ADRs, security hygiene, and GitHub templates. Application source code is not implemented yet.

## Overview

MONETRA is a Modular Monolith personal finance platform built with Feature-first Clean Architecture:

- **Mobile (`apps/mobile`):** Flutter + Dart, Riverpod, GoRouter *(planned)*
- **Core API (`services/api`):** Go + Fiber Modular Monolith *(planned)*
- **AI Service (`services/ai-service`):** Python 3.12 + FastAPI *(planned)*
- **Data & Cache (`infrastructure`):** PostgreSQL, Redis, Docker *(planned)*
- **CI/CD & Release (`.github/workflows`):** GitHub Actions with HYBRID release strategy *(planned)*

## Repository Structure

```text
monetra/
├── apps/
│   └── mobile/          # Flutter mobile client (planned)
├── services/
│   ├── api/             # Go + Fiber core backend (planned)
│   └── ai-service/      # Python 3.12 + FastAPI AI service (planned)
├── packages/
│   └── shared/          # Shared schemas & API contracts (planned)
├── infrastructure/      # Docker, PostgreSQL, Redis setup (planned)
├── docs/
│   ├── architecture/    # System architecture & approved tech stack
│   ├── development/     # Scrum framework, DoR, DoD, sprint template
│   ├── adr/             # Architecture Decision Records
│   └── security/        # Security & secret hygiene policy
├── scripts/             # Automation & developer helper scripts (planned)
├── .github/             # Issue/PR templates & planned CI/CD workflows
├── .gitignore
├── .env.example
├── ROADMAP.md
└── README.md
```

## Key Documentation

- [System Architecture](docs/architecture/SYSTEM_ARCHITECTURE.md)
- [Technology Stack](docs/architecture/TECHNOLOGY_STACK.md)
- [Development Management Framework](docs/development/DEVELOPMENT_MANAGEMENT_FRAMEWORK.md)
- [Definition of Ready](docs/development/DEFINITION_OF_READY.md) | [Definition of Done](docs/development/DEFINITION_OF_DONE.md)
- [ADR: Rust Deferred (DEC-TECH-001)](docs/adr/DEC-TECH-001-rust-deferred.md)
- [ADR: Hybrid Release Strategy (DEC-REL-001)](docs/adr/DEC-REL-001-hybrid-release-strategy.md)
- [Security Policy](docs/security/SECURITY_POLICY.md)
- [Roadmap](ROADMAP.md)
