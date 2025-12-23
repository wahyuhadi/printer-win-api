package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"printer-win-api/utils"
)

func main() {
	// Set mode release untuk production (opsional)
	// gin.SetMode(gin.ReleaseMode)
	
	// Buat router Gin
	router := gin.Default()
	
	// Middleware CORS untuk izinkan akses dari browser
	// Catatan: ini workaround karena ada bug di Gin
	router.Use(func(c *gin.Context) {
		// Set header CORS
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")
		
		// Handle preflight request
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	})
	
	// Daftar route API
	router.GET("/health", utils.HealthHandler)                    // Cek kesehatan API
	router.GET("/api/printers", utils.GetPrintersHandler)         // Ambil semua printer
	router.GET("/api/printers/:name", utils.GetPrinterByNameHandler) // Ambil printer berdasarkan nama
	
	// Endpoint root untuk info API
	router.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"service": "Printer Status API",
			"version": "1.0.0",
			"endpoints": gin.H{
				"GET /health":           "Health check",
				"GET /api/printers":     "Get all printers",
				"GET /api/printers/:name": "Get printer by name",
			},
		})
	})
	
	// Jalankan server di port 8080
	port := ":8080"
	fmt.Printf("Starting Printer Status API server on port %s\n", port)
	fmt.Printf("API endpoints:\n")
	fmt.Printf("  GET http://localhost%s/health\n", port)
	fmt.Printf("  GET http://localhost%s/api/printers\n", port)
	fmt.Printf("  GET http://localhost%s/api/printers/:name\n", port)
	
	// Start server
	if err := router.Run(port); err != nil {
		fmt.Printf("Failed to start server: %v\n", err)
	}
}
