// INTEGRATION tests: drive the REAL router through httptest, the stdlib tool for
// testing HTTP handlers WITHOUT opening a network port. httptest.NewRecorder()
// captures what the handler writes; router.ServeHTTP runs the full middleware +
// routing + handler chain in-process. This is the Go equivalent of FastAPI's
// TestClient and C#'s WebApplicationFactory.
package vmapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCreateThenGet(t *testing.T) {
	router := NewRouter(NewService())

	// POST /vms
	body, _ := json.Marshal(CreateVMInput{Name: "cache", VCPUs: 3})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/vms", bytes.NewReader(body))
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusCreated, rec.Code)
	var created VM
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &created))
	require.Equal(t, "cache", created.Name)

	// GET /vms/{id} — fetch back what we just created
	rec2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/vms/"+created.ID, nil)
	router.ServeHTTP(rec2, req2)

	require.Equal(t, http.StatusOK, rec2.Code)
}

func TestCreate_ValidationError(t *testing.T) {
	router := NewRouter(NewService())

	body, _ := json.Marshal(CreateVMInput{Name: "x", VCPUs: 0})
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/vms", bytes.NewReader(body))
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusUnprocessableEntity, rec.Code)
}

func TestGet_NotFound(t *testing.T) {
	router := NewRouter(NewService())

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/vms/nope", nil)
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusNotFound, rec.Code)
}
