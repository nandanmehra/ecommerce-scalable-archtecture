package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

type Database struct {
	DB    *sql.DB
	Cache *redis.Client
}

func InitDatabase(dbURL string, redisURL string) (*Database, error) {
	// Connect to PostgreSQL
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Connect to Redis
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse Redis URL: %w", err)
	}

	cache := redis.NewClient(opt)
	if err := cache.Ping(cache.Context()).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	// Create tables
	if err := createTables(db); err != nil {
		return nil, fmt.Errorf("failed to create tables: %w", err)
	}

	return &Database{DB: db, Cache: cache}, nil
}

func createTables(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS products (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		description TEXT,
		price DECIMAL(10,2) NOT NULL,
		image_url VARCHAR(500),
		stock INTEGER DEFAULT 0
	)`
	_, err := db.Exec(query)
	return err
}

func (d *Database) GetProducts() ([]Product, error) {
	// Check cache first
	cacheKey := "products:all"
	val, err := d.Cache.Get(d.Cache.Context(), cacheKey).Result()
	if err == nil {
		// Cache hit - parse JSON (simplified, use proper JSON unmarshaling)
		// For now, query database
	}

	// Query database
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

	// Cache result (simplified - use proper JSON marshaling)
	_ = val

	return products, nil
}

func (d *Database) GetProduct(id int64) (*Product, error) {
	var p Product
	err := d.DB.QueryRow(
		"SELECT id, name, description, price, image_url, stock FROM products WHERE id = $1",
		id,
	).Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.ImageURL, &p.Stock)

	if err != nil {
		return nil, err
	}

	return &p, nil
}

func (d *Database) UpdateStock(productID int64, quantity int) error {
	_, err := d.DB.Exec(
		"UPDATE products SET stock = stock - $1 WHERE id = $2",
		quantity, productID,
	)
	return err
}

