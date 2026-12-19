# MONETRA Development Management Framework

## 1. Methodology

MONETRA follows **Agile with Lightweight Scrum**, organized around **phase-based development** and **one-week sprints**.

- **Work Breakdown Hierarchy:** `Epic → Story → Task → Subtask`
- **Source of Truth:** GitHub Issues and GitHub Projects (`ZidanArdi/monetra`).
  - *Note:* GitHub Issues and Projects are the designated tracking system once the GitHub repository is created and initialized; none are claimed to exist prior to repository setup.

## 2. Roles and Responsibilities

| Role | Owner | Responsibilities |
| :--- | :--- | :--- |
| **Product Owner & Final Approval Authority** | User (Project Owner) | Prioritizes backlog, approves scope, architecture decisions, and production releases. |
| **Planning, Architecture, Review & Guidance** | ChatGPT | Assists with sprint planning, system architecture design, technical review, and guidance. |
| **Implementation & Technical Verification** | Antigravity | Executes technical implementation, repository tasks, testing, and verification. |

## 3. One-Week Sprint Cycle

| Day | Ceremony / Activity | Focus |
| :--- | :--- | :--- |
| **Day 1** | Sprint Planning | Select `Ready` items from Backlog, confirm acceptance criteria, and lock sprint scope. |
| **Days 2–5** | Implementation | Build features/tasks per Feature-first Clean Architecture, write tests, open PRs. |
| **Day 6** | Integration & Testing | End-to-end integration verification, static analysis, and build checks. |
| **Day 7** | Review & Retrospective | Demo completed work to Product Owner, produce Sprint Report, and capture improvements. |

## 4. GitHub Status Workflow

All tracked work items move through the following board statuses:

`Backlog → Ready → In Progress → In Review → Testing → Done`

- **Backlog:** Captured idea or upcoming Epic/Story/Task; not yet refined.
- **Ready:** Meets the [Definition of Ready](./DEFINITION_OF_READY.md) and is eligible for Sprint Planning.
- **In Progress:** Actively being implemented by Antigravity or contributor.
- **In Review:** Pull request opened and awaiting code/architecture review.
- **Testing:** Merged or staged for integration, QA, and verification checks.
- **Done:** Meets the [Definition of Done](./DEFINITION_OF_DONE.md) and accepted by Product Owner.
