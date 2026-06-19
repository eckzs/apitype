// 08-migrations/go: apply schema migrations IN-PROCESS at startup with golang-migrate.
//
// Two ways to use golang-migrate:
//   1. CLI:  migrate -path ./migrations -database "$DATABASE_URL" up
//   2. Library (this file): embed the .sql files and run them on boot, so a fresh
//      deploy self-migrates with no extra step. Shown here because it's the common
//      pattern for single-binary services.
//
// //go:embed bakes the migrations/ folder INTO the binary — no files to ship.
// migrate tracks the current version in a schema_migrations table and applies only
// the steps that haven't run yet; running up twice is a no-op (ErrNoChange).
//
// Run:  DATABASE_URL=postgres://api:secret@localhost:5432/apitypes?sslmode=disable \
//         go run ./08-migrations/go
package main

import (
	"embed"
	"errors"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres" // registers the postgres:// driver
	"github.com/golang-migrate/migrate/v4/source/iofs"
	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("missing DATABASE_URL")
	}

	// Source = embedded files; database = the Postgres target.
	src, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		log.Fatalf("migration source: %v", err)
	}

	m, err := migrate.NewWithSourceInstance("iofs", src, dsn)
	if err != nil {
		log.Fatalf("migrate init: %v", err)
	}

	// Up applies every pending migration. ErrNoChange just means "already current".
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		log.Fatalf("migrate up: %v", err)
	}

	version, _, _ := m.Version()
	log.Printf("database migrated to version %d", version)
}
