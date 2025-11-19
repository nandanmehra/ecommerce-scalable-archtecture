# Quick Start Guide

## 🎯 Choose Your Phase

### Phase 1: Simple Start (10 Users)
**Best for:** Learning, development, small applications

```bash
cd phase1
go mod download
go run .
```

**That's it!** Visit http://localhost:8080

---

### Phase 2: Production Ready (100 Users)
**Best for:** Production applications, 50+ users

#### Option A: SQLite (Easy)
```bash
cd phase2
go mod download
go run .
```

#### Option B: PostgreSQL + Redis (Recommended)
```bash
# 1. Install PostgreSQL and Redis
brew install postgresql@15 redis  # macOS
brew services start postgresql@15
brew services start redis

# 2. Create database
sudo -u postgres psql
CREATE USER ecommerce_user WITH PASSWORD 'password123';
CREATE DATABASE ecommerce OWNER ecommerce_user;
GRANT ALL PRIVILEGES ON DATABASE ecommerce TO ecommerce_user;
\q

# 3. Set environment variables
export DATABASE_TYPE=postgres
export DATABASE_URL="postgres://ecommerce_user:password123@localhost/ecommerce?sslmode=disable"
export REDIS_ENABLED=true
export REDIS_URL="redis://localhost:6379/0"

# 4. Run
cd phase2
go mod download
go run .
```

---

### Phase 3: High Performance (1,000 Users)
**Best for:** High-traffic applications, 500+ users

```bash
# 1. Setup PostgreSQL + Redis (same as Phase 2)
# ... (follow Phase 2 setup)

# 2. Start multiple instances
cd phase3
go mod download
./scripts/start_instances.sh 3

# 3. Configure Nginx
sudo cp nginx.conf /etc/nginx/sites-available/ecommerce
sudo ln -s /etc/nginx/sites-available/ecommerce /etc/nginx/sites-enabled/
sudo nginx -t
sudo systemctl reload nginx

# 4. Access via load balancer
# http://localhost (Nginx) or http://localhost:8080 (direct)
```

---

## 📋 Phase Comparison

| Feature | Phase 1 | Phase 2 | Phase 3 |
|---------|---------|---------|---------|
| **Database** | SQLite | PostgreSQL | PostgreSQL |
| **Cache** | None | Redis | Redis |
| **Load Balancing** | None | None | Nginx |
| **Rate Limiting** | None | None | Yes |
| **Health Checks** | None | None | Yes |
| **Setup Time** | 1 minute | 5 minutes | 10 minutes |
| **Capacity** | 10-50 users | 100-1,000 users | 1,000-5,000 users |

---

## 🚀 Recommended Path

1. **Start with Phase 1** - Get familiar with the code
2. **Upgrade to Phase 2** - Add PostgreSQL and Redis
3. **Scale to Phase 3** - Add load balancing when needed

---

## 📚 Documentation

- **Phase 1**: See `phase1/README.md`
- **Phase 2**: See `phase2/README.md`
- **Phase 3**: See `phase3/README.md`
- **Architecture**: See `ARCHITECTURE_FLOW.md`
- **Setup**: See `PHASE2_SETUP.md`

---

**Each phase is ready to run! Choose the one that fits your needs.** 🎉

