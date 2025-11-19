package main

import (
	"database/sql"
	"time"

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
	DB *sql.DB
}

// InitDB initializes the database and creates tables
func InitDB(dbPath string) (*Database, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	// Create tables
	queries := []string{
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

	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return nil, err
		}
	}

	return &Database{DB: db}, nil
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
		_, err := d.DB.Exec(
			"INSERT INTO products (name, description, price, image_url, stock) VALUES (?, ?, ?, ?, ?)",
			p.Name, p.Description, p.Price, p.ImageURL, p.Stock,
		)
		if err != nil {
			return err
		}
	}

	return nil
}

// GetProducts retrieves all products
func (d *Database) GetProducts() ([]Product, error) {
	rows, err := d.DB.Query("SELECT id, name, description, price, image_url, stock FROM products ORDER BY id")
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

	return products, nil
}

// GetProduct retrieves a single product by ID
func (d *Database) GetProduct(id int) (*Product, error) {
	var p Product
	err := d.DB.QueryRow(
		"SELECT id, name, description, price, image_url, stock FROM products WHERE id = ?",
		id,
	).Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.ImageURL, &p.Stock)

	if err != nil {
		return nil, err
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

	// Create order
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

		// Update stock
		_, err = tx.Exec(
			"UPDATE products SET stock = stock - ? WHERE id = ?",
			item.Quantity, item.ProductID,
		)
		if err != nil {
			return 0, err
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return orderID, nil
}

// GetOrders retrieves orders for a user
func (d *Database) GetOrders(userID string) ([]Order, error) {
	rows, err := d.DB.Query(
		"SELECT id, user_id, total, status, created_at FROM orders WHERE user_id = ? ORDER BY created_at DESC",
		userID,
	)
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
		itemRows, err := d.DB.Query(
			"SELECT product_id, name, price, quantity FROM order_items WHERE order_id = ?",
			o.ID,
		)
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

