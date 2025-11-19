# Quick Start: Phase 2 (PostgreSQL + Redis)

## Option 1: Use SQLite (Default - No Setup Required)

Just run the application - it works out of the box:

```bash
go run .
```

## Option 2: Use PostgreSQL + Redis

### 1. Install PostgreSQL and Redis

**macOS:**
```bash
brew install postgresql@15 redis
brew services start postgresql@15
brew services start redis
```

**Linux:**
```bash
sudo apt-get install postgresql redis-server
sudo systemctl start postgresql
sudo systemctl start redis
```

### 2. Create PostgreSQL Database

```bash
sudo -u postgres psql
```

In PostgreSQL:
```sql
CREATE USER ecommerce_user WITH PASSWORD 'password123';
CREATE DATABASE ecommerce OWNER ecommerce_user;
GRANT ALL PRIVILEGES ON DATABASE ecommerce TO ecommerce_user;
\q
```

### 3. Set Environment Variables

```bash
export DATABASE_TYPE=postgres
export DATABASE_URL="postgres://ecommerce_user:password123@localhost/ecommerce?sslmode=disable"
export REDIS_ENABLED=true
export REDIS_URL="redis://localhost:6379/0"
```

### 4. Run the Application

```bash
go run .
```

## Configuration Summary

| Setup | DATABASE_TYPE | REDIS_ENABLED | Performance |
|-------|--------------|---------------|-------------|
| **SQLite (Default)** | `sqlite` | `false` | Good for <100 users |
| **PostgreSQL Only** | `postgres` | `false` | Good for 100-1000 users |
| **PostgreSQL + Redis** | `postgres` | `true` | Best for 100-1000 users |

## Environment Variables

```bash
# Database
DATABASE_TYPE=postgres              # or "sqlite"
DATABASE_URL=postgres://...         # PostgreSQL connection string
DATABASE_PATH=ecommerce.db          # SQLite file path

# Redis
REDIS_ENABLED=true                  # Enable caching
REDIS_URL=redis://localhost:6379/0  # Redis connection

# Connection Pooling (optional)
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=5
DB_CONN_MAX_LIFETIME=5
```

## Verify Setup

**Check PostgreSQL:**
```bash
psql -U ecommerce_user -d ecommerce -c "SELECT COUNT(*) FROM products;"
```

**Check Redis:**
```bash
redis-cli ping
# Should return: PONG
```

## What's New in Phase 2?

✅ **PostgreSQL Support** - Better concurrency and performance  
✅ **Redis Caching** - Faster response times  
✅ **Connection Pooling** - Efficient database connections  
✅ **Automatic Table Creation** - No manual setup needed  
✅ **Backward Compatible** - Still works with SQLite  

## Next Steps

- Test with load tester: `go run cmd/loadtest/main.go`
- Monitor performance improvements
- Ready for Phase 3 (Load Balancing)

For detailed setup instructions, see `PHASE2_SETUP.md`


