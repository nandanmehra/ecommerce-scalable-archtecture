# Migration Guide: Phase 3 → Phase 4

## 🎯 Overview

This guide explains how to migrate from Phase 3 (monolith with load balancing) to Phase 4 (microservices with API Gateway).

---

## 📊 What Changes?

### Phase 3 Architecture
```
Nginx → Go Server (Monolith) → PostgreSQL + Redis
```

### Phase 4 Architecture
```
API Gateway → [Products Service, Orders Service, Users Service] → PostgreSQL + Redis + Queue
```

---

## 🔄 Migration Steps

### Step 1: Identify Service Boundaries

**Current Monolith:**
- Products (catalog, inventory)
- Orders (creation, processing)
- Users (authentication, profiles)

**Split into:**
- **Products Service** - Product-related functionality
- **Orders Service** - Order-related functionality
- **Users Service** - User-related functionality

---

### Step 2: Create Service Structure

```
phase4/
├── services/
│   ├── products/
│   │   ├── main.go
│   │   ├── models.go
│   │   ├── handlers.go
│   │   └── go.mod
│   ├── orders/
│   │   ├── main.go
│   │   ├── models.go
│   │   ├── handlers.go
│   │   └── go.mod
│   └── users/
│       ├── main.go
│       ├── models.go
│       ├── handlers.go
│       └── go.mod
├── gateway/
│   ├── kong.yml
│   └── envoy.yaml
└── docker-compose.yml
```

---

### Step 3: Extract Products Service

**From Phase 3:**
```go
// handlers.go
func GetProductsHandler(w http.ResponseWriter, r *http.Request) {
    products, err := db.GetProducts()
    // ...
}
```

**To Phase 4:**
```go
// services/products/main.go
func main() {
    // Products service on port 8081
    mux.HandleFunc("/api/products", GetProductsHandler)
    http.ListenAndServe(":8081", mux)
}
```

---

### Step 4: Extract Orders Service

**From Phase 3:**
```go
// handlers.go
func CreateOrderHandler(w http.ResponseWriter, r *http.Request) {
    orderID, err := db.CreateOrder(...)
    // ...
}
```

**To Phase 4:**
```go
// services/orders/main.go
func main() {
    // Orders service on port 8082
    mux.HandleFunc("/api/orders", CreateOrderHandler)
    // Publish to queue
    queue.Publish("order.created", orderData)
    http.ListenAndServe(":8082", mux)
}
```

---

### Step 5: Extract Users Service

**From Phase 3:**
```go
// handlers.go (if exists)
func GetUserHandler(w http.ResponseWriter, r *http.Request) {
    // ...
}
```

**To Phase 4:**
```go
// services/users/main.go
func main() {
    // Users service on port 8083
    mux.HandleFunc("/api/users", GetUserHandler)
    mux.HandleFunc("/api/users/login", LoginHandler)
    http.ListenAndServe(":8083", mux)
}
```

---

### Step 6: Setup API Gateway

**Kong Configuration:**
```yaml
# gateway/kong.yml
services:
  - name: products-service
    url: http://products:8081
    routes:
      - name: products-route
        paths:
          - /api/products

  - name: orders-service
    url: http://orders:8082
    routes:
      - name: orders-route
        paths:
          - /api/orders

  - name: users-service
    url: http://users:8083
    routes:
      - name: users-route
        paths:
          - /api/users
```

---

### Step 7: Add Message Queue

**RabbitMQ Setup:**
```yaml
# docker-compose.yml
rabbitmq:
  image: rabbitmq:3-management
  ports:
    - "5672:5672"
    - "15672:15672"
```

**Orders Service Integration:**
```go
// Publish order event
queue.Publish("order.created", map[string]interface{}{
    "order_id": orderID,
    "user_id": userID,
    "total": total,
})
```

---

### Step 8: Setup Read Replicas

**PostgreSQL Replication:**
```yaml
# docker-compose.yml
postgres-primary:
  image: postgres:15
  environment:
    POSTGRES_REPLICATION_MODE: master

postgres-replica:
  image: postgres:15
  environment:
    POSTGRES_REPLICATION_MODE: slave
    POSTGRES_MASTER_HOST: postgres-primary
```

**Service Configuration:**
```go
// Read from replica
dbReplica, _ := sql.Open("postgres", replicaURL)

// Write to primary
dbPrimary, _ := sql.Open("postgres", primaryURL)
```

---

### Step 9: Containerize Services

**Dockerfile for Each Service:**
```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o service .

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/service .
CMD ["./service"]
```

**Docker Compose:**
```yaml
services:
  products:
    build: ./services/products
    ports:
      - "8081:8081"
  
  orders:
    build: ./services/orders
    ports:
      - "8082:8082"
  
  users:
    build: ./services/users
    ports:
      - "8083:8083"
  
  gateway:
    image: kong:latest
    ports:
      - "80:8000"
```

---

### Step 10: Add Observability

**Distributed Tracing:**
```go
// Add tracing to each service
import "go.opentelemetry.io/otel"

tracer := otel.Tracer("products-service")
ctx, span := tracer.Start(ctx, "get-products")
defer span.End()
```

**Metrics:**
```go
// Prometheus metrics
import "github.com/prometheus/client_golang/prometheus"

requestsTotal.Inc()
requestDuration.Observe(duration.Seconds())
```

---

## 📊 Comparison

| Aspect | Phase 3 | Phase 4 |
|--------|---------|---------|
| **Services** | 1 monolith | 3+ microservices |
| **Gateway** | Nginx (simple) | Kong/Envoy (advanced) |
| **Queue** | None | RabbitMQ/Kafka |
| **Database** | Single | Primary + Replicas |
| **Deployment** | Scripts | Docker/Kubernetes |
| **Scaling** | All together | Per service |
| **Capacity** | 1,000-5,000 users | 10,000+ users |

---

## ✅ Migration Checklist

- [ ] Identify service boundaries
- [ ] Create service structure
- [ ] Extract Products Service
- [ ] Extract Orders Service
- [ ] Extract Users Service
- [ ] Setup API Gateway
- [ ] Add Message Queue
- [ ] Setup Read Replicas
- [ ] Containerize services
- [ ] Add observability
- [ ] Test all services
- [ ] Deploy to production

---

## 🎓 Key Learnings

1. **Service Separation** - Split by domain/business logic
2. **API Gateway** - Centralized entry point
3. **Message Queues** - Async communication
4. **Read Replicas** - Scale database reads
5. **Containerization** - Consistent deployment
6. **Observability** - Distributed tracing, metrics

---

**Phase 4 migration transforms your monolith into a scalable microservices architecture!** 🚀

