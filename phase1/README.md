# Phase 1: SQLite Only (10 Users)

Simple e-commerce website with SQLite database - perfect for learning and small applications.

## Features

- 🛍️ Product catalog
- 🛒 Shopping cart
- 💳 Order placement
- 📦 SQLite database
- 🎨 Modern CSS design

## Quick Start

```bash
cd phase1
go mod download
go run .
```

Visit http://localhost:8080

## Architecture

- **Database**: SQLite (file-based)
- **Cache**: None
- **Load Balancing**: None
- **Capacity**: 10-50 users

## Files

- `main.go` - Server entry point
- `models.go` - Database operations (SQLite)
- `handlers.go` - API handlers
- `templates.go` - HTML templates
- `static/style.css` - CSS styling

## Next Phase

When you need to scale to 100+ users, see `../phase2/`

