# DEC-REL-001: Hybrid Release Strategy

- **Status:** Accepted (Approved)
- **Date:** 2026-12-20
- **Decision Makers:** Project Owner (Product Owner), DevOps & Architecture Review

## Context

MONETRA needs a reliable, low-overhead build and distribution pipeline for Android mobile artifacts without requiring external VPS infrastructure for binary hosting, while preserving strict governance for Google Play Store production releases.

## Decision

MONETRA adopts a **HYBRID release strategy**:

1. **GitHub Actions** manages CI, automated tests, static analysis, and release artifact generation.
2. **GitHub Releases** distributes downloadable **Android APK** files (no external VPS or custom hosting required).
3. **Android APK** is a **mandatory release deliverable** for direct distribution and testing.
4. **Android AAB** (Android App Bundle) is the **production Google Play Store artifact**.
5. **Signing credentials** (keystore, passwords, Play service account JSON) must be stored exclusively in **GitHub Secrets** and never committed to the repository.
6. **Production publication** (Google Play Store) requires a **separate approval-gated process** (GitHub Environment protection with Product Owner approval).

## Release Stages

| Stage | Artifact | Distribution Channel | Gate |
| :--- | :--- | :--- | :--- |
| **1. Development** | Debug APK | Local / CI artifacts | Automated PR/branch build |
| **2. Internal Testing** | Signed Release APK | GitHub Releases (pre-release) / internal | Tag or manual trigger |
| **3. Beta** | Signed APK / AAB | GitHub Releases & Play Internal Testing | Tag release |
| **4. Production** | Signed APK + Signed AAB | GitHub Releases (APK) + Google Play Store (AAB) | **Explicit Product Owner approval gate** |

## Implementation Guardrail

Actual Gradle/CI signing configuration must **not** be implemented until the release keystore has been securely generated and stored in GitHub Secrets.
