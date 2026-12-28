import pytest
from fastapi.testclient import TestClient

from app.core.config import Settings, load_settings
from app.main import create_app


def test_health_endpoint():
    app = create_app(
        Settings(
            app_env="development",
            host="127.0.0.1",
            port=8000,
            log_level="INFO",
            internal_api_key="",
        )
    )
    client = TestClient(app)
    resp = client.get("/health")
    assert resp.status_code == 200
    assert resp.json() == {"status": "ok", "service": "monetra-ai-service"}


def test_ready_endpoint_reports_auth_flag():
    app = create_app(
        Settings(
            app_env="development",
            host="127.0.0.1",
            port=8000,
            log_level="INFO",
            internal_api_key="",
        )
    )
    client = TestClient(app)
    resp = client.get("/ready")
    assert resp.status_code == 200
    assert resp.json()["internal_auth_configured"] is False


def test_production_requires_internal_api_key(monkeypatch):
    monkeypatch.setenv("APP_ENV", "production")
    monkeypatch.delenv("AI_INTERNAL_API_KEY", raising=False)
    with pytest.raises(ValueError, match="AI_INTERNAL_API_KEY"):
        load_settings()


def test_internal_status_requires_valid_key(monkeypatch):
    monkeypatch.setenv("APP_ENV", "development")
    monkeypatch.setenv("AI_INTERNAL_API_KEY", "test-internal-key")
    client = TestClient(create_app())

    unauth = client.get("/internal/v1/status")
    assert unauth.status_code == 401

    wrong = client.get("/internal/v1/status", headers={"X-Internal-API-Key": "wrong"})
    assert wrong.status_code == 401

    ok = client.get("/internal/v1/status", headers={"X-Internal-API-Key": "test-internal-key"})
    assert ok.status_code == 200
    assert ok.json()["status"] == "ok"


def test_injected_settings_isolated_from_environment(monkeypatch):
    monkeypatch.setenv("APP_ENV", "development")
    monkeypatch.setenv("AI_INTERNAL_API_KEY", "env-key-should-not-override-injected-settings")

    unconfigured_client = TestClient(
        create_app(
            Settings(
                app_env="development",
                host="127.0.0.1",
                port=8000,
                log_level="INFO",
                internal_api_key="",
            )
        )
    )
    ready_resp = unconfigured_client.get("/ready")
    assert ready_resp.status_code == 200
    assert ready_resp.json()["internal_auth_configured"] is False

    status_unconfigured = unconfigured_client.get(
        "/internal/v1/status",
        headers={"X-Internal-API-Key": "env-key-should-not-override-injected-settings"},
    )
    assert status_unconfigured.status_code == 503

    configured_client = TestClient(
        create_app(
            Settings(
                app_env="development",
                host="127.0.0.1",
                port=8000,
                log_level="INFO",
                internal_api_key="injected-secret-key",
            )
        )
    )
    assert configured_client.get("/ready").json()["internal_auth_configured"] is True
    assert (
        configured_client.get(
            "/internal/v1/status",
            headers={"X-Internal-API-Key": "env-key-should-not-override-injected-settings"},
        ).status_code
        == 401
    )
    assert (
        configured_client.get(
            "/internal/v1/status",
            headers={"X-Internal-API-Key": "injected-secret-key"},
        ).status_code
        == 200
    )
