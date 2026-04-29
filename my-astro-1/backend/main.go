package main

import (
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type DataDokumen struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	NoDok     string    `json:"no_dok"`
	Judul     string    `json:"judul"`
	Tahun     int       `json:"tahun"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

var db *gorm.DB

const (
	StatusBaru      = "Baru"
	StatusLama      = "Lama"
	StatusPerbaikan = "Perlu Diperbaiki"
	StatusPublish   = "Publish"
)

func initDB() {
	dsn := "host=localhost user=postgres password=root dbname=jdih port=5432 sslmode=disable"
	var err error

	db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Gagal koneksi DB: " + err.Error())
	}

	db.AutoMigrate(&DataDokumen{})
}

func seedData() {
	var count int64
	db.Model(&DataDokumen{}).Count(&count)

	if count == 0 {
		db.Create(&[]DataDokumen{
			{NoDok: "001", Judul: "Dokumen A", Tahun: 2024, Status: StatusBaru},
			{NoDok: "002", Judul: "Dokumen B", Tahun: 2023, Status: StatusLama},
			{NoDok: "003", Judul: "Dokumen C", Tahun: 2024, Status: StatusPublish},
			{NoDok: "004", Judul: "Dokumen D", Tahun: 2024, Status: StatusPerbaikan},
		})
	}
}

func main() {
	initDB()
	seedData()

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{"GET"},
		AllowHeaders: []string{"Origin", "Content-Type"},
	}))

	r.GET("/api/stats", func(c *gin.Context) {
		type Result struct {
			Status string
			Total  int
		}

		var results []Result

		db.Model(&DataDokumen{}).
			Select("status, count(*) as total").
			Group("status").
			Find(&results)

		stats := map[string]int{
			"dokumen_baru":     0,
			"dokumen_lama":     0,
			"perlu_diperbaiki": 0,
			"telah_publish":    0,
		}

		for _, r := range results {
			switch r.Status {
			case StatusBaru:
				stats["dokumen_baru"] = r.Total
			case StatusLama:
				stats["dokumen_lama"] = r.Total
			case StatusPerbaikan:
				stats["perlu_diperbaiki"] = r.Total
			case StatusPublish:
				stats["telah_publish"] = r.Total
			}
		}

		c.JSON(http.StatusOK, stats)
	})

	r.Run(":8080")
}