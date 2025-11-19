package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
	_ "modernc.org/sqlite"
)

// Product represents an item in the store
type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	ImageURL    string  `json:"image_url"`
	Stock       int     `json:"stock"`
}

// CartItem represents an item in the shopping cart
type CartItem struct {
	ProductID int     `json:"product_id"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	Quantity  int     `json:"quantity"`
	ImageURL  string  `json:"image_url"`
}

// Order represents a customer order
type Order struct {
	ID        int         `json:"id"`
	UserID    string      `json:"user_id"`
	Total     float64     `json:"total"`
	Status    string      `json:"status"`
	CreatedAt time.Time   `json:"created_at"`
	Items     []OrderItem `json:"items"`
}

// OrderItem represents an item in an order
type OrderItem struct {
	ProductID int     `json:"product_id"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	Quantity  int     `json:"quantity"`
}

// Database represents the database connection
type Database struct {
	DB     *sql.DB
	Cache  *Cache
	DBType string // "postgres" or "sqlite"
}

// InitDB initializes the database and creates tables
func InitDB(config *Config, cache *Cache) (*Database, error) {
	var db *sql.DB
	var err error
	var dbType string

	// Connect to database based on type
	if config.DatabaseType == "postgres" {
		dbType = "postgres"
		dbURL := config.GetDatabaseURL()
		db, err = sql.Open("postgres", dbURL)
		if err != nil {
			return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
		}
	} else {
		dbType = "sqlite"
		db, err = sql.Open("sqlite", config.DatabasePath)
		if err != nil {
			return nil, fmt.Errorf("failed to connect to SQLite: %w", err)
		}
	}

	// Configure connection pooling
	db.SetMaxOpenConns(config.MaxOpenConns)
	db.SetMaxIdleConns(config.MaxIdleConns)
	db.SetConnMaxLifetime(time.Duration(config.ConnMaxLifetime) * time.Minute)

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	database := &Database{
		DB:     db,
		Cache:  cache,
		DBType: dbType,
	}

	// Create tables
	if err := database.createTables(); err != nil {
		return nil, fmt.Errorf("failed to create tables: %w", err)
	}

	return database, nil
}

// createTables creates database tables with database-specific SQL
func (d *Database) createTables() error {
	var queries []string

	if d.DBType == "postgres" {
		// PostgreSQL syntax
		queries = []string{
			`CREATE TABLE IF NOT EXISTS products (
				id SERIAL PRIMARY KEY,
				name VARCHAR(255) NOT NULL,
				description TEXT,
				price DECIMAL(10,2) NOT NULL,
				image_url VARCHAR(500),
				stock INTEGER DEFAULT 0
			)`,
			`CREATE TABLE IF NOT EXISTS orders (
				id SERIAL PRIMARY KEY,
				user_id VARCHAR(255) NOT NULL,
				total DECIMAL(10,2) NOT NULL,
				status VARCHAR(50) DEFAULT 'pending',
				created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
			)`,
			`CREATE TABLE IF NOT EXISTS order_items (
				id SERIAL PRIMARY KEY,
				order_id INTEGER NOT NULL,
				product_id INTEGER NOT NULL,
				name VARCHAR(255) NOT NULL,
				price DECIMAL(10,2) NOT NULL,
				quantity INTEGER NOT NULL,
				FOREIGN KEY (order_id) REFERENCES orders(id) ON DELETE CASCADE
			)`,
			// Create indexes for performance
			`CREATE INDEX IF NOT EXISTS idx_products_name ON products(name)`,
			`CREATE INDEX IF NOT EXISTS idx_orders_user_id ON orders(user_id)`,
			`CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at)`,
			`CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items(order_id)`,
		}
	} else {
		// SQLite syntax
		queries = []string{
			`CREATE TABLE IF NOT EXISTS products (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				name TEXT NOT NULL,
				description TEXT,
				price REAL NOT NULL,
				image_url TEXT,
				stock INTEGER DEFAULT 0
			)`,
			`CREATE TABLE IF NOT EXISTS orders (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				user_id TEXT NOT NULL,
				total REAL NOT NULL,
				status TEXT DEFAULT 'pending',
				created_at DATETIME DEFAULT CURRENT_TIMESTAMP
			)`,
			`CREATE TABLE IF NOT EXISTS order_items (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				order_id INTEGER NOT NULL,
				product_id INTEGER NOT NULL,
				name TEXT NOT NULL,
				price REAL NOT NULL,
				quantity INTEGER NOT NULL,
				FOREIGN KEY (order_id) REFERENCES orders(id)
			)`,
		}
	}

	for _, query := range queries {
		if _, err := d.DB.Exec(query); err != nil {
			return err
		}
	}

	return nil
}

// SeedProducts adds sample products to the database
func (d *Database) SeedProducts() error {
	products := []Product{
		{Name: "Laptop", Description: "High-performance laptop for work and gaming", Price: 999.99, ImageURL: "https://via.placeholder.com/300x200?text=Laptop", Stock: 50},
		{Name: "Smartphone", Description: "Latest smartphone with advanced features", Price: 699.99, ImageURL: "https://via.placeholder.com/300x200?text=Smartphone", Stock: 100},
		{Name: "Headphones", Description: "Wireless noise-cancelling headphones", Price: 199.99, ImageURL: "https://via.placeholder.com/300x200?text=Headphones", Stock: 75},
		{Name: "Smart Watch", Description: "Fitness tracking smartwatch", Price: 299.99, ImageURL: "https://via.placeholder.com/300x200?text=Smart+Watch", Stock: 60},
		{Name: "Tablet", Description: "10-inch tablet for reading and browsing", Price: 399.99, ImageURL: "https://via.placeholder.com/300x200?text=Tablet", Stock: 40},
		{Name: "Camera", Description: "Professional DSLR camera", Price: 1299.99, ImageURL: "https://via.placeholder.com/300x200?text=Camera", Stock: 25},
		{Name: "Keyboard", Description: "Mechanical gaming keyboard", Price: 149.99, ImageURL: "https://via.placeholder.com/300x200?text=Keyboard", Stock: 80},
		{Name: "Mouse", Description: "Wireless gaming mouse", Price: 79.99, ImageURL: "https://via.placeholder.com/300x200?text=Mouse", Stock: 90},
	}

	// Check if products already exist
	var count int
	d.DB.QueryRow("SELECT COUNT(*) FROM products").Scan(&count)
	if count > 0 {
		return nil
	}

	// Insert products
	for _, p := range products {
		var err error
		if d.DBType == "postgres" {
			_, err = d.DB.Exec(
				"INSERT INTO products (name, description, price, image_url, stock) VALUES ($1, $2, $3, $4, $5)",
				p.Name, p.Description, p.Price, p.ImageURL, p.Stock,
			)
		} else {
			_, err = d.DB.Exec(
				"INSERT INTO products (name, description, price, image_url, stock) VALUES (?, ?, ?, ?, ?)",
				p.Name, p.Description, p.Price, p.ImageURL, p.Stock,
			)
		}
		if err != nil {
			return err
		}
	}

	// Clear cache after seeding
	if d.Cache != nil {
		d.Cache.Delete(CacheKeyProducts)
	}

	return nil
}

// GetProducts retrieves all products (with caching)
func (d *Database) GetProducts() ([]Product, error) {
	// Try to get from cache first
	if d.Cache != nil {
		var cachedProducts []Product
		if err := d.Cache.Get(CacheKeyProducts, &cachedProducts); err == nil {
			return cachedProducts, nil
		}
	}

	// Query from database
	query := "SELECT id, name, description, price, image_url, stock FROM products ORDER BY id"
	rows, err := d.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.ImageURL, &p.Stock); err != nil {
			return nil, err
		}
		products = append(products, p)
	}

	// Cache the results for 5 minutes
	if d.Cache != nil {
		d.Cache.Set(CacheKeyProducts, products, 5*time.Minute)
	}

	return products, nil
}

// GetProduct retrieves a single product by ID (with caching)
func (d *Database) GetProduct(id int) (*Product, error) {
	// Try to get from cache first
	cacheKey := fmt.Sprintf(CacheKeyProduct, id)
	if d.Cache != nil {
		var cachedProduct Product
		if err := d.Cache.Get(cacheKey, &cachedProduct); err == nil {
			return &cachedProduct, nil
		}
	}

	// Query from database
	var query string
	if d.DBType == "postgres" {
		query = "SELECT id, name, description, price, image_url, stock FROM products WHERE id = $1"
	} else {
		query = "SELECT id, name, description, price, image_url, stock FROM products WHERE id = ?"
	}

	var p Product
	var err error
	if d.DBType == "postgres" {
		err = d.DB.QueryRow(query, id).Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.ImageURL, &p.Stock)
	} else {
		err = d.DB.QueryRow(query, id).Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.ImageURL, &p.Stock)
	}

	if err != nil {
		return nil, err
	}

	// Cache the result for 10 minutes
	if d.Cache != nil {
		d.Cache.Set(cacheKey, p, 10*time.Minute)
	}

	return &p, nil
}

// CreateOrder creates a new order
func (d *Database) CreateOrder(userID string, items []CartItem) (int64, error) {
	tx, err := d.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	// Calculate total
	var total float64
	for _, item := range items {
		total += item.Price * float64(item.Quantity)
	}

	// Create order - use database-specific syntax
	if d.DBType == "postgres" {
		orderQuery := "INSERT INTO orders (user_id, total, status) VALUES ($1, $2, $3) RETURNING id"
		var orderID int64
		err = tx.QueryRow(orderQuery, userID, total, "pending").Scan(&orderID)
		if err != nil {
			return 0, err
		}
		
		// Add order items
		for _, item := range items {
			_, err := tx.Exec(
				"INSERT INTO order_items (order_id, product_id, name, price, quantity) VALUES ($1, $2, $3, $4, $5)",
				orderID, item.ProductID, item.Name, item.Price, item.Quantity,
			)
			if err != nil {
				return 0, err
			}

			// Update stock and invalidate cache
			_, err = tx.Exec(
				"UPDATE products SET stock = stock - $1 WHERE id = $2",
				item.Quantity, item.ProductID,
			)
			if err != nil {
				return 0, err
			}

			// Invalidate cache for this product
			if d.Cache != nil {
				d.Cache.Delete(fmt.Sprintf(CacheKeyProduct, item.ProductID))
			}
		}

		if err := tx.Commit(); err != nil {
			return 0, err
		}

		// Invalidate products list cache
		if d.Cache != nil {
			d.Cache.Delete(CacheKeyProducts)
		}

		return orderID, nil
	} else {
		// SQLite
		result, err := tx.Exec(
			"INSERT INTO orders (user_id, total, status) VALUES (?, ?, ?)",
			userID, total, "pending",
		)
		if err != nil {
			return 0, err
		}

		orderID, err := result.LastInsertId()
		if err != nil {
			return 0, err
		}

		// Add order items
		for _, item := range items {
			_, err := tx.Exec(
				"INSERT INTO order_items (order_id, product_id, name, price, quantity) VALUES (?, ?, ?, ?, ?)",
				orderID, item.ProductID, item.Name, item.Price, item.Quantity,
			)
			if err != nil {
				return 0, err
			}

			// Update stock and invalidate cache
			_, err = tx.Exec(
				"UPDATE products SET stock = stock - ? WHERE id = ?",
				item.Quantity, item.ProductID,
			)
			if err != nil {
				return 0, err
			}

			// Invalidate cache for this product
			if d.Cache != nil {
				d.Cache.Delete(fmt.Sprintf(CacheKeyProduct, item.ProductID))
			}
		}

		if err := tx.Commit(); err != nil {
			return 0, err
		}

		// Invalidate products list cache
		if d.Cache != nil {
			d.Cache.Delete(CacheKeyProducts)
		}

		return orderID, nil
	}
}

// GetOrders retrieves orders for a user
func (d *Database) GetOrders(userID string) ([]Order, error) {
	var query string
	if d.DBType == "postgres" {
		query = "SELECT id, user_id, total, status, created_at FROM orders WHERE user_id = $1 ORDER BY created_at DESC"
	} else {
		query = "SELECT id, user_id, total, status, created_at FROM orders WHERE user_id = ? ORDER BY created_at DESC"
	}

	rows, err := d.DB.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []Order
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.Total, &o.Status, &o.CreatedAt); err != nil {
			return nil, err
		}

		// Get order items
		var itemQuery string
		if d.DBType == "postgres" {
			itemQuery = "SELECT product_id, name, price, quantity FROM order_items WHERE order_id = $1"
		} else {
			itemQuery = "SELECT product_id, name, price, quantity FROM order_items WHERE order_id = ?"
		}

		itemRows, err := d.DB.Query(itemQuery, o.ID)
		if err != nil {
			return nil, err
		}

		for itemRows.Next() {
			var item OrderItem
			if err := itemRows.Scan(&item.ProductID, &item.Name, &item.Price, &item.Quantity); err != nil {
				itemRows.Close()
				return nil, err
			}
			o.Items = append(o.Items, item)
		}
		itemRows.Close()

		orders = append(orders, o)
	}

	return orders, nil
}
