# Scripts (`scripts`)

Developer verification and CI helper utilities for MONETRA:

- `verify_go_test_json.py` — Parses `go test -json` event streams in CI and local verification to report exact discovered/executed/passed/failed/skipped top-level test counts and fail the build if any test fails or if any mandatory PostgreSQL/Redis integration test (`TestPostgresMigrationsAndRepositoryIntegration`, `TestPostgresAuthLifecycleAndConcurrentRefreshIntegration`, `TestRedisIntegrationAndRecovery`) is skipped. Supports `--self-test`.
