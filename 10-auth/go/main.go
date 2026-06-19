// 10-auth/go: two common auth styles side by side.
//
//   1. API KEY  — a static shared secret in a header. Simple service-to-service auth.
//                 Checked by middleware on protected routes.
//   2. JWT      — POST /login issues a signed token; middleware VERIFIES it and reads
//                 the user out of the claims. Stateless: the server keeps no session,
//                 the signature proves the token wasn't tampered with.
//
// Library: golang-jwt/jwt/v5 (the de-facto Go JWT lib). The signing secret comes
// from JWT_SECRET — never hardcode it.
//
// Try:
//   curl localhost:8080/public
//   curl -H "X-API-Key: dev-key" localhost:8080/apikey
//   TOKEN=$(curl -s -XPOST localhost:8080/login -d '{"user":"alice"}' | jq -r .token)
//   curl -H "Authorization: Bearer $TOKEN" localhost:8080/me
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte(envOr("JWT_SECRET", "dev-secret"))

const apiKey = "dev-key" // in prod: from env/secret store, compared in constant time

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /public", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("no auth needed"))
	})

	// API-key protected.
	mux.Handle("GET /apikey", requireAPIKey(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("api key ok"))
	})))

	// Issue a JWT.
	mux.HandleFunc("POST /login", login)

	// JWT protected: middleware injects the user, handler reads it.
	mux.Handle("GET /me", requireJWT(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"user": r.Header.Get("X-User")})
	})))

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

// requireAPIKey rejects requests without the right X-API-Key header.
func requireAPIKey(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != apiKey {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid api key"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func login(w http.ResponseWriter, r *http.Request) {
	var body struct {
		User string `json:"user"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.User == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "user required"})
		return
	}

	// Claims: who the token is for (sub) and when it expires (exp). Short-lived.
	claims := jwt.RegisteredClaims{
		Subject:   body.User,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(jwtSecret)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "sign failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"token": signed})
}

// requireJWT validates the Bearer token and passes the subject downstream.
func requireJWT(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if raw == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "missing token"})
			return
		}

		claims := &jwt.RegisteredClaims{}
		// Parse verifies the signature AND exp. The keyfunc also pins the algorithm
		// so an attacker can't downgrade to "alg: none".
		_, err := jwt.ParseWithClaims(raw, claims, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return jwtSecret, nil
		})
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid token"})
			return
		}

		r.Header.Set("X-User", claims.Subject)
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
