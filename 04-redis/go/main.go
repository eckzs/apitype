// 04-redis/go: CACHE-ASIDE caching with Redis. The classic pattern for speeding
// up reads: check the cache first; on a miss, read the real store, then write
// the result back to the cache with a TTL so the next read is fast.
//
//   request -> [cache hit?] --yes--> return cached bytes        (fast path)
//                  |no
//                  v
//              read store -> write to cache (TTL) -> return     (slow path)
//
// Here the "store" is the same in-memory map from earlier parts (it stands in
// for a slow database). The X-Cache: HIT/MISS response header lets you SEE the
// cache working: first request MISS, repeat within the TTL is a HIT.
//
// Setup:  docker compose -f 04-redis/docker-compose.yml up -d
// Run:    go run ./04-redis/go
//   curl -i localhost:8080/vms/vm-1   # X-Cache: MISS
//   curl -i localhost:8080/vms/vm-1   # X-Cache: HIT
package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type VM struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	VCPUs int    `json:"vcpus"`
}

// Backing store: pretend this is an expensive database call.
var vms = map[string]VM{
	"vm-1": {ID: "vm-1", Name: "web", VCPUs: 2},
	"vm-2": {ID: "vm-2", Name: "db", VCPUs: 4},
}

var rdb *redis.Client

const cacheTTL = 30 * time.Second // entries expire so stale data self-heals

func main() {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}
	rdb = redis.NewClient(&redis.Options{Addr: addr})

	r := gin.Default()
	r.GET("/vms/:id", getVM)
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

func getVM(c *gin.Context) {
	id := c.Param("id")
	key := "vm:" + id
	ctx := c.Request.Context()

	// 1) Look in the cache. redis.Nil is the sentinel for "key not found" — that
	//    is a normal MISS, not an error. Any OTHER error means Redis itself is
	//    unhappy; we log it and fall through to the store (fail open, not closed).
	if cached, err := rdb.Get(ctx, key).Bytes(); err == nil {
		c.Header("X-Cache", "HIT")
		c.Data(http.StatusOK, "application/json", cached) // serve raw cached JSON
		return
	} else if !errors.Is(err, redis.Nil) {
		log.Printf("redis get error: %v", err)
	}

	// 2) MISS: read the real store.
	vm, ok := vms[id]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "vm not found"})
		return
	}

	// 3) Populate the cache for next time (best-effort; a cache write failure
	//    must not fail the request).
	if b, err := json.Marshal(vm); err == nil {
		if err := rdb.Set(ctx, key, b, cacheTTL).Err(); err != nil {
			log.Printf("redis set error: %v", err)
		}
	}
	c.Header("X-Cache", "MISS")
	c.JSON(http.StatusOK, vm)
}
