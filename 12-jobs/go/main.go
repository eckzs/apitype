// 12-jobs/go: offload slow work to a BACKGROUND WORKER via a Redis queue.
//
// Pattern: the HTTP handler shouldn't do slow work (sending email, resizing images)
// inline — it would tie up the request. Instead it ENQUEUES a job and returns 202
// immediately. A separate worker pulls jobs off the queue and processes them.
//
// The queue here is a Redis LIST:
//   - producer: LPUSH job onto the left.
//   - worker:   BRPOP blocks until a job appears, pops from the right (FIFO).
// BRPOP means the worker sleeps instead of busy-polling.
//
// In Go the worker is just a goroutine sharing the process. (At scale you'd run the
// worker as a SEPARATE deployment so it scales independently of the API.)
//
// Run:  docker compose -f 04-redis/docker-compose.yml up -d   (reuse the redis box)
//       go run ./12-jobs/go
//       curl -XPOST localhost:8080/jobs -d '{"email":"a@b.com"}'
package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

const queueKey = "jobs"

type Job struct {
	Email string `json:"email"`
}

func main() {
	rdb := redis.NewClient(&redis.Options{Addr: envOr("REDIS_ADDR", "localhost:6379")})
	ctx := context.Background()

	// Start the worker in the background before serving requests.
	go worker(ctx, rdb)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /jobs", func(w http.ResponseWriter, r *http.Request) {
		var job Job
		if err := json.NewDecoder(r.Body).Decode(&job); err != nil || job.Email == "" {
			http.Error(w, "email required", http.StatusBadRequest)
			return
		}
		payload, _ := json.Marshal(job)
		// Enqueue and return immediately — the client doesn't wait for processing.
		if err := rdb.LPush(ctx, queueKey, payload).Err(); err != nil {
			http.Error(w, "enqueue failed", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusAccepted) // 202: accepted, will be processed later
		w.Write([]byte(`{"status":"queued"}`))
	})

	log.Println("API on :8080, worker draining queue 'jobs'")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func worker(ctx context.Context, rdb *redis.Client) {
	for {
		// Block up to 5s for a job. BRPOP returns [key, value].
		res, err := rdb.BRPop(ctx, 5*time.Second, queueKey).Result()
		if err == redis.Nil {
			continue // timed out with nothing in the queue; loop again
		}
		if err != nil {
			log.Printf("worker: brpop error: %v", err)
			time.Sleep(time.Second) // back off on connection trouble
			continue
		}

		var job Job
		if err := json.Unmarshal([]byte(res[1]), &job); err != nil {
			log.Printf("worker: bad job payload: %v", err)
			continue
		}
		process(job)
	}
}

func process(job Job) {
	log.Printf("worker: sending email to %s…", job.Email)
	time.Sleep(2 * time.Second) // pretend the slow work happens here
	log.Printf("worker: done %s", job.Email)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
