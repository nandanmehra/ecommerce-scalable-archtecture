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
		port = "8082" // Default Orders Service port
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://ecommerce_user:password123@localhost/ecommerce?sslmode=disable"
	}

	rabbitmqURL := os.Getenv("RABBITMQ_URL")
	if rabbitmqURL == "" {
		rabbitmqURL = "amqp://guest:guest@localhost:5672/"
	}

	// Initialize database
	fmt.Println("💾 Initializing Orders Service database...")
	db, err := InitDatabase(dbURL)
	if err != nil {
		log.Fatal("❌ Failed to initialize database:", err)
	}
	defer db.DB.Close()
	fmt.Println("✅ Database connected")

	// Initialize message queue
	fmt.Println("📨 Initializing message queue...")
	queue, err := InitQueue(rabbitmqURL)
	if err != nil {
		log.Printf("⚠️  Warning: Failed to connect to RabbitMQ: %v", err)
		log.Println("   Continuing without queue...")
		queue = nil
	} else {
		defer queue.Close()
		fmt.Println("✅ Message queue connected")
	}

	// Create API handler
	apiHandler := &APIHandler{DB: db, Queue: queue}

	// Setup routes
	mux := http.NewServeMux()
	mux.HandleFunc("/api/orders", apiHandler.CreateOrderHandler)
	mux.HandleFunc("/api/orders/", apiHandler.GetOrderHandler)

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status":"healthy","service":"orders"}`)
	})

	fmt.Println()
	fmt.Printf("🚀 Orders Service starting on port %s\n", port)
	fmt.Printf("📦 Endpoints:\n")
	fmt.Printf("   POST /api/orders - Create new order\n")
	fmt.Printf("   GET /api/orders/:id - Get order by ID\n")
	fmt.Printf("   GET /health - Health check\n")
	fmt.Println()

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal("Server failed:", err)
	}
}

