from pydantic import BaseModel


class HealthResponse(BaseModel):
    status: str
    service: str


class ReadinessResponse(BaseModel):
    status: str
    service: str
    internal_auth_configured: bool


class InternalStatusResponse(BaseModel):
    status: str
    service: str
    environment: str
