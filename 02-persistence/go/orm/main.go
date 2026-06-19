// 02-persistence/go/orm: the SAME VM API again, Postgres via GORM (an ORM).
// Read side by side with ../raw to see what the ORM automates.
//
//   raw (../raw)                          GORM (this file)
//   ------------------------------------  ------------------------------------
//   write SQL strings by hand             methods: db.Find / db.Create / db.First
//   rows.Scan(&vm.ID, &vm.Name, ...)      struct mapping (columns <-> fields)
//   pgx.ErrNoRows                         gorm.ErrRecordNotFound
//   RETURNING id (written by you)         GORM adds RETURNING for you on insert
//
// Tradeoff: less boilerplate, but the generated SQL is hidden — for hot paths
// or complex queries you still drop down to raw SQL. ORMs are not a free lunch.
//
// Setup:  docker compose -f 02-persistence/docker-compose.yml up -d --wait
// Run:    go run ./02-persistence/go/orm     then hit http://localhost:8080
package main

import (
	"errors"
	"log"
	"net/http"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// The model. GORM maps struct <-> table from these tags:
//   - the `default` expression tells GORM the DB generates the id, so it omits
//     id on INSERT and reads the value back (matches schema.sql's sequence).
//   - column:vcpus pins the column name (GORM would otherwise guess from the
//     field name, and "VCPUs" does not snake_case cleanly).
//   - json tags keep the API response identical to every other example.
type VM struct {
	ID    string `gorm:"primaryKey;default:('vm-' || nextval('vm_id_seq'))" json:"id"`
	Name  string `gorm:"not null" json:"name"`
	VCPUs int    `gorm:"column:vcpus;not null" json:"vcpus"`
}

// Without this GORM would infer the table name from the struct; we pin it to
// the table schema.sql created.
func (VM) TableName() string { return "vms" }

type CreateVMInput struct {
	Name  string `json:"name"  binding:"required"`
	VCPUs int    `json:"vcpus" binding:"required,min=1"`
}

var db *gorm.DB

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://api:secret@localhost:5432/apitypes"
	}

	var err error
	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		// Log the SQL GORM generates — useful while learning so the "magic" is
		// visible. Drop to logger.Silent in production.
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("connect db (is docker compose up?): %v", err)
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

func listVMs(c *gin.Context) {
	q := db.WithContext(c).Order("id")
	if s := c.Query("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be a non-negative integer"})
			return
		}
		q = q.Limit(n)
	}

	vms := []VM{} // non-nil so empty result serializes as []
	if err := q.Find(&vms).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, vms)
}

func createVM(c *gin.Context) {
	var in CreateVMInput
	if err := c.ShouldBindJSON(&in); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// ID is left zero; the DB default fills it and GORM reads it back into vm.ID.
	vm := VM{Name: in.Name, VCPUs: in.VCPUs}
	if err := db.WithContext(c).Create(&vm).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, vm)
}

func getVM(c *gin.Context) {
	var vm VM
	err := db.WithContext(c).First(&vm, "id = ?", c.Param("id")).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "vm not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, vm)
}
