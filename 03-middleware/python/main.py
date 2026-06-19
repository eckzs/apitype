# 03-middleware/python: the same cross-cutting concerns as 03-middleware/go,
# written for FastAPI. Middleware runs before/after every request, so logging,
# request-ids and error handling live in one place.
#
# Three pieces:
#   1. request-id     — an @app.middleware("http") that tags each request (from
#                       an incoming header or generated) and echoes it back.
#   2. structured log — one JSON line per request (method/path/status/latency/id).
#                       A ContextVar carries the id so the logger sees it without
#                       passing it through every function (like Go's context).
#   3. recovery       — an exception handler turns any unhandled error into a
#                       clean 500 instead of a stack trace to the client.
#
# Stdlib logging only (no structlog dep). Run:
#   uvicorn main:app --port 8080 --app-dir 03-middleware/python
#   curl -i localhost:8080/ping     # X-Request-ID header + a JSON log line
#   curl localhost:8080/boom        # -> 500 from the exception handler
import json
import logging
import sys
import time
import uuid
from contextvars import ContextVar

from fastapi import FastAPI, Request
from fastapi.responses import JSONResponse

# A ContextVar is request-local state: each request sees its own value even with
# many concurrent requests on the event loop. The logger reads it below.
request_id_ctx: ContextVar[str] = ContextVar("request_id", default="-")


class JsonFormatter(logging.Formatter):
    def format(self, record: logging.LogRecord) -> str:
        payload = {
            "level": record.levelname.lower(),
            "msg": record.getMessage(),
            "request_id": request_id_ctx.get(),
        }
        # Anything passed via logger.info(..., extra={"fields": {...}}) is merged.
        payload.update(getattr(record, "fields", {}))
        return json.dumps(payload)


_handler = logging.StreamHandler(sys.stdout)
_handler.setFormatter(JsonFormatter())
logger = logging.getLogger("api")
logger.addHandler(_handler)
logger.setLevel(logging.INFO)
logger.propagate = False

app = FastAPI()


@app.middleware("http")
async def request_context(request: Request, call_next):
    rid = request.headers.get("x-request-id") or uuid.uuid4().hex[:16]
    request_id_ctx.set(rid)

    start = time.perf_counter()
    response = await call_next(request)  # run the rest of the chain + the handler
    duration_ms = (time.perf_counter() - start) * 1000

    response.headers["X-Request-ID"] = rid
    logger.info(
        "request",
        extra={"fields": {
            "method": request.method,
            "path": request.url.path,
            "status": response.status_code,
            "duration_ms": round(duration_ms, 1),
        }},
    )
    return response


# Catch-all so an unhandled exception becomes a clean envelope, not a 500 page.
@app.exception_handler(Exception)
async def on_unhandled(request: Request, exc: Exception) -> JSONResponse:
    logger.error(f"unhandled exception: {exc!r}")
    return JSONResponse(status_code=500, content={"error": "internal server error"})


@app.get("/ping")
async def ping() -> dict:
    return {"message": "pong"}


@app.get("/boom")
async def boom() -> dict:
    raise RuntimeError("something blew up")  # demo the exception handler
