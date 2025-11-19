package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	// Get configuration from environment
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081" // Default Products Service port
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://ecommerce_user:password123@localhost/ecommerce?sslmode=disable"
	}

	redisURL := os.Getenv("REDIS_URL")
	if redisURL == "" {
		redisURL = "redis://localhost:6379/0"
	}

	// Initialize database
	fmt.Println("💾 Initializing Products Service database...")
	db, err := InitDatabase(dbURL, redisURL)
	if err != nil {
		log.Fatal("❌ Failed to initialize database:", err)
	}
	defer db.DB.Close()
	defer db.Cache.Close()
	fmt.Println("✅ Database connected")

	// Create API handler
	apiHandler := &APIHandler{DB: db}

	// Setup routes
	mux := http.NewServeMux()
	mux.HandleFunc("/api/products", apiHandler.GetProductsHandler)
	mux.HandleFunc("/api/products/", apiHandler.GetProductHandler)

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"healthy","service":"products"}`)
	})

	fmt.Println()
	fmt.Printf("🚀 Products Service starting on port %s\n", port)
	fmt.Printf("📦 Endpoints:\n")
	fmt.Printf("   GET /api/products - List all products\n")
	fmt.Printf("   GET /api/products/:id - Get product by ID\n")
	fmt.Printf("   GET /health - Health check\n")
	fmt.Println()

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal("Server failed:", err)
	}
}

