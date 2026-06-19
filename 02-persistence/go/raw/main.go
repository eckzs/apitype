// 02-persistence/go/raw: the SAME VM API as 01-framework/go (gin), but the
// in-memory map is replaced by a real Postgres database accessed with pgx and
// HAND-WRITTEN SQL — no ORM. Compare with ../orm to see what GORM automates.
//
// The HTTP layer is identical to the gin example; only the storage changed.
// What's new (the persistence concepts to learn here):
//   - pgxpool.Pool        a CONNECTION POOL, not a single connection. Safe for
//                         concurrent handlers; opening a connection per request
//                         would be slow and exhaust the server.
//   - $1, $2 placeholders PARAMETERIZED queries. The driver sends values
//                         separately from the SQL text, so string concatenation
//                         can never turn user input into SQL (no SQL injection).
//   - RETURNING id        Postgres hands back the DB-generated id in the same
//                         round-trip as the INSERT (see db/schema.sql sequence).
//   - pgx.ErrNoRows       "row not found" is an error here -> map it to 404.
//
// Setup:  docker compose -f 02-persistence/docker-compose.yml up -d --wait
// Run:    go run ./02-persistence/go/raw     then hit http://localhost:8080
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type VM struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	VCPUs int    `json:"vcpus"`
}

type CreateVMInput struct {
	Name  string `json:"name"  binding:"required"`
	VCPUs int    `json:"vcpus" binding:"required,min=1"`
}

// Package-level pool: created once in main, shared by every handler.
var pool *pgxpool.Pool

func main() {
	// 12-factor: configuration comes from the environment, with a sane default
	// matching docker-compose.yml so `go run` works out of the box locally.
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://api:secret@localhost:5432/apitypes"
	}

	var err error
	pool, err = pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatalf("create pool: %v", err)
	}
	defer pool.Close()

	// Fail fast: verify we can actually reach Postgres before serving traffic,
	// instead of returning 500s on the first request.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("cannot reach db (is docker compose up?): %v", err)
	}

	r := gin.Default()
	r.GET("/ping", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"message": "pong"}) })
	r.GET("/vms", listVMs)
	r.POST("/vms", createVM)
	r.GET("/vms/:id", getVM)
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

// GET /vms?limit=N
func listVMs(c *gin.Context) {
	// *int (nullable) so "no limit given" can be sent to SQL as NULL.
	// Postgres treats `LIMIT NULL` as "no limit" — one query covers both cases.
	var limit *int
	if s := c.Query("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be a non-negative integer"})
			return
		}
		limit = &n
	}

	// c (gin.Context) is a context.Context, so the query is cancelled if the
	// client disconnects. Note $1 — the value is NEVER spliced into the string.
	rows, err := pool.Query(c, `SELECT id, name, vcpus FROM vms ORDER BY id LIMIT $1`, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close() // always release the connection back to the pool

	out := make([]VM, 0) // make (not nil) so an empty result serializes as [] not null
	for rows.Next() {
		var vm VM
		if err := rows.Scan(&vm.ID, &vm.Name, &vm.VCPUs); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		out = append(out, vm)
	}
	if err := rows.Err(); err != nil { // errors during iteration surface here
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, out)
}

// POST /vms
func createVM(c *gin.Context) {
	var in CreateVMInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// We do NOT send an id: the DB sequence generates it (see schema.sql) and
	// RETURNING gives it straight back, so there is no second SELECT.
	var vm VM
	err := pool.QueryRow(c,
		`INSERT INTO vms (name, vcpus) VALUES ($1, $2) RETURNING id, name, vcpus`,
		in.Name, in.VCPUs,
	).Scan(&vm.ID, &vm.Name, &vm.VCPUs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, vm)
}

// GET /vms/:id
func getVM(c *gin.Context) {
	var vm VM
	err := pool.QueryRow(c,
		`SELECT id, name, vcpus FROM vms WHERE id = $1`, c.Param("id"),
	).Scan(&vm.ID, &vm.Name, &vm.VCPUs)

	// No row matched -> that's a 404, not a 500. Everything else is a real error.
	if errors.Is(err, pgx.ErrNoRows) {
		c.JSON(http.StatusNotFound, gin.H{"error": "vm not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, vm)
}
