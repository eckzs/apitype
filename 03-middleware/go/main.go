// 03-middleware/go: the cross-cutting concerns every real API needs, written as
// gin MIDDLEWARE. Middleware is code that runs BEFORE and/or AFTER your handlers,
// for every request — so logging, auth, request-ids, panic recovery live in one
// place instead of being copy-pasted into each handler.
//
// We add three, in order:
//   1. RequestID  — tag each request with an id (incoming header or generated),
//                   echo it back, and stash it for the logger.
//   2. Logging    — emit one STRUCTURED (JSON) log line per request with method,
//                   path, status, latency and the request id.
//   3. Recovery   — turn a panic in any handler into a clean 500 instead of
//                   crashing the whole server.
//
// Uses only the standard library (log/slog, crypto/rand) plus gin — no new deps.
//
// Run:  go run ./03-middleware/go     then:
//   curl -i localhost:8080/ping       (see the X-Request-ID header + a JSON log)
//   curl localhost:8080/boom          (panics -> Recovery returns a 500)
package main

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

// slog is Go's stdlib structured logger. A JSON handler => machine-parseable
// logs, which is what you want in production (ship them to Loki/ELK/etc.).
var logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))

// gin.HandlerFunc IS the middleware type. Calling c.Next() runs the rest of the
// chain (later middleware + the handler); code after c.Next() runs on the way out.
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader("X-Request-ID") // respect an id from upstream (gateway)
		if id == "" {
			b := make([]byte, 8)
			_, _ = rand.Read(b)
			id = hex.EncodeToString(b)
		}
		c.Set("request_id", id)        // make it available to handlers + later middleware
		c.Header("X-Request-ID", id)   // echo it so clients can correlate
		c.Next()
	}
}

func Logging() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next() // let the request be handled first...
		// ...then log the outcome (status + latency are only known afterwards).
		logger.Info("request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
			"request_id", c.GetString("request_id"),
		)
	}
}

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		// A deferred func runs even when the handler panics; recover() stops the
		// panic from unwinding past here and killing the process.
		defer func() {
			if err := recover(); err != nil {
				logger.Error("panic recovered",
					"error", err,
					"request_id", c.GetString("request_id"),
				)
				c.AbortWithStatusJSON(http.StatusInternalServerError,
					gin.H{"error": "internal server error"})
			}
		}()
		c.Next()
	}
}

func main() {
	// gin.New() (not Default()) gives an engine with NO middleware, so we control
	// the full chain. Order matters: RequestID first so the others can log the id;
	// Recovery wraps the handlers so it can catch their panics.
	r := gin.New()
	r.Use(RequestID(), Logging(), Recovery())

	r.GET("/ping", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"message": "pong"}) })
	r.GET("/boom", func(c *gin.Context) { panic("something blew up") }) // demo Recovery

	if err := r.Run(":8080"); err != nil {
		logger.Error("server stopped", "error", err)
	}
}
