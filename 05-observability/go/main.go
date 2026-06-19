// 05-observability/go: expose PROMETHEUS metrics so you can graph the API in
// Grafana. Two standard metrics, recorded by a middleware on every request:
//   - http_requests_total           a COUNTER (only goes up): how many requests,
//                                    split by method/path/status.
//   - http_request_duration_seconds a HISTOGRAM: latency distribution, so you can
//                                    compute p50/p95/p99 in PromQL.
//
// Prometheus SCRAPES the /metrics endpoint on an interval (pull model, not push).
// The docker-compose here runs Prometheus + Grafana already wired together.
//
// Setup:  docker compose -f 05-observability/docker-compose.yml up -d
// Run:    go run ./05-observability/go
//   curl localhost:8080/metrics      # raw metrics text
//   Prometheus UI: localhost:9090    Grafana: localhost:3000 (anon admin)
package main

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	reqCount = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "Total HTTP requests by method, path and status code.",
	}, []string{"method", "path", "status"})

	reqDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_request_duration_seconds",
		Help:    "HTTP request latency in seconds.",
		Buckets: prometheus.DefBuckets, // default latency buckets (5ms .. 10s)
	}, []string{"method", "path"})
)

func metrics() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		// IMPORTANT: label by the ROUTE TEMPLATE (c.FullPath() -> "/vms/:id"), not
		// the raw URL. Using raw paths like /vms/vm-1, /vms/vm-2 ... would create a
		// new time series per id — a "cardinality explosion" that melts Prometheus.
		path := c.FullPath()
		if path == "" {
			path = "unmatched"
		}
		reqDuration.WithLabelValues(c.Request.Method, path).Observe(time.Since(start).Seconds())
		reqCount.WithLabelValues(c.Request.Method, path, strconv.Itoa(c.Writer.Status())).Inc()
	}
}

func main() {
	r := gin.New()
	r.Use(metrics())

	r.GET("/ping", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"message": "pong"}) })

	// Expose the registry in Prometheus text format. gin.WrapH adapts a standard
	// http.Handler (promhttp) into a gin handler.
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
