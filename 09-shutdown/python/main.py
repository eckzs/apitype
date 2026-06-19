# 09-shutdown/python: graceful shutdown with FastAPI's lifespan + uvicorn.
#
# Two layers cooperate:
#   1. uvicorn already handles SIGTERM/SIGINT: it stops accepting new connections and
#      waits for in-flight requests (bounded by --timeout-graceful-shutdown) before
#      exiting. You get the HTTP-draining behaviour for free.
#   2. The lifespan context manager is where YOU release resources: the code BEFORE
#      `yield` runs at startup, the code AFTER runs during shutdown — close DB pools,
#      Redis clients, flush buffers here. This is the asyncpg/redis cleanup hook.
#
# This is the FastAPI analogue of Go's srv.Shutdown + deferred resource closing.
#
# Run:  uvicorn main:app --timeout-graceful-shutdown 10
#       then Ctrl+C and watch the shutdown log fire.
import asyncio
import contextlib

from fastapi import FastAPI


@contextlib.asynccontextmanager
async def lifespan(app: FastAPI):
    # --- startup: acquire resources (pretend pool/redis here) ---
    print("startup: resources acquired")
    yield
    # --- shutdown: runs after uvicorn drains requests; release resources ---
    print("shutdown: closing resources…")
    # e.g. await pool.close(); await redis.aclose()
    print("shutdown: done")


app = FastAPI(lifespan=lifespan)


@app.get("/ping")
def ping():
    return "pong"


@app.get("/slow")
async def slow():
    # Long request: uvicorn waits for this to finish (within the grace window) before
    # exiting, instead of cutting the connection.
    await asyncio.sleep(5)
    return "done"
