// 05-observability/csharp: expose Prometheus metrics with prometheus-net. This
// is the framework doing the work: UseHttpMetrics() auto-records a request
// counter + latency histogram (labelled by method/status/route), and MapMetrics()
// publishes the /metrics endpoint. Compare with the Go/Python versions where we
// wrote the middleware by hand.
//
// Setup:  docker compose -f 05-observability/docker-compose.yml up -d
// Run:    dotnet run --project 05-observability/csharp
//   curl localhost:8080/metrics      # raw metrics text
//   Prometheus: localhost:9090       Grafana: localhost:3000
using Prometheus;

var builder = WebApplication.CreateBuilder(args);
var app = builder.Build();

// Records http_request_duration_seconds (histogram) + in-flight gauge, with
// method/code/action labels derived from the matched route (bounded cardinality).
app.UseHttpMetrics();

app.MapGet("/ping", () => new { message = "pong" });

// Publishes the metrics in Prometheus text format at GET /metrics.
app.MapMetrics();

app.Run("http://localhost:8080");
