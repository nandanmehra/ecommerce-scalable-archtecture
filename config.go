package main

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds application configuration
type Config struct {
	// Database configuration
	DatabaseURL      string
	DatabaseType     string // "postgres" or "sqlite"
	DatabasePath     string // For SQLite
	
	// Redis configuration
	RedisURL         string
	RedisEnabled     bool
	
	// Server configuration
	Port             string
	
	// Connection pooling
	MaxOpenConns     int
	MaxIdleConns     int
	ConnMaxLifetime  int // in minutes
}

// LoadConfig loads configuration from environment variables with defaults
func LoadConfig() *Config {
	config := &Config{
		// Database - defaults to SQLite for backward compatibility
		DatabaseType:     getEnv("DATABASE_TYPE", "sqlite"),
		DatabaseURL:      getEnv("DATABASE_URL", ""),
		DatabasePath:     getEnv("DATABASE_PATH", "ecommerce.db"),
		
		// Redis - optional, defaults to disabled
		RedisURL:         getEnv("REDIS_URL", "redis://localhost:6379/0"),
		RedisEnabled:     getEnvBool("REDIS_ENABLED", false),
		
		// Server
		Port:             getEnv("PORT", "8080"),
		
		// Connection pooling
		MaxOpenConns:     getEnvInt("DB_MAX_OPEN_CONNS", 25),
		MaxIdleConns:     getEnvInt("DB_MAX_IDLE_CONNS", 5),
		ConnMaxLifetime:  getEnvInt("DB_CONN_MAX_LIFETIME", 5),
	}
	
	return config
}

// getEnv gets environment variable or returns default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvBool gets environment variable as boolean or returns default value
func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.ParseBool(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}

// getEnvInt gets environment variable as integer or returns default value
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			return parsed
		}
	}
	return defaultValue
}

// GetDatabaseURL returns the appropriate database connection string
func (c *Config) GetDatabaseURL() string {
	if c.DatabaseType == "postgres" {
		if c.DatabaseURL != "" {
			return c.DatabaseURL
		}
		// Default PostgreSQL connection string
		return "postgres://postgres:postgres@localhost/ecommerce?sslmode=disable"
	}
	// SQLite
	return c.DatabasePath
}

// String returns a string representation of the config (without sensitive data)
func (c *Config) String() string {
	return fmt.Sprintf(
		"Config{DatabaseType: %s, RedisEnabled: %v, Port: %s, MaxOpenConns: %d, MaxIdleConns: %d}",
		c.DatabaseType, c.RedisEnabled, c.Port, c.MaxOpenConns, c.MaxIdleConns,
	)
}


