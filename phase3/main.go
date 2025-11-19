package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {
	// Load configuration from environment variables
	config := LoadConfig()
	fmt.Printf("📋 Configuration: %s\n", config.String())

	// Initialize Redis cache
	var cache *Cache
	var err error
	if config.RedisEnabled {
		fmt.Println("🔴 Initializing Redis cache...")
		cache, err = NewCache(config.RedisURL, true)
		if err != nil {
			log.Printf("⚠️  Warning: Failed to initialize Redis cache: %v", err)
			log.Println("   Continuing without cache...")
			cache, _ = NewCache("", false)
		} else {
			defer cache.Close()
			fmt.Println("✅ Redis cache connected")
		}
	} else {
		fmt.Println("ℹ️  Redis cache disabled")
		cache, _ = NewCache("", false)
	}

	// Initialize database
	fmt.Printf("💾 Initializing database (%s)...\n", config.DatabaseType)
	db, err := InitDB(config, cache)
	if err != nil {
		log.Fatal("❌ Failed to initialize database:", err)
	}
	defer db.DB.Close()
	fmt.Println("✅ Database connected")

	// Seed products if database is empty
	fmt.Println("🌱 Seeding products...")
	if err := db.SeedProducts(); err != nil {
		log.Printf("⚠️  Warning: Failed to seed products: %v", err)
	}

	// Create API handler
	apiHandler := &APIHandler{DB: db}

	// Setup routes
	mux := http.NewServeMux()

	// Health check endpoints (no middleware)
	mux.HandleFunc("/health", HealthCheckHandler)
	mux.HandleFunc("/ready", ReadinessHandler(db, cache))

	// Create rate limiter (100 requests per minute per IP)
	rateLimiter := NewRateLimiter(100, time.Minute)

	// Apply middleware
	var handler http.Handler = mux
	handler = LoggingMiddleware(handler)
	handler = RateLimitMiddleware(rateLimiter)(handler)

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

	fmt.Println()
	fmt.Printf("🚀 Phase 3 E-commerce server starting on port %s\n", config.Port)
	fmt.Printf("📦 Visit http://localhost:%s to see the store\n", config.Port)
	fmt.Printf("💾 Database: %s\n", config.DatabaseType)
	if config.RedisEnabled {
		fmt.Printf("🔴 Cache: Redis enabled\n")
	} else {
		fmt.Printf("ℹ️  Cache: Disabled\n")
	}
	fmt.Println()
	fmt.Printf("🔧 API endpoints:\n")
	fmt.Printf("   GET  /api/products - List all products\n")
	fmt.Printf("   GET  /api/product?id=X - Get product by ID\n")
	fmt.Printf("   POST /api/orders - Create order\n")
	fmt.Printf("   GET  /api/orders/user?user_id=X - Get user orders\n")
	fmt.Printf("   GET  /health - Health check\n")
	fmt.Printf("   GET  /ready - Readiness check\n")
	fmt.Println()
	fmt.Printf("🛡️  Middleware:\n")
	fmt.Printf("   - Rate limiting: 100 req/min per IP\n")
	fmt.Printf("   - Request logging: Enabled\n")
	fmt.Println()
	fmt.Printf("⚖️  Load Balancing:\n")
	fmt.Printf("   - Run multiple instances: ./scripts/start_instances.sh\n")
	fmt.Printf("   - Configure Nginx: See nginx.conf\n")
	fmt.Println()

	if err := http.ListenAndServe(":"+config.Port, handler); err != nil {
		log.Fatal("Server failed:", err)
	}
}
