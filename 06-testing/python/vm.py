# 06-testing/python: the SAME VM API, refactored into LAYERS so it can be tested.
#
# Why layers? Earlier parts put routing + logic in one module, only testable by
# booting a server. Here we split:
#   - VMService : pure business logic (validation, id generation). No HTTP.
#                 -> fast UNIT tests, plain method calls. See test_vm.py.
#   - create_app(service): the HTTP layer (FastAPI) that adapts requests <-> service.
#                 -> INTEGRATION tests through TestClient. See test_vm.py.
#
# create_app takes a service (dependency injection) so a test can pass a fresh one.
from fastapi import FastAPI, HTTPException
from pydantic import BaseModel, Field


class VM(BaseModel):
    id: str
    name: str
    vcpus: int


class CreateVMInput(BaseModel):
    # pydantic does first-line validation; the service still owns the business rules
    # so the SAME rules apply whether you call the service directly or via HTTP.
    name: str
    vcpus: int


# Domain errors the service raises. Tests assert on the type, not on a string.
class InvalidName(Exception):
    pass


class InvalidVCPUs(Exception):
    pass


class NotFound(Exception):
    pass


class VMService:
    """Business layer. Knows nothing about HTTP, so its tests are plain calls."""

    def __init__(self) -> None:
        self._vms: dict[str, VM] = {
            "vm-1": VM(id="vm-1", name="web", vcpus=2),
        }

    def create(self, data: CreateVMInput) -> VM:
        if not data.name.strip():
            raise InvalidName("name is required")
        if data.vcpus < 1:
            raise InvalidVCPUs("vcpus must be >= 1")
        vm = VM(id=f"vm-{len(self._vms) + 1}", name=data.name, vcpus=data.vcpus)
        self._vms[vm.id] = vm
        return vm

    def get(self, vm_id: str) -> VM:
        vm = self._vms.get(vm_id)
        if vm is None:
            raise NotFound(vm_id)
        return vm


def create_app(service: VMService) -> FastAPI:
    """HTTP layer. Maps domain errors to status codes; delegates logic to the service."""
    app = FastAPI()

    @app.post("/vms", status_code=201)
    def create_vm(body: CreateVMInput) -> VM:
        try:
            return service.create(body)
        except (InvalidName, InvalidVCPUs) as e:
            raise HTTPException(status_code=422, detail=str(e))

    @app.get("/vms/{vm_id}")
    def get_vm(vm_id: str) -> VM:
        try:
            return service.get(vm_id)
        except NotFound:
            raise HTTPException(status_code=404, detail="vm not found")

    return app
