# 12-jobs/python: background worker + Redis queue with FastAPI's lifespan.
#
# Same pattern as the Go version: POST /jobs LPUSHes a job and returns 202; a worker
# coroutine BRPOPs jobs and processes them off the request path.
#
# Here the worker is an asyncio task started in the lifespan and cancelled on
# shutdown. (For real workloads you'd run a dedicated worker process — e.g. Celery
# or arq — so it scales separately from the API. This shows the raw mechanism.)
#
# Run:  docker compose -f 04-redis/docker-compose.yml up -d
#       uvicorn main:app
#       curl -XPOST localhost:8080/jobs -d '{"email":"a@b.com"}'
import asyncio
import contextlib
import json
import os

import redis.asyncio as redis
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel

QUEUE_KEY = "jobs"
rdb = redis.from_url(os.getenv("REDIS_URL", "redis://localhost:6379"), decode_responses=True)


class Job(BaseModel):
    email: str


async def worker():
    while True:
        # BRPOP blocks (up to 5s) instead of busy-polling; returns (key, value).
        item = await rdb.brpop(QUEUE_KEY, timeout=5)
        if item is None:
            continue  # timed out empty; loop
        job = Job(**json.loads(item[1]))
        await process(job)


async def process(job: Job):
    print(f"worker: sending email to {job.email}…")
    await asyncio.sleep(2)  # pretend the slow work happens here
    print(f"worker: done {job.email}")


@contextlib.asynccontextmanager
async def lifespan(app: FastAPI):
    task = asyncio.create_task(worker())  # start the worker on boot
    yield
    task.cancel()  # stop it on shutdown
    with contextlib.suppress(asyncio.CancelledError):
        await task
    await rdb.aclose()


app = FastAPI(lifespan=lifespan)


@app.post("/jobs", status_code=202)
async def enqueue(job: Job):
    # Enqueue and return immediately; the client doesn't wait for processing.
    await rdb.lpush(QUEUE_KEY, job.model_dump_json())
    return {"status": "queued"}
