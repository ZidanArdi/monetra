# Definition of Ready (DoR)

A Story or Task is **Ready** to enter a MONETRA sprint only when all of the following criteria are met:

1. **Clear Scope & Hierarchy:** Linked to a parent Epic/Story (where applicable) and sized to fit within a single 1-week sprint.
2. **Approved Stack Alignment:** Uses only the approved MONETRA technology stack (Flutter/Dart/Riverpod/GoRouter, Go/Fiber, Python 3.12/FastAPI, PostgreSQL, Redis, Docker). Any new dependency or framework deviation has explicit approval.
3. **Unambiguous Acceptance Criteria:** Specific, testable acceptance criteria are written in the GitHub Issue.
4. **Dependencies & Blockers Identified:** External blockers (e.g., environment setup, API contracts, signing secrets) are documented or resolved.
5. **Security & Privacy Check:** Any handling of financial data, PII, or credentials is identified and scoped per [SECURITY_POLICY.md](../security/SECURITY_POLICY.md).
6. **Product Owner Alignment:** Prioritized by the Product Owner for the upcoming sprint.
