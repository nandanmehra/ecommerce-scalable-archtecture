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
		port = "8083" // Default Users Service port
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://ecommerce_user:password123@localhost/ecommerce?sslmode=disable"
	}

	// Initialize database
	fmt.Println("💾 Initializing Users Service database...")
	db, err := InitDatabase(dbURL)
	if err != nil {
		log.Fatal("❌ Failed to initialize database:", err)
	}
	defer db.DB.Close()
	fmt.Println("✅ Database connected")

	// Create API handler
	apiHandler := &APIHandler{DB: db}

	// Setup routes
	mux := http.NewServeMux()
	mux.HandleFunc("/api/users/register", apiHandler.RegisterHandler)
	mux.HandleFunc("/api/users/login", apiHandler.LoginHandler)
	mux.HandleFunc("/api/users/", apiHandler.GetUserHandler)

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"healthy","service":"users"}`)
	})

	fmt.Println()
	fmt.Printf("🚀 Users Service starting on port %s\n", port)
	fmt.Printf("📦 Endpoints:\n")
	fmt.Printf("   POST /api/users/register - Register new user\n")
	fmt.Printf("   POST /api/users/login - User login\n")
	fmt.Printf("   GET /api/users/:id - Get user by ID\n")
	fmt.Printf("   GET /health - Health check\n")
	fmt.Println()

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal("Server failed:", err)
	}
}

