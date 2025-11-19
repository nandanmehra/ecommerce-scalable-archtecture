# E-Commerce Website - Scalable Architecture

A simple e-commerce website built with Go backend and CSS frontend, designed to scale from 10 to 1 million users.

## 📁 Project Structure

This project is organized into **phase-specific directories** to demonstrate scaling progression:

```
Hello/
├── phase1/          # Phase 1: SQLite Only (10 users)
│   ├── main.go
│   ├── models.go
│   ├── handlers.go
│   ├── templates.go
│   ├── static/
│   └── README.md
│
├── phase2/          # Phase 2: PostgreSQL + Redis (100 users)
│   ├── main.go
│   ├── models.go
│   ├── handlers.go
│   ├── templates.go
│   ├── config.go
│   ├── cache.go
│   ├── static/
│   └── README.md
│
├── phase3/          # Phase 3: Load Balancing (1,000 users)
│   ├── main.go
│   ├── models.go
│   ├── handlers.go
│   ├── templates.go
│   ├── config.go
│   ├── cache.go
│   ├── middleware.go
│   ├── nginx.conf
│   ├── scripts/
│   ├── static/
│   └── README.md
│
└── README.md        # This file
```

## 🚀 Quick Start

### Phase 1: SQLite Only (10 Users)

```bash
cd phase1
go mod download
go run .
```

Visit http://localhost:8080

**Features:**
- ✅ SQLite database
- ✅ Simple setup
- ✅ Perfect for learning

### Phase 2: PostgreSQL + Redis (100 Users)

```bash
cd phase2
go mod download

# Option 1: SQLite (default)
go run .

# Option 2: PostgreSQL + Redis
export DATABASE_TYPE=postgres
export DATABASE_URL="postgres://user:pass@localhost/ecommerce?sslmode=disable"
export REDIS_ENABLED=true
export REDIS_URL="redis://localhost:6379/0"
go run .
```

**Features:**
- ✅ PostgreSQL database
- ✅ Redis caching
- ✅ Connection pooling
- ✅ 18x faster with cache

### Phase 3: Load Balancing (1,000 Users)

```bash
cd phase3
go mod download

# Start multiple instances
./scripts/start_instances.sh 3

# Configure Nginx (see phase3/README.md)
```

**Features:**
- ✅ PostgreSQL + Redis
- ✅ Load balancing (Nginx)
- ✅ Rate limiting
- ✅ Request logging
- ✅ Health checks
- ✅ Horizontal scaling

### Phase 4: Microservices + API Gateway (10,000 Users)

```bash
cd phase4
docker-compose up -d

# Configure API Gateway (see phase4/README.md)
```

**Features:**
- ✅ Microservices architecture
- ✅ API Gateway (Kong/Envoy)
- ✅ Message queues (RabbitMQ/Kafka)
- ✅ Database read replicas
- ✅ Container orchestration
- ✅ Distributed tracing

## 📊 Phase Comparison

| Phase | Database | Cache | Load Balancing | Capacity |
|-------|----------|-------|----------------|----------|
| **Phase 1** | SQLite | None | None | 10-50 users |
| **Phase 2** | PostgreSQL | Redis | None | 100-1000 users |
| **Phase 3** | PostgreSQL | Redis | Nginx | 1,000-5,000 users |
| **Phase 4** | PostgreSQL + Replicas | Redis | API Gateway | 10,000+ users |

## 🎯 Learning Path

1. **Start with Phase 1** - Understand basic architecture
2. **Move to Phase 2** - Learn PostgreSQL and Redis
3. **Scale to Phase 3** - Learn load balancing and horizontal scaling
4. **Continue to Phase 4+** - Microservices, message queues, etc.

## 📚 Documentation

Each phase has its own README with:
- Setup instructions
- Architecture details
- Configuration options
- Performance characteristics

## 🔧 Common Commands

### Phase 1
```bash
cd phase1 && go run .
```

### Phase 2
```bash
cd phase2 && go run .
```

### Phase 3
```bash
cd phase3
./scripts/start_instances.sh 3
./scripts/check_instances.sh
```

## 📖 Additional Documentation

- **Architecture**: See `ARCHITECTURE_FLOW.md` (Phase 2)
- **Code Flow**: See `PHASE2_CODE_FLOW.md`
- **Setup Guides**: See `PHASE2_SETUP.md`
- **Load Testing**: See `LOAD_TESTING.md`

## 🎓 What You'll Learn

- **Phase 1**: Basic Go web development, SQLite
- **Phase 2**: Database scaling, caching strategies
- **Phase 3**: Load balancing, horizontal scaling, API gateways
- **Phase 4+**: Microservices, message queues, advanced patterns

## 🚀 Next Steps

1. **Explore Phase 1** - Start simple
2. **Upgrade to Phase 2** - Add PostgreSQL and Redis
3. **Scale to Phase 3** - Add load balancing
4. **Continue Learning** - Implement Phase 4+ features

---

**Each phase is self-contained and ready to run!** 🎉
