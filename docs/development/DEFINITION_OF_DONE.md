# Definition of Done (DoD)

A Story, Task, or Sprint Deliverable is **Done** only when all of the following criteria are verified:

1. **Acceptance Criteria Met:** All acceptance criteria defined in the GitHub Issue are satisfied and verified.
2. **Architecture Compliance:** Implementation adheres to Modular Monolith boundaries and Feature-first Clean Architecture.
3. **Code Quality & Static Analysis:**
   - Flutter/Dart: `flutter analyze` passes with zero errors.
   - Go: `go vet ./...` and `go build ./...` succeed.
   - Python 3.12: Linting/type checks pass cleanly.
4. **Automated Tests Passing:** Unit and integration tests for all touched modules pass locally (and in CI once workflows are active).
5. **Security & Hygiene Verified:**
   - No `.env`, API keys, tokens, keystores, or real financial/PII data committed.
   - `.gitignore` and `.env.example` updated if new environment variables were introduced.
6. **Documentation Updated:** Relevant architecture docs, ADRs, or module READMEs updated to reflect actual behavior.
7. **Reviewed & Accepted:** Pull request reviewed, merged via clean history, and accepted by the Product Owner.
