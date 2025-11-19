package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	// Initialize database
	db, err := InitDB("ecommerce.db")
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer db.DB.Close()

	// Seed products if database is empty
	if err := db.SeedProducts(); err != nil {
		log.Printf("Warning: Failed to seed products: %v", err)
	}

	// Create API handler
	apiHandler := &APIHandler{DB: db}

	// Setup routes
	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("/api/products", apiHandler.GetProductsHandler)
	mux.HandleFunc("/api/product", apiHandler.GetProductHandler)
	mux.HandleFunc("/api/orders", apiHandler.CreateOrderHandler)
	mux.HandleFunc("/api/orders/user", apiHandler.GetOrdersHandler)

	// Static files
	mux.HandleFunc("/", serveIndex)
	mux.HandleFunc("/cart", serveCart)
	mux.HandleFunc("/checkout", serveCheckout)
	mux.HandleFunc("/orders", serveOrders)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("🚀 Phase 1 E-commerce server starting on port %s\n", port)
	fmt.Printf("📦 Visit http://localhost:%s to see the store\n", port)
	fmt.Printf("💾 Database: SQLite (ecommerce.db)\n")
	fmt.Println()
	fmt.Printf("🔧 API endpoints:\n")
	fmt.Printf("   GET  /api/products - List all products\n")
	fmt.Printf("   GET  /api/product?id=X - Get product by ID\n")
	fmt.Printf("   POST /api/orders - Create order\n")
	fmt.Printf("   GET  /api/orders/user?user_id=X - Get user orders\n")
	fmt.Println()

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatal("Server failed:", err)
	}
}

