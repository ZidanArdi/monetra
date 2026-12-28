# MONETRA AI Service (`services/ai-service`)

## Purpose
Internal Python 3.12 + FastAPI service for MONETRA AI intelligence. Currently provides the Sprint 1 foundation: centralized configuration, structured JSON logging, Pydantic schemas, `GET /health`, `GET /ready`, and `X-Internal-API-Key` authentication (`GET /internal/v1/status`).

## Technology
- Python `3.12` (invoke explicitly with `py -3.12` on Windows 11)
- FastAPI + Uvicorn + Pydantic
- Pytest + Ruff

## Required Environment Variables
See root [`.env.example`](../../.env.example):
- `APP_ENV` (`development` | `production`)
- `AI_SERVICE_HOST`, `AI_SERVICE_PORT` (default `0.0.0.0:8000`)
- `LOG_LEVEL` (default `info`)
- `AI_INTERNAL_API_KEY` (**required** in `production`; missing key fails safely at startup)

## Local Setup, Run & Test Commands
```powershell
cd D:\Monetra\services\ai-service
py -3.12 -m venv .venv
.\.venv\Scripts\pip.exe install -r requirements-dev.txt
.\.venv\Scripts\ruff.exe check app tests
.\.venv\Scripts\ruff.exe format --check app tests
.\.venv\Scripts\pytest.exe -v
.\.venv\Scripts\uvicorn.exe app.main:app --host 0.0.0.0 --port 8000
```
