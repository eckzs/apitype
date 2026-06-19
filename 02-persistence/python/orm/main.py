# 02-persistence/python/orm: the SAME VM API again, Postgres via SQLAlchemy 2.0
# (the async ORM). Read side by side with ../raw to see what the ORM automates.
#
#   raw (../raw)                          SQLAlchemy (this file)
#   ------------------------------------  ------------------------------------
#   write SQL strings by hand             select(VMRow) / session.add / session.get
#   cur.fetchall() + VM(**row)            typed model objects (VMRow)
#   "... RETURNING id" by hand            session.refresh loads the generated id
#   row is None -> 404                    session.get(...) returns None -> 404
#
# Tradeoff: less SQL to write, but the queries are generated and hidden — for
# hot paths you still drop to raw SQL. Note the driver differs too: SQLAlchemy's
# async engine speaks `postgresql+asyncpg://`, so we normalize the URL below.
#
# Setup:  docker compose -f 02-persistence/docker-compose.yml up -d --wait
#         pip install -r 02-persistence/python/orm/requirements.txt
# Run:    uvicorn main:app --port 8080 --app-dir 02-persistence/python/orm
import os
from contextlib import asynccontextmanager

from fastapi import FastAPI, HTTPException, Query
from pydantic import BaseModel, Field
from sqlalchemy import Integer, String, select, text
from sqlalchemy.ext.asyncio import AsyncSession, async_sessionmaker, create_async_engine
from sqlalchemy.orm import DeclarativeBase, Mapped, mapped_column

# The shared DATABASE_URL uses the plain `postgres://` scheme; SQLAlchemy's async
# engine needs an explicit async driver. Rewrite the scheme so the same env var
# works for both raw (psycopg) and this ORM example.
RAW = os.environ.get("DATABASE_URL", "postgres://api:secret@localhost:5432/apitypes")
DSN = RAW.replace("postgresql://", "postgres://").replace(
    "postgres://", "postgresql+asyncpg://", 1
)


class Base(DeclarativeBase):
    pass


# The ORM model: a Python class mapped to the `vms` table schema.sql created.
# server_default mirrors the DB sequence default — SQLAlchemy then leaves id out
# of the INSERT and reads the generated value back via RETURNING.
class VMRow(Base):
    __tablename__ = "vms"
    id: Mapped[str] = mapped_column(
        String, primary_key=True, server_default=text("('vm-' || nextval('vm_id_seq'))")
    )
    name: Mapped[str] = mapped_column(String, nullable=False)
    vcpus: Mapped[int] = mapped_column(Integer, nullable=False)


engine = create_async_engine(DSN)
# expire_on_commit=False keeps attributes readable after commit (so we can return
# row.id without triggering another lazy load on an already-closed session).
Session = async_sessionmaker(engine, expire_on_commit=False)


@asynccontextmanager
async def lifespan(app: FastAPI):
    yield
    await engine.dispose()


app = FastAPI(lifespan=lifespan)


# Pydantic models are the API contract; the ORM VMRow is the storage shape.
# Keeping them separate is good practice (don't leak DB internals to clients).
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


@app.get("/vms")
async def list_vms(limit: int | None = Query(default=None, ge=0)) -> list[VM]:
    stmt = select(VMRow).order_by(VMRow.id)
    if limit is not None:
        stmt = stmt.limit(limit)
    async with Session() as session:
        rows = (await session.scalars(stmt)).all()
    return [VM(id=r.id, name=r.name, vcpus=r.vcpus) for r in rows]


@app.post("/vms", status_code=201)
async def create_vm(body: CreateVMInput) -> VM:
    row = VMRow(name=body.name, vcpus=body.vcpus)  # no id: the DB provides it
    async with Session() as session:
        session.add(row)
        await session.commit()
        await session.refresh(row)  # pull the DB-generated id into the object
    return VM(id=row.id, name=row.name, vcpus=row.vcpus)


@app.get("/vms/{vm_id}")
async def get_vm(vm_id: str) -> VM:
    async with Session() as session:
        row = await session.get(VMRow, vm_id)  # primary-key lookup
    if row is None:
        raise HTTPException(status_code=404, detail="vm not found")
    return VM(id=row.id, name=row.name, vcpus=row.vcpus)
