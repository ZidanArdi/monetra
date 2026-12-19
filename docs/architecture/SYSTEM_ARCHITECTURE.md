# MONETRA System Architecture

> **Status:** Approved architectural blueprint. Implementation has not started yet (Phase 0 foundation).

## 1. Architectural Style

MONETRA is designed as a **Modular Monolith** core backend paired with a dedicated **Python AI service** and a **cross-platform Flutter mobile client**, all organized using **Feature-first Clean Architecture**.

```
+-----------------------+
|   apps/mobile         |
|  Flutter + Dart       |
|  Riverpod + GoRouter  |
+-----------+-----------+
            | HTTPS / JSON
            v
+-----------------------+        +------------------------+
|   services/api        |------->|  services/ai-service   |
|  Go + Fiber           | HTTP   |  Python 3.12 + FastAPI |
|  (Modular Monolith)   |        |  (AI / ML Intelligence)|
+-----+-----------+-----+        +------------------------+
      |           |
      v           v
+-----------+ +-----------+
| PostgreSQL| |   Redis   |
+-----------+ +-----------+
```

## 2. Component Responsibilities

| Component | Path | Responsibility |
| :--- | :--- | :--- |
| **Mobile Client** | `apps/mobile` | User interface, offline-friendly presentation state, navigation (`GoRouter`), and state management (`Riverpod`) structured by feature (`domain`, `data`, `presentation`). |
| **Core Backend** | `services/api` | Modular Monolith in Go + Fiber owning authentication, accounts, transactions, budgets, persistence, and orchestration. Feature modules communicate through well-defined internal interfaces. |
| **AI Service** | `services/ai-service` | Python 3.12 + FastAPI service dedicated to transaction categorization, anomaly detection, forecasting, and personal finance intelligence. |
| **Shared Contracts** | `packages/shared` | Shared API schemas, OpenAPI/JSON contracts, and cross-service specifications (planned). |
| **Infrastructure** | `infrastructure` | Docker Compose definitions, database/cache configuration, and local/CI containerization assets (planned). |

## 3. Code Organization: Feature-first Clean Architecture

Each application/service organizes code by **business feature** first, and **Clean Architecture layers** inside each feature:
- `domain/` — Entities, value objects, repository interfaces, use cases (no framework/DB dependencies).
- `data/` — Repository implementations, DTOs, remote/local data sources.
- `presentation/` (mobile) or `delivery/` (backend) — UI widgets/Riverpod providers or Fiber HTTP handlers.

## 4. Deferred & Unresolved Items

- **Rust:** Deferred per [DEC-TECH-001](../adr/DEC-TECH-001-rust-deferred.md).
- **JDK Version for Android Builds:** Pending selection between JDK 17 and JDK 21 until Flutter/Android Gradle Plugin (AGP) and Gradle versions are established in Phase 1.
