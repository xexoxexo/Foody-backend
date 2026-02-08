package main

import (
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Konfigurasi CORS agar Frontend (Port 5173) bisa mengakses Backend (Port 8080)
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"}, // Izinkan frontend React
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// API Group
	api := r.Group("/api")
	{
		// Contoh Route GET
		api.GET("/food", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"status": "success",
				"data": []gin.H{
					{"id": 1, "name": "Nasi Goreng Spesial", "price": 25000, "category": "Main Course"},
					{"id": 2, "name": "Es Jeruk Segar", "price": 8000, "category": "Beverage"},
					{"id": 3, "name": "Sate Ayam Madura", "price": 30000, "category": "Main Course"},
				},
			})
		})

		// Contoh Route POST (untuk menerima pesanan misalnya)
		api.POST("/order", func(c *gin.Context) {
			// Struct untuk validasi input
			type OrderInput struct {
				FoodID   int    `json:"food_id" binding:"required"`
				Quantity int    `json:"quantity" binding:"required"`
				Notes    string `json:"notes"`
			}

			var input OrderInput
			if err := c.ShouldBindJSON(&input); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}

			// Proses order di sini (simpan ke database, dll)
			// ...

			c.JSON(http.StatusOK, gin.H{
				"status":  "success",
				"message": "Order berhasil diterima!",
				"order":   input,
			})
		})
	}

	// Jalankan server di port 8080
	r.Run(":8080")
}
