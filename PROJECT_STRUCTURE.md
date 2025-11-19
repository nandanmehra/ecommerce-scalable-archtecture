# Project Structure - Phase-Based Organization

## 📁 Directory Structure

```
Hello/
├── phase1/                    # Phase 1: SQLite Only (10 users)
│   ├── main.go                # Simple server, no config/cache
│   ├── models.go              # SQLite database operations
│   ├── handlers.go            # API handlers
│   ├── templates.go           # HTML templates
│   ├── static/
│   │   └── style.css          # CSS styling
│   ├── go.mod                 # SQLite dependency only
│   └── README.md              # Phase 1 documentation
│
├── phase2/                    # Phase 2: PostgreSQL + Redis (100 users)
│   ├── main.go                # Server with config/cache
│   ├── models.go              # PostgreSQL/SQLite + Redis caching
│   ├── handlers.go            # API handlers
│   ├── templates.go           # HTML templates
│   ├── config.go              # Configuration management
│   ├── cache.go               # Redis caching layer
│   ├── static/
│   │   └── style.css          # CSS styling
│   ├── go.mod                 # PostgreSQL + Redis dependencies
│   └── README.md              # Phase 2 documentation
│
├── phase3/                    # Phase 3: Load Balancing (1,000 users)
│   ├── main.go                # Server with middleware
│   ├── models.go              # PostgreSQL/SQLite + Redis
│   ├── handlers.go            # API handlers
│   ├── templates.go           # HTML templates
│   ├── config.go              # Configuration management
│   ├── cache.go               # Redis caching layer
│   ├── middleware.go          # Rate limiting & logging
│   ├── nginx.conf             # Nginx load balancer config
│   ├── scripts/
│   │   ├── start_instances.sh # Start multiple instances
│   │   ├── stop_instances.sh  # Stop all instances
│   │   └── check_instances.sh # Check instance status
│   ├── static/
│   │   └── style.css          # CSS styling
│   ├── go.mod                 # All dependencies
│   └── README.md              # Phase 3 documentation
│
└── README.md                   # Main project overview
```

## 🎯 Phase Comparison

### Phase 1: SQLite Only
**Location:** `phase1/`

**Files:**
- `main.go` - Simple server
- `models.go` - SQLite operations
- `handlers.go` - API handlers
- `templates.go` - HTML pages
- `static/style.css` - CSS

**Dependencies:**
- `modernc.org/sqlite` - SQLite driver

**Features:**
- ✅ SQLite database
- ✅ Basic CRUD operations
- ✅ No caching
- ✅ No load balancing

**Capacity:** 10-50 users

### Phase 2: PostgreSQL + Redis
**Location:** `phase2/`

**Files:**
- All Phase 1 files +
- `config.go` - Environment configuration
- `cache.go` - Redis caching

**Dependencies:**
- `modernc.org/sqlite` - SQLite driver
- `github.com/lib/pq` - PostgreSQL driver
- `github.com/redis/go-redis/v9` - Redis client

**Features:**
- ✅ PostgreSQL or SQLite
- ✅ Redis caching
- ✅ Connection pooling
- ✅ Cache invalidation

**Capacity:** 100-1,000 users

### Phase 3: Load Balancing
**Location:** `phase3/`

**Files:**
- All Phase 2 files +
- `middleware.go` - Rate limiting & logging
- `nginx.conf` - Load balancer config
- `scripts/` - Instance management

**Dependencies:**
- Same as Phase 2

**Features:**
- ✅ All Phase 2 features +
- ✅ Rate limiting (100 req/min)
- ✅ Request logging
- ✅ Health checks
- ✅ Load balancing (Nginx)
- ✅ Horizontal scaling

**Capacity:** 1,000-5,000 users

## 🚀 Quick Start Guide

### Phase 1
```bash
cd phase1
go mod download
go run .
# Visit http://localhost:8080
```

### Phase 2
```bash
cd phase2
go mod download

# SQLite (default)
go run .

# PostgreSQL + Redis
export DATABASE_TYPE=postgres
export DATABASE_URL="postgres://user:pass@localhost/ecommerce?sslmode=disable"
export REDIS_ENABLED=true
export REDIS_URL="redis://localhost:6379/0"
go run .
```

### Phase 3
```bash
cd phase3
go mod download

# Start 3 instances
./scripts/start_instances.sh 3

# Configure Nginx (see phase3/README.md)
```

## 📊 Code Differences

### Phase 1 → Phase 2
**Added:**
- `config.go` - Configuration management
- `cache.go` - Redis caching
- PostgreSQL support in `models.go`
- Cache operations in database functions

**Changed:**
- `main.go` - Added config and cache initialization
- `models.go` - Added caching layer

### Phase 2 → Phase 3
**Added:**
- `middleware.go` - Rate limiting & logging
- `nginx.conf` - Load balancer configuration
- `scripts/` - Instance management scripts
- Health check endpoints

**Changed:**
- `main.go` - Added middleware stack

## 🔄 Migration Path

### From Phase 1 to Phase 2
1. Copy `config.go` and `cache.go` to phase2
2. Update `models.go` to support PostgreSQL and caching
3. Update `main.go` to initialize config and cache
4. Update `go.mod` with new dependencies

### From Phase 2 to Phase 3
1. Copy `middleware.go` to phase3
2. Add middleware to `main.go`
3. Add health check endpoints
4. Create Nginx configuration
5. Create instance management scripts

## 📝 File Descriptions

### Common Files (All Phases)

**main.go**
- Server entry point
- Route registration
- Server startup

**models.go**
- Database models
- Database operations
- SQL queries

**handlers.go**
- HTTP request handlers
- API endpoints
- JSON serialization

**templates.go**
- HTML page generation
- Client-side JavaScript
- User interface

**static/style.css**
- CSS styling
- Responsive design
- Modern UI

### Phase 2+ Files

**config.go**
- Environment variable loading
- Configuration struct
- Default values

**cache.go**
- Redis client
- Cache operations (Get/Set/Delete)
- JSON serialization

### Phase 3 Files

**middleware.go**
- Rate limiting
- Request logging
- Health checks

**nginx.conf**
- Load balancer configuration
- Upstream servers
- Request routing

**scripts/**
- Instance management
- Health checking
- Status monitoring

## 🎓 Learning Progression

1. **Phase 1**: Learn basic Go web development
2. **Phase 2**: Learn database scaling and caching
3. **Phase 3**: Learn load balancing and horizontal scaling

## ✅ Verification

Each phase is self-contained and can be run independently:

```bash
# Test Phase 1
cd phase1 && go run .

# Test Phase 2
cd phase2 && go run .

# Test Phase 3
cd phase3 && go run .
```

---

**Each phase builds upon the previous one, demonstrating real-world scaling techniques!** 🚀

