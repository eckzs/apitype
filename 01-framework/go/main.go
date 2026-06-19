// 01-framework/go (gin): the SAME API as ../../00-std/go, rewritten with the gin framework.
//
// Read this side by side with 00-std/go. Everything you did by hand there
// (method routing, JSON encode/decode, param parsing, validation, error
// envelopes) gin gives you as one-liners. The tradeoff: a dependency and
// some "magic" you should understand before trusting it.
//
// What gin gives you vs stdlib:
//   stdlib                              gin
//   ----------------------------------  ----------------------------------
//   switch r.Method { ... }             r.GET / r.POST (method baked into route)
//   strings.TrimPrefix for path params  c.Param("id")
//   r.URL.Query().Get("limit")          c.Query("limit") / c.DefaultQuery(...)
//   json.NewDecoder(...).Decode(&in)    c.ShouldBindJSON(&in)
//   manual validateCreate(in)           `binding:"required,min=1"` struct tags
//   writeJSON helper you wrote          c.JSON(status, obj)
//
// Setup (run once at repo root):  go get github.com/gin-gonic/gin
// Run:  go run ./01-framework/go    then hit http://localhost:8080
package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type VM struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	VCPUs int    `json:"vcpus"`
}

// Note the extra `binding` tags. gin uses go-playground/validator under the hood:
// "required" => not the zero value, "min=1" => >= 1. Validation now lives on the
// type, not in a separate function. If binding fails gin returns the error and
// you just turn it into a 4xx.
type CreateVMInput struct {
	Name  string `json:"name"  binding:"required"`
	VCPUs int    `json:"vcpus" binding:"required,min=1"`
}

var vms = map[string]VM{
	"vm-1": {ID: "vm-1", Name: "web", VCPUs: 2},
	"vm-2": {ID: "vm-2", Name: "db", VCPUs: 4},
}

func main() {
	// gin.Default() = engine + Logger + Recovery middleware (panics become 500s).
	// Use gin.New() if you want zero middleware and to add your own.
	r := gin.Default()

	// Method is part of the route declaration. No manual r.Method checks,
	// and a wrong method automatically yields 405 Method Not Allowed.
	r.GET("/ping", handlePing)
	r.GET("/vms", listVMs)
	r.POST("/vms", createVM)
	r.GET("/vms/:id", handleVMByID) // :id is a NAMED path param

	// r.Run wraps http.ListenAndServe.
	if err := r.Run(":8080"); err != nil {
		panic(err)
	}
}

// *gin.Context bundles request + response + helpers. It replaces both
// http.ResponseWriter and *http.Request from the stdlib signature.
func handlePing(c *gin.Context) {
	// c.JSON sets Content-Type, writes the status, and encodes — your writeJSON
	// helper from 00-std, built in. gin.H is just shorthand for map[string]any.
	c.JSON(http.StatusOK, gin.H{"message": "pong"})
}

// GET /vms?limit=N  -> query params with a built-in default.
func listVMs(c *gin.Context) {
	limitStr := c.DefaultQuery("limit", strconv.Itoa(len(vms)))
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be a non-negative integer"})
		return
	}

	out := make([]VM, 0, len(vms))
	for _, v := range vms {
		if len(out) >= limit {
			break
		}
		out = append(out, v)
	}
	c.JSON(http.StatusOK, out)
}

// POST /vms  -> bind + validate the body in ONE call.
func createVM(c *gin.Context) {
	var in CreateVMInput

	// ShouldBindJSON decodes the body AND runs the `binding` validators.
	// On failure it returns an error and you choose the status (here 400).
	// (There is also c.BindJSON which auto-aborts with 400 — being explicit
	//  with ShouldBind* gives you control over the response shape.)
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	vm := VM{
		ID:    "vm-" + strconv.Itoa(len(vms)+1),
		Name:  in.Name,
		VCPUs: in.VCPUs,
	}
	vms[vm.ID] = vm
	c.JSON(http.StatusCreated, vm)
}

// GET /vms/:id  -> named path param, no string slicing.
func handleVMByID(c *gin.Context) {
	id := c.Param("id") // matches the :id segment in the route
	vm, ok := vms[id]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "vm not found"})
		return
	}
	c.JSON(http.StatusOK, vm)
}
