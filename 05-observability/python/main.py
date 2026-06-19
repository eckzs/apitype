# 05-observability/python: expose Prometheus metrics, same idea as the Go version.
# A middleware records a request counter + a latency histogram, and /metrics is
# mounted as an ASGI sub-app that prometheus_client renders.
#
# Setup:  docker compose -f 05-observability/docker-compose.yml up -d
#         pip install -r 05-observability/python/requirements.txt
# Run:    uvicorn main:app --port 8080 --app-dir 05-observability/python
#   curl localhost:8080/metrics      # raw metrics text
#   Prometheus: localhost:9090       Grafana: localhost:3000
import time

from fastapi import FastAPI, Request
from prometheus_client import Counter, Histogram, make_asgi_app

REQUESTS = Counter(
    "http_requests_total", "Total HTTP requests.", ["method", "path", "status"]
)
LATENCY = Histogram(
    "http_request_duration_seconds", "HTTP request latency in seconds.", ["method", "path"]
)

app = FastAPI()


@app.middleware("http")
async def record_metrics(request: Request, call_next):
    start = time.perf_counter()
    response = await call_next(request)

    # Label by the ROUTE TEMPLATE ("/vms/{vm_id}"), available in the scope after
    # routing, to keep label cardinality bounded. Fall back to the raw path for
    # unmatched routes (404s).
    route = request.scope.get("route")
    path = route.path if route is not None else request.url.path

    LATENCY.labels(request.method, path).observe(time.perf_counter() - start)
    REQUESTS.labels(request.method, path, response.status_code).inc()
    return response


# Mount prometheus_client's ASGI app so GET /metrics renders the text format.
app.mount("/metrics", make_asgi_app())


@app.get("/ping")
async def ping() -> dict:
    return {"message": "pong"}
