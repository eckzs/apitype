// 07-config/go: configuration from the ENVIRONMENT, the 12-factor way.
//
// Rule: config (ports, DSNs, secrets) comes from env vars, NOT hardcoded and NOT
// committed. Code is identical across dev/staging/prod; only the env differs.
//
// Stdlib-only approach: read os.Getenv, parse, and VALIDATE ONCE at startup. If a
// required value is missing or malformed, fail fast (log.Fatal) instead of limping
// along and crashing mid-request. A populated Config struct is then passed down by
// dependency injection — nothing deeper ever touches os.Getenv again.
//
// Run:  PORT=9000 DATABASE_URL=postgres://... JWT_SECRET=dev go run ./07-config/go
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port        int
	DatabaseURL string
	JWTSecret   string        // a SECRET: never log it, never default it
	RequestTTL  time.Duration
}

// Load reads + validates the whole config once. Returns an error per problem so the
// caller decides how to fail. Missing required values are fatal; optional ones get
// sensible defaults.
func Load() (Config, error) {
	cfg := Config{
		Port:       getInt("PORT", 8080),
		RequestTTL: time.Duration(getInt("REQUEST_TTL_SECONDS", 30)) * time.Second,
	}

	// Required, no default. A DSN or signing secret baked into code is a security bug.
	var err error
	if cfg.DatabaseURL, err = required("DATABASE_URL"); err != nil {
		return Config{}, err
	}
	if cfg.JWTSecret, err = required("JWT_SECRET"); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func required(key string) (string, error) {
	v := os.Getenv(key)
	if v == "" {
		return "", fmt.Errorf("missing required env var %s", key)
	}
	return v, nil
}

// getInt returns the parsed env var, or fallback if unset/garbage.
func getInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func main() {
	cfg, err := Load()
	if err != nil {
		log.Fatalf("config: %v", err) // fail fast: don't start half-configured
	}

	// Log NON-secret config so you can confirm what booted. Secrets are masked.
	log.Printf("starting on :%d (db=%s, jwt=%s, ttl=%s)",
		cfg.Port, mask(cfg.DatabaseURL), masked(cfg.JWTSecret), cfg.RequestTTL)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("pong"))
	})

	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", cfg.Port), mux))
}

// mask keeps a DSN readable in logs (host visible) but hides the password.
func mask(dsn string) string {
	if len(dsn) > 16 {
		return dsn[:16] + "…"
	}
	return dsn
}

// masked hides a secret entirely — only confirms presence.
func masked(s string) string {
	if s == "" {
		return "<unset>"
	}
	return "***"
}
