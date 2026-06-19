# 02-persistence/python/raw: the SAME VM API as 01-framework/python (FastAPI),
# but the in-memory dict is replaced by Postgres accessed with psycopg (v3) and
# HAND-WRITTEN SQL — no ORM. Compare with ../orm to see what SQLAlchemy automates.
#
# The HTTP layer is identical to the FastAPI example; only the storage changed.
# Persistence concepts to learn here:
#   - AsyncConnectionPool  a POOL of connections reused across requests (opening
#                          one per request is slow). Async so it doesn't block
#                          FastAPI's event loop.
#   - %s placeholders      PARAMETERIZED queries: values travel separately from
#                          the SQL text, so user input can't become SQL (no
#                          injection). NEVER f-string user data into a query.
#   - RETURNING            get the DB-generated id back in the INSERT round-trip.
#   - row_factory=dict_row rows come back as dicts so VM(**row) just works.
#
# Setup:  docker compose -f 02-persistence/docker-compose.yml up -d --wait
#         pip install -r 02-persistence/python/raw/requirements.txt
# Run:    uvicorn main:app --port 8080 --app-dir 02-persistence/python/raw
import os
from contextlib import asynccontextmanager

from fastapi import FastAPI, HTTPException, Query
from pydantic import BaseModel, Field
from psycopg.rows import dict_row
from psycopg_pool import AsyncConnectionPool

DSN = os.environ.get("DATABASE_URL", "postgres://api:secret@localhost:5432/apitypes")

# open=False: don't connect at import time; we open/close in the lifespan below
# so startup fails loudly if the DB is unreachable, and connections are released
# cleanly on shutdown.
pool = AsyncConnectionPool(DSN, open=False)


@asynccontextmanager
async def lifespan(app: FastAPI):
    await pool.open(wait=True)  # wait=True -> raise now if Postgres isn't up
    yield
    await pool.close()


app = FastAPI(lifespan=lifespan)


class VM(BaseModel):
    id: str
    name: str
    vcpus: int


class CreateVMInput(BaseModel):
    name: str = Field(min_length=1)
    vcpus: int = Field(ge=1)


@app.get("/ping")
async def ping() -> dict:
    return {"message": "pong"}


# GET /vms?limit=N  -> limit is None when omitted; Postgres reads `LIMIT NULL`
# as "no limit", so one query handles both cases.
@app.get("/vms")
async def list_vms(limit: int | None = Query(default=None, ge=0)) -> list[VM]:
    async with pool.connection() as conn:
        async with conn.cursor(row_factory=dict_row) as cur:
            await cur.execute(
                "SELECT id, name, vcpus FROM vms ORDER BY id LIMIT %s", (limit,)
            )
            rows = await cur.fetchall()
    return [VM(**row) for row in rows]


# POST /vms  -> we send no id; the DB sequence generates it and RETURNING hands
# it back in the same statement (no second SELECT).
@app.post("/vms", status_code=201)
async def create_vm(body: CreateVMInput) -> VM:
    async with pool.connection() as conn:  # exiting the block COMMITs (or rolls back on error)
        async with conn.cursor(row_factory=dict_row) as cur:
            await cur.execute(
                "INSERT INTO vms (name, vcpus) VALUES (%s, %s) RETURNING id, name, vcpus",
                (body.name, body.vcpus),
            )
            row = await cur.fetchone()
    return VM(**row)


@app.get("/vms/{vm_id}")
async def get_vm(vm_id: str) -> VM:
    async with pool.connection() as conn:
        async with conn.cursor(row_factory=dict_row) as cur:
            await cur.execute(
                "SELECT id, name, vcpus FROM vms WHERE id = %s", (vm_id,)
            )
            row = await cur.fetchone()
    if row is None:  # no match -> 404, not a 500
        raise HTTPException(status_code=404, detail="vm not found")
    return VM(**row)
