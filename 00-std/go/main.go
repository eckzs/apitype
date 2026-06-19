// 00-std: HTTP requests & responses using ONLY the standard library (net/http).
//
// Mental model if you come from other backends:
//   - http.ServeMux        ~ Express app / Spring DispatcherServlet / ASP.NET routing
//   - http.HandlerFunc     ~ a single route handler (controller action)
//   - http.ResponseWriter  ~ the `res` object (you write headers/status/body by hand)
//   - *http.Request        ~ the `req` object (method, url, headers, body)
//
// Key idea: stdlib gives you NO magic. No auto JSON, no auto param binding,
// no auto validation. You do everything explicitly. That's the point of this file:
// see what gin hides from you (compare with ../../01-framework/go).
//
// Run:  go run ./00-std/go     then hit http://localhost:8080
package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// ---------------------------------------------------------------------------
// Domain types
// ---------------------------------------------------------------------------

// The `json:"..."` struct tags control marshal/unmarshal field names.
// Fields MUST be exported (capitalized) for encoding/json to see them.
// A lowercase field like `slug` would be invisible to JSON entirely.
type VM struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	VCPUs int    `json:"vcpus"`
}

// Input DTO: what the client is allowed to send when creating a VM.
// Separating input from the stored model is a good habit (clients don't set IDs).
type CreateVMInput struct {
	Name  string `json:"name"`
	VCPUs int    `json:"vcpus"`
}

// Fake in-memory store so the example is self-contained.
var vms = map[string]VM{
	"vm-1": {ID: "vm-1", Name: "web", VCPUs: 2},
	"vm-2": {ID: "vm-2", Name: "db", VCPUs: 4},
}

// ---------------------------------------------------------------------------
// Helpers: in stdlib you write these yourself (gin has them built in as c.JSON)
// ---------------------------------------------------------------------------

// writeJSON centralizes the 3 things every JSON response needs:
// 1) Content-Type header  2) status code  3) the encoded body.
// ORDER MATTERS: Header().Set must come BEFORE WriteHeader, and WriteHeader
// before any Write. Once you WriteHeader you can't change status/headers.
func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	// json.NewEncoder writes straight to the stream (no intermediate []byte).
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("encode error: %v", err)
	}
}

// writeError: a consistent error envelope { "error": "..." }.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// ---------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------

// GET /ping  -> health check, the simplest possible handler.
func handlePing(w http.ResponseWriter, r *http.Request) {
	// stdlib's old ServeMux did NOT match by method, so you guard manually.
	// (Go 1.22+ supports method+pattern in the mux; we show the manual way
	//  first because tons of existing code looks like this.)
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "use GET")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"message": "pong"})
}

// /vms  -> dispatch by method (one URL, two behaviors).
// This manual switch is exactly what a router does for you.
func handleVMs(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		listVMs(w, r)
	case http.MethodPost:
		createVM(w, r)
	default:
		writeError(w, http.StatusMethodNotAllowed, "use GET or POST")
	}
}

// GET /vms?limit=N  -> reading QUERY parameters.
func listVMs(w http.ResponseWriter, r *http.Request) {
	// Query values are always strings and always optional; parse + default yourself.
	limit := len(vms)
	if q := r.URL.Query().Get("limit"); q != "" {
		n, err := strconv.Atoi(q)
		if err != nil || n < 0 {
			writeError(w, http.StatusBadRequest, "limit must be a non-negative integer")
			return
		}
		limit = n
	}

	out := make([]VM, 0, len(vms))
	for _, v := range vms {
		if len(out) >= limit {
			break
		}
		out = append(out, v)
	}
	writeJSON(w, http.StatusOK, out)
}

// POST /vms  -> reading and validating a JSON BODY.
func createVM(w http.ResponseWriter, r *http.Request) {
	var in CreateVMInput

	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // reject typos / unexpected fields instead of silently ignoring

	if err := dec.Decode(&in); err != nil {
		// Distinguish "client sent garbage" from real failures if you want;
		// here we treat any decode failure as a 400.
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}

	// Validation is 100% manual in stdlib (gin has binding tags for this).
	if err := validateCreate(in); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	vm := VM{
		ID:    "vm-" + strconv.Itoa(len(vms)+1),
		Name:  in.Name,
		VCPUs: in.VCPUs,
	}
	vms[vm.ID] = vm
	writeJSON(w, http.StatusCreated, vm) // 201 for "created"
}

func validateCreate(in CreateVMInput) error {
	if strings.TrimSpace(in.Name) == "" {
		return errors.New("name is required")
	}
	if in.VCPUs < 1 {
		return errors.New("vcpus must be >= 1")
	}
	return nil
}

// GET /vms/{id}  -> reading a PATH parameter.
// With the classic mux there are no named path params: you parse the URL string
// yourself. (Go 1.22+ lets you register "/vms/{id}" and call r.PathValue("id").)
func handleVMByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "use GET")
		return
	}
	// strip the "/vms/" prefix to get the id segment.
	id := strings.TrimPrefix(r.URL.Path, "/vms/")
	if id == "" || strings.Contains(id, "/") {
		writeError(w, http.StatusBadRequest, "expected /vms/{id}")
		return
	}
	vm, ok := vms[id]
	if !ok {
		writeError(w, http.StatusNotFound, "vm not found")
		return
	}
	writeJSON(w, http.StatusOK, vm)
}

// ---------------------------------------------------------------------------
// Wiring
// ---------------------------------------------------------------------------

func main() {
	mux := http.NewServeMux() // explicit mux > the global default mux

	mux.HandleFunc("/ping", handlePing)
	mux.HandleFunc("/vms", handleVMs)     // exact match: /vms
	mux.HandleFunc("/vms/", handleVMByID) // trailing slash = subtree: /vms/anything

	log.Println("std server on http://localhost:8080")
	// ListenAndServe blocks; it only returns on error.
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
