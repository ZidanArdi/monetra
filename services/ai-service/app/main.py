from typing import Annotated

from fastapi import Depends, FastAPI, Request, status
from fastapi.responses import JSONResponse

from app.core.config import Settings, load_settings
from app.core.logging import configure_logging
from app.core.security import get_settings, verify_internal_api_key
from app.schemas.health import HealthResponse, InternalStatusResponse, ReadinessResponse


def create_app(settings: Settings | None = None) -> FastAPI:
    """Create and configure the FastAPI application instance."""
    resolved_settings = settings or load_settings()
    logger = configure_logging(resolved_settings.log_level)

    app = FastAPI(
        title="MONETRA AI Service",
        version="0.1.0",
        docs_url=None if resolved_settings.is_production else "/docs",
        redoc_url=None if resolved_settings.is_production else "/redoc",
    )
    app.dependency_overrides[get_settings] = lambda: resolved_settings

    @app.exception_handler(Exception)
    async def unhandled_exception_handler(request: Request, exc: Exception) -> JSONResponse:
        logger.error(f"unhandled_error path={request.url.path} type={type(exc).__name__}")
        detail = "internal server error" if resolved_settings.is_production else str(exc)
        return JSONResponse(
            status_code=status.HTTP_500_INTERNAL_SERVER_ERROR,
            content={"detail": detail},
        )

    @app.get("/health", response_model=HealthResponse, tags=["health"])
    async def health() -> HealthResponse:
        return HealthResponse(status="ok", service="monetra-ai-service")

    @app.get("/ready", response_model=ReadinessResponse, tags=["health"])
    async def ready(
        cfg: Annotated[Settings, Depends(get_settings)],
    ) -> JSONResponse | ReadinessResponse:
        auth_configured = bool(cfg.internal_api_key)
        if cfg.is_production and not auth_configured:
            return JSONResponse(
                status_code=status.HTTP_503_SERVICE_UNAVAILABLE,
                content=ReadinessResponse(
                    status="not_ready",
                    service="monetra-ai-service",
                    internal_auth_configured=False,
                ).model_dump(),
            )
        return ReadinessResponse(
            status="ready",
            service="monetra-ai-service",
            internal_auth_configured=auth_configured,
        )

    @app.get(
        "/internal/v1/status",
        response_model=InternalStatusResponse,
        dependencies=[Depends(verify_internal_api_key)],
        tags=["internal"],
    )
    async def internal_status(
        cfg: Annotated[Settings, Depends(get_settings)],
    ) -> InternalStatusResponse:
        return InternalStatusResponse(
            status="ok",
            service="monetra-ai-service",
            environment=cfg.app_env,
        )

    return app


app = create_app()
