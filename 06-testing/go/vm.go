// 06-testing/go: the SAME VM API, but refactored into LAYERS so it can be tested.
//
// Why layers? In earlier parts everything lived in main() — routing, business
// logic and storage tangled together, only testable by booting a real server.
// Here we split responsibilities:
//   - Service : pure business logic (validation, id generation). No HTTP, no DB.
//               -> fast UNIT tests, see service_test.go
//   - NewRouter: the HTTP layer that adapts requests <-> Service.
//               -> INTEGRATION tests through the real router, see handler_test.go
//
// This is the standard handler -> service (-> repository) split. We keep storage
// in a map for brevity; in a real app the Service would call a repository.
package vmapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type VM struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	VCPUs int    `json:"vcpus"`
}

type CreateVMInput struct {
	Name  string `json:"name"`
	VCPUs int    `json:"vcpus"`
}

// Exported sentinel errors so tests can assert on the exact failure with
// errors.Is, instead of matching on error strings.
var (
	ErrInvalidName  = errors.New("name is required")
	ErrInvalidVCPUs = errors.New("vcpus must be >= 1")
)

// Service is the business layer. It knows nothing about HTTP, so its tests are
// plain function calls — no server, no sockets.
type Service struct {
	vms map[string]VM
}

func NewService() *Service {
	return &Service{vms: map[string]VM{
		"vm-1": {ID: "vm-1", Name: "web", VCPUs: 2},
	}}
}

func (s *Service) Create(in CreateVMInput) (VM, error) {
	if strings.TrimSpace(in.Name) == "" {
		return VM{}, ErrInvalidName
	}
	if in.VCPUs < 1 {
		return VM{}, ErrInvalidVCPUs
	}
	vm := VM{ID: "vm-" + strconv.Itoa(len(s.vms)+1), Name: in.Name, VCPUs: in.VCPUs}
	s.vms[vm.ID] = vm
	return vm, nil
}

func (s *Service) Get(id string) (VM, bool) {
	vm, ok := s.vms[id]
	return vm, ok
}

// NewRouter is the HTTP layer. It takes a Service (dependency injection) so a
// test can pass in a fresh or fake Service.
func NewRouter(s *Service) *gin.Engine {
	r := gin.New()

	r.POST("/vms", func(c *gin.Context) {
		var in CreateVMInput
		if err := c.ShouldBindJSON(&in); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		vm, err := s.Create(in)
		if err != nil {
			c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, vm)
	})

	r.GET("/vms/:id", func(c *gin.Context) {
		vm, ok := s.Get(c.Param("id"))
		if !ok {
			c.JSON(http.StatusNotFound, gin.H{"error": "vm not found"})
			return
		}
		c.JSON(http.StatusOK, vm)
	})

	return r
}
