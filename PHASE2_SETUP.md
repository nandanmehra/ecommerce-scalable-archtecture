# Phase 2 Setup: PostgreSQL + Redis

This guide will help you set up PostgreSQL and Redis for Phase 2 (100 users) scaling.

## Prerequisites

1. **PostgreSQL** - Install and set up
2. **Redis** - Install and set up
3. **Environment Variables** - Configure your setup

## Step 1: Install PostgreSQL

### macOS:
```bash
brew install postgresql@15
brew services start postgresql@15
```

### Linux (Ubuntu/Debian):
```bash
sudo apt-get update
sudo apt-get install postgresql postgresql-contrib
sudo systemctl start postgresql
sudo systemctl enable postgresql
```

### Create Database:
```bash
# Create user and database
sudo -u postgres psql

# In PostgreSQL prompt:
CREATE USER ecommerce_user WITH PASSWORD 'your_password';
CREATE DATABASE ecommerce OWNER ecommerce_user;
GRANT ALL PRIVILEGES ON DATABASE ecommerce TO ecommerce_user;
\q
```

## Step 2: Install Redis

### macOS:
```bash
brew install redis
brew services start redis
```

### Linux (Ubuntu/Debian):
```bash
sudo apt-get install redis-server
sudo systemctl start redis-server
sudo systemctl enable redis-server
```

### Verify Redis is running:
```bash
redis-cli ping
# Should return: PONG
```

## Step 3: Configure Environment Variables

Create a `.env` file in the project root (optional, or export directly):

```bash
# Database Configuration
DATABASE_TYPE=postgres
DATABASE_URL=postgres://ecommerce_user:your_password@localhost/ecommerce?sslmode=disable

# Redis Configuration
REDIS_ENABLED=true
REDIS_URL=redis://localhost:6379/0

# Server Configuration
PORT=8080

# Connection Pooling
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=5
DB_CONN_MAX_LIFETIME=5
```

### Export Environment Variables:

```bash
# PostgreSQL
export DATABASE_TYPE=postgres
export DATABASE_URL="postgres://ecommerce_user:your_password@localhost/ecommerce?sslmode=disable"

# Redis
export REDIS_ENABLED=true
export REDIS_URL="redis://localhost:6379/0"

# Connection Pooling (optional, defaults provided)
export DB_MAX_OPEN_CONNS=25
export DB_MAX_IDLE_CONNS=5
export DB_CONN_MAX_LIFETIME=5

# Server Port (optional, defaults to 8080)
export PORT=8080
```

## Step 4: Run the Application

```bash
# Make sure PostgreSQL and Redis are running
# Then start your application:
go run .
```

The application will:
1. Connect to PostgreSQL
2. Create tables automatically
3. Connect to Redis (if enabled)
4. Seed sample products

## Step 5: Verify Setup

### Check PostgreSQL:
```bash
psql -U ecommerce_user -d ecommerce -c "SELECT COUNT(*) FROM products;"
```

### Check Redis:
```bash
redis-cli
> KEYS *
> GET products:all
```

## Configuration Options

### Use SQLite (Default - No setup required):
```bash
# No environment variables needed
# Uses ecommerce.db file
go run .
```

### Use PostgreSQL without Redis:
```bash
export DATABASE_TYPE=postgres
export DATABASE_URL="postgres://user:pass@localhost/ecommerce?sslmode=disable"
export REDIS_ENABLED=false
go run .
```

### Use PostgreSQL with Redis:
```bash
export DATABASE_TYPE=postgres
export DATABASE_URL="postgres://user:pass@localhost/ecommerce?sslmode=disable"
export REDIS_ENABLED=true
export REDIS_URL="redis://localhost:6379/0"
go run .
```

## Performance Benefits

### With PostgreSQL:
- ✅ Better concurrency (handles 100+ simultaneous connections)
- ✅ ACID compliance
- ✅ Better performance for complex queries
- ✅ Connection pooling (25 max connections by default)

### With Redis Caching:
- ✅ Product listings cached for 5 minutes
- ✅ Individual products cached for 10 minutes
- ✅ Reduced database load
- ✅ Faster response times

## Troubleshooting

### PostgreSQL Connection Failed:
```bash
# Check if PostgreSQL is running
brew services list  # macOS
sudo systemctl status postgresql  # Linux

# Check connection
psql -U ecommerce_user -d ecommerce
```

### Redis Connection Failed:
```bash
# Check if Redis is running
brew services list  # macOS
sudo systemctl status redis  # Linux

# Test connection
redis-cli ping
```

### Database Tables Not Created:
- Check database permissions
- Check connection string format
- Look for error messages in application logs

### Cache Not Working:
- Verify Redis is running: `redis-cli ping`
- Check REDIS_ENABLED=true
- Check REDIS_URL is correct
- Application will continue without cache if Redis fails

## Migration from SQLite to PostgreSQL

If you have existing data in SQLite:

1. **Export data from SQLite:**
```bash
sqlite3 ecommerce.db .dump > backup.sql
```

2. **Import to PostgreSQL (manual conversion needed):**
   - Convert SQLite syntax to PostgreSQL
   - Update data types (TEXT → VARCHAR, REAL → DECIMAL)
   - Adjust INSERT statements

3. **Or start fresh:**
   - The application will auto-seed products on first run

## Next Steps

- Test with load tester: `go run cmd/loadtest/main.go`
- Monitor performance improvements
- Scale to Phase 3 (Load Balancing) when ready

## Environment Variable Reference

| Variable | Default | Description |
|----------|---------|-------------|
| `DATABASE_TYPE` | `sqlite` | Database type: `postgres` or `sqlite` |
| `DATABASE_URL` | - | PostgreSQL connection string |
| `DATABASE_PATH` | `ecommerce.db` | SQLite database file path |
| `REDIS_ENABLED` | `false` | Enable/disable Redis caching |
| `REDIS_URL` | `redis://localhost:6379/0` | Redis connection URL |
| `PORT` | `8080` | Server port |
| `DB_MAX_OPEN_CONNS` | `25` | Maximum open database connections |
| `DB_MAX_IDLE_CONNS` | `5` | Maximum idle database connections |
| `DB_CONN_MAX_LIFETIME` | `5` | Connection max lifetime (minutes) |


