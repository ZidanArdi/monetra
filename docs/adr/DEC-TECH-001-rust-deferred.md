# DEC-TECH-001: Defer Adoption of Rust

- **Status:** Accepted (Approved)
- **Date:** 2026-12-20
- **Decision Makers:** Project Owner (Product Owner), Architecture Review

## Context

MONETRA's approved core stack uses Flutter + Dart (mobile), Go + Fiber (core backend), and Python 3.12 + FastAPI (AI service). Introducing Rust into the initial stack (e.g., for backend modules or Flutter FFI) was evaluated against delivery speed, team cognitive load, and build/CI complexity on Windows 11 and GitHub Actions.

## Decision

1. **Rust adoption is DEFERRED.**
2. **Rust is NOT part of the initial production stack** for MONETRA.
3. Do not introduce Rust crates, Cargo workspaces, or Flutter-Rust FFI bridges during Phase 1 or initial MVP delivery.

## Consequences

- **Positive:** Faster onboarding, simpler CI/CD pipelines, fewer cross-compilation toolchains to maintain on Windows 11 and GitHub Actions.
- **Negative / Trade-off:** Compute-heavy workloads rely on Go and Python native/C-backed libraries unless a bottleneck is proven.

## Reconsideration Criteria

Rust may only be reconsidered if **both** of the following are satisfied:
1. **Measurable profiling evidence** demonstrates a concrete performance or memory bottleneck in Go or Python that cannot be reasonably resolved within the approved stack.
2. A **new ADR** is formally proposed, reviewed, and approved by the Product Owner.
