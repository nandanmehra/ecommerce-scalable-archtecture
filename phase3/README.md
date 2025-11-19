# Phase 3: Load Balancing + Horizontal Scaling (1,000 Users)

E-commerce website with PostgreSQL, Redis, load balancing, and horizontal scaling - ready for 1,000+ concurrent users.

## Features

- 🛍️ Product catalog with Redis caching
- 🛒 Shopping cart
- 💳 Order placement
- 🐘 PostgreSQL database
- 🔴 Redis caching layer
- ⚖️ Load balancing (Nginx)
- 🛡️ Rate limiting & request logging
- 📊 Health check endpoints
- 🚀 Horizontal scaling (multiple instances)

## Quick Start

### 1. Start Multiple Instances

```bash
cd phase3
go mod download

# Start 3 instances (ports 8080, 8081, 8082)
./scripts/start_instances.sh 3
```

### 2. Configure Nginx Load Balancer

```bash
# Copy nginx config
sudo cp nginx.conf /etc/nginx/sites-available/ecommerce
sudo ln -s /etc/nginx/sites-available/ecommerce /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx
```

### 3. Access Application

- **Direct**: http://localhost:8080 (single instance)
- **Load Balanced**: http://localhost (via Nginx)

## Architecture

- **Database**: PostgreSQL
- **Cache**: Redis
- **Load Balancer**: Nginx (least_conn algorithm)
- **Instances**: 3+ backend servers
- **Middleware**: Rate limiting, logging
- **Capacity**: 1,000-5,000 users

## Files

- `main.go` - Server with middleware
- `models.go` - Database operations
- `handlers.go` - API handlers
- `templates.go` - HTML templates
- `config.go` - Configuration
- `cache.go` - Redis caching
- `middleware.go` - Rate limiting & logging
- `nginx.conf` - Nginx load balancer config
- `scripts/start_instances.sh` - Start multiple instances
- `scripts/stop_instances.sh` - Stop all instances
- `scripts/check_instances.sh` - Check instance status

## Environment Variables

```bash
export DATABASE_TYPE=postgres
export DATABASE_URL="postgres://user:pass@localhost/ecommerce?sslmode=disable"
export REDIS_ENABLED=true
export REDIS_URL="redis://localhost:6379/0"
export PORT=8080  # Each instance uses different port
```

## Load Balancing

### Start Multiple Instances

```bash
# Start 3 instances
./scripts/start_instances.sh 3

# Check status
./scripts/check_instances.sh

# Stop all
./scripts/stop_instances.sh
```

### Nginx Configuration

The `nginx.conf` file configures:
- **Load balancing**: Least connections algorithm
- **Health checks**: Automatic failover
- **Static file serving**: CSS, images
- **Request forwarding**: To backend servers

## Health Checks

- `GET /health` - Basic health check
- `GET /ready` - Readiness check (database + Redis)

## Middleware

- **Rate Limiting**: 100 requests/minute per IP
- **Request Logging**: All requests logged with timing
- **Error Handling**: Graceful error responses

## Performance

- **Response Time**: 1-10ms (cache hit), 50ms (cache miss)
- **Throughput**: 500-1000 req/s per instance
- **Total Capacity**: 1,500-3,000 req/s (3 instances)
- **Users**: 1,000-5,000 concurrent users

## Next Phase

When you need to scale to 10,000+ users, see Phase 4 (Microservices) in main README.
