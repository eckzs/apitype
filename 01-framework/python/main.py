# 01-framework/python (FastAPI): the SAME API as ../../00-std/python, rewritten with FastAPI.
#
# Read this side by side with ../../00-std/python/main.py. Everything you did by
# hand there (method+path routing, JSON encode/decode, query parsing, validation,
# error envelopes) FastAPI gives you from type hints. It is the Python analogue
# of what gin was to Go's stdlib in ../go.
#
# What FastAPI gives you vs the stdlib http.server:
#   http.server                          FastAPI
#   ----------------------------------   ----------------------------------
#   do_GET/do_POST + path if/elif        @app.get("/vms") / @app.post("/vms")
#   path[len("/vms/"):]                  /vms/{vm_id} -> vm_id arg
#   parse_qs(...)["limit"][0] + int()    limit: int = Query(...)   (auto-parsed)
#   json.loads(self.rfile.read(...))     body: CreateVMInput       (auto-parsed)
#   manual isinstance / >= 1 checks      pydantic Field(min_length=1, ge=1)
#   self._json(status, body)             return a dict/model (auto-serialized)
#   self._error(...) envelope            raise HTTPException(status, detail=...)
#
# Setup:  pip install -r 01-framework/python/requirements.txt
# Run:    uvicorn main:app --port 8080 --app-dir 01-framework/python
#         then hit http://localhost:8080  (and free docs at /docs !)
from fastapi import FastAPI, HTTPException, Query
from pydantic import BaseModel, Field

app = FastAPI()


# ---------------------------------------------------------------------------
# Models. pydantic BaseModel replaces both the Go struct AND the validateCreate
# function: the field constraints ARE the validation. Bad input is rejected
# with a 422 before your handler ever runs.
# ---------------------------------------------------------------------------
class VM(BaseModel):
    id: str
    name: str
    vcpus: int


class CreateVMInput(BaseModel):
    # min_length=1 ~ Go's `binding:"required"`; ge=1 ~ `binding:"min=1"`.
    name: str = Field(min_length=1)
    vcpus: int = Field(ge=1)


vms: dict[str, VM] = {
    "vm-1": VM(id="vm-1", name="web", vcpus=2),
    "vm-2": VM(id="vm-2", name="db", vcpus=4),
}


# GET /ping -> the response dict is serialized to JSON automatically.
@app.get("/ping")
def ping() -> dict:
    return {"message": "pong"}


# GET /vms?limit=N
# `limit` is declared in the signature; FastAPI reads it from the query string,
# coerces it to int, and 422s automatically if it isn't a valid integer.
# ge=0 enforces non-negative for free. The default is computed per request.
@app.get("/vms")
def list_vms(limit: int = Query(default=None, ge=0)) -> list[VM]:
    items = list(vms.values())
    if limit is None:
        return items
    return items[:limit]


# POST /vms
# The body arg is typed as CreateVMInput, so FastAPI parses + validates the JSON
# body and hands you a ready object. No json.loads, no isinstance checks.
@app.post("/vms", status_code=201)
def create_vm(body: CreateVMInput) -> VM:
    vm = VM(id=f"vm-{len(vms) + 1}", name=body.name, vcpus=body.vcpus)
    vms[vm.id] = vm
    return vm


# GET /vms/{vm_id} -> named path param, pulled straight from the URL template.
@app.get("/vms/{vm_id}")
def get_vm(vm_id: str) -> VM:
    vm = vms.get(vm_id)
    if vm is None:
        # HTTPException is FastAPI's error envelope; it becomes {"detail": "..."}.
        raise HTTPException(status_code=404, detail="vm not found")
    return vm
