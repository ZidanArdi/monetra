import os
from dataclasses import dataclass


@dataclass(frozen=True)
class Settings:
    """Centralized configuration for the MONETRA AI Service."""

    app_env: str
    host: str
    port: int
    log_level: str
    internal_api_key: str

    @property
    def is_production(self) -> bool:
        return self.app_env.lower() == "production"

    def validate(self) -> None:
        if not (1 <= self.port <= 65535):
            raise ValueError("AI_SERVICE_PORT must be between 1 and 65535")
        if self.is_production and not self.internal_api_key:
            raise ValueError("AI_INTERNAL_API_KEY is required in production mode")


def load_settings() -> Settings:
    """Load and validate settings from environment variables."""
    app_env = os.getenv("APP_ENV", "development").strip() or "development"
    host = os.getenv("AI_SERVICE_HOST", "0.0.0.0").strip() or "0.0.0.0"
    port_raw = os.getenv("AI_SERVICE_PORT", "8000").strip() or "8000"
    log_level = os.getenv("LOG_LEVEL", "info").strip().upper() or "INFO"
    internal_api_key = os.getenv("AI_INTERNAL_API_KEY", "").strip()

    settings = Settings(
        app_env=app_env,
        host=host,
        port=int(port_raw),
        log_level=log_level,
        internal_api_key=internal_api_key,
    )
    settings.validate()
    return settings
