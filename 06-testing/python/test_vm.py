# UNIT tests (VMService) + INTEGRATION tests (via TestClient), the pytest way.
#
# pytest is the de-facto standard: tests are plain `def test_*` functions using
# bare `assert`. Parametrize replaces table-driven loops. TestClient (Starlette,
# backed by httpx) drives the real app IN-PROCESS — the FastAPI analogue of Go's
# httptest and C#'s WebApplicationFactory. No socket is opened.
#
# Run:  pytest 06-testing/python
#       pytest 06-testing/python -k validation     (filter by name)
import pytest
from fastapi.testclient import TestClient

from vm import CreateVMInput, InvalidName, InvalidVCPUs, NotFound, VMService, create_app


# ---- UNIT: exercise the service in isolation, no HTTP ----

@pytest.mark.parametrize(
    "name, vcpus, expected_err",
    [
        ("web", 2, None),            # valid
        ("", 2, InvalidName),       # empty name
        ("   ", 2, InvalidName),    # blank name
        ("web", 0, InvalidVCPUs),   # zero vcpus
    ],
)
def test_service_create(name, vcpus, expected_err):
    service = VMService()  # fresh state per case -> tests stay independent
    data = CreateVMInput(name=name, vcpus=vcpus)

    if expected_err is not None:
        with pytest.raises(expected_err):
            service.create(data)
        return

    vm = service.create(data)
    assert vm.id
    assert vm.name == name
    assert vm.vcpus == vcpus


def test_service_get():
    service = VMService()
    with pytest.raises(NotFound):
        service.get("missing")

    vm = service.get("vm-1")  # seeded in __init__
    assert vm.name == "web"


# ---- INTEGRATION: drive the real app through TestClient ----

@pytest.fixture
def client():
    # Fresh service + app per test -> no shared state leaking between tests.
    return TestClient(create_app(VMService()))


def test_create_then_get(client):
    r = client.post("/vms", json={"name": "cache", "vcpus": 3})
    assert r.status_code == 201
    created = r.json()
    assert created["name"] == "cache"

    r2 = client.get(f"/vms/{created['id']}")
    assert r2.status_code == 200


def test_create_validation_error(client):
    r = client.post("/vms", json={"name": "x", "vcpus": 0})
    assert r.status_code == 422


def test_get_not_found(client):
    r = client.get("/vms/nope")
    assert r.status_code == 404
