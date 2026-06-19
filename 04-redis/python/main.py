# 04-redis/python: cache-aside caching with Redis, same pattern as 04-redis/go.
# Check the cache; on a miss read the store and write the result back with a TTL.
# The X-Cache: HIT/MISS header shows the cache working across repeated requests.
#
# Setup:  docker compose -f 04-redis/docker-compose.yml up -d
#         pip install -r 04-redis/python/requirements.txt
# Run:    uvicorn main:app --port 8080 --app-dir 04-redis/python
#   curl -i localhost:8080/vms/vm-1   # X-Cache: MISS
#   curl -i localhost:8080/vms/vm-1   # X-Cache: HIT
import json
import os
from contextlib import asynccontextmanager

import redis.asyncio as redis
from fastapi import FastAPI, HTTPException, Response

REDIS_URL = os.environ.get("REDIS_URL", "redis://localhost:6379")
CACHE_TTL = 30  # seconds

# Backing store: stands in for a slow database.
vms = {
    "vm-1": {"id": "vm-1", "name": "web", "vcpus": 2},
    "vm-2": {"id": "vm-2", "name": "db", "vcpus": 4},
}

rdb: redis.Redis


@asynccontextmanager
async def lifespan(app: FastAPI):
    global rdb
    rdb = redis.from_url(REDIS_URL)
    yield
    await rdb.aclose()


app = FastAPI(lifespan=lifespan)


@app.get("/vms/{vm_id}")
async def get_vm(vm_id: str, response: Response):
    key = f"vm:{vm_id}"

    # 1) Cache lookup. redis-py returns None on a miss (no exception).
    cached = await rdb.get(key)
    if cached is not None:
        response.headers["X-Cache"] = "HIT"
        return json.loads(cached)  # cached is bytes; json.loads handles it

    # 2) MISS: read the real store.
    vm = vms.get(vm_id)
    if vm is None:
        raise HTTPException(status_code=404, detail="vm not found")

    # 3) Populate the cache with a TTL, then respond.
    await rdb.set(key, json.dumps(vm), ex=CACHE_TTL)
    response.headers["X-Cache"] = "MISS"
    return vm
