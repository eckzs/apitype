# 07-config/python: configuration from the ENVIRONMENT with pydantic-settings.
#
# pydantic-settings is the FastAPI-world standard. You declare a typed Settings
# class; it reads matching env vars (and a .env file), COERCES types, and VALIDATES
# once at startup. Missing required fields raise immediately -> fail fast, the same
# 12-factor principle as the Go version, but type-checked for free.
#
# Secrets use SecretStr so they don't leak into logs/repr by accident.
#
# Run:  PORT=9000 DATABASE_URL=postgres://... JWT_SECRET=dev \
#         uvicorn main:app --port "$PORT"
from fastapi import FastAPI
from pydantic import Field, SecretStr
from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    # Pulls from env vars of the SAME name (case-insensitive) or a local .env file.
    model_config = SettingsConfigDict(env_file=".env", env_file_encoding="utf-8")

    # Optional, with defaults.
    port: int = 8080
    request_ttl_seconds: int = 30

    # Required (no default) -> validation error at startup if absent.
    database_url: str
    # SecretStr masks the value in repr/logs; call .get_secret_value() to read it.
    jwt_secret: SecretStr = Field(...)


# Instantiated at import time: if the env is misconfigured, the app refuses to boot.
settings = Settings()

app = FastAPI()


@app.get("/ping")
def ping():
    return "pong"


@app.get("/config")
def show_config():
    # Note jwt_secret is NEVER returned/logged in the clear.
    return {
        "port": settings.port,
        "database_url": settings.database_url[:16] + "…",
        "jwt_secret": "***",
        "request_ttl_seconds": settings.request_ttl_seconds,
    }
