# Phase 2: PostgreSQL + Redis (100 Users)

E-commerce website with PostgreSQL database and Redis caching - ready for production with 100+ users.

## Features

- 🛍️ Product catalog with Redis caching
- 🛒 Shopping cart
- 💳 Order placement
- 🐘 PostgreSQL database (or SQLite fallback)
- 🔴 Redis caching layer
- 🎨 Modern CSS design

## Quick Start

### Option 1: SQLite (Default)
```bash
cd phase2
go mod download
go run .
```

### Option 2: PostgreSQL + Redis
```bash
# Set environment variables
export DATABASE_TYPE=postgres
export DATABASE_URL="postgres://user:pass@localhost/ecommerce?sslmode=disable"
export REDIS_ENABLED=true
export REDIS_URL="redis://localhost:6379/0"

# Run
cd phase2
go mod download
go run .
```

## Architecture

- **Database**: PostgreSQL (or SQLite)
- **Cache**: Redis (optional)
- **Connection Pooling**: 25 max connections
- **Capacity**: 100-1000 users

## Files

- `main.go` - Server entry point
- `models.go` - Database operations (PostgreSQL/SQLite + Redis)
- `handlers.go` - API handlers
- `templates.go` - HTML templates
- `config.go` - Configuration management
- `cache.go` - Redis caching layer
- `static/style.css` - CSS styling

## Environment Variables

- `DATABASE_TYPE` - "postgres" or "sqlite" (default: "sqlite")
- `DATABASE_URL` - PostgreSQL connection string
- `REDIS_ENABLED` - Enable Redis (default: false)
- `REDIS_URL` - Redis connection URL
- `PORT` - Server port (default: 8080)

## Next Phase

When you need to scale to 1000+ users, see `../phase3/`
