# Phase 4 Overview: Microservices Architecture

## 🎯 Why Phase 4?

**Phase 3 Limitations:**
- Monolithic application (all code in one service)
- Single database (becomes bottleneck at 10,000+ users)
- Difficult to scale individual components
- Hard to deploy independently
- All services share same resources

**Phase 4 Solution:**
- **Microservices** - Separate services for different domains
- **API Gateway** - Centralized entry point
- **Message Queues** - Async processing
- **Read Replicas** - Scale database reads
- **Independent Scaling** - Scale each service separately

---

## 🏗️ Architecture Transformation

### Phase 3 (Monolith)
```
┌─────────────┐
│   Nginx     │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│ Go Server   │  ← All functionality in one service
│ (Monolith)  │
└──────┬──────┘
       │
   ┌───┴───┐
   │       │
   ▼       ▼
┌─────┐ ┌──────────┐
│Redis│ │PostgreSQL  │
└─────┘ └──────────┘
```

### Phase 4 (Microservices)
```
┌─────────────┐
│ API Gateway │  ← Kong/Envoy
└──────┬──────┘
       │
   ┌───┼───┬───┐
   │   │   │   │
   ▼   ▼   ▼   ▼
┌────┐┌────┐┌────┐
│Prod││Ord ││User│  ← Separate services
│Svc ││Svc ││Svc │
└─┬──┘└─┬──┘└─┬──┘
  │     │     │
  │  ┌──┴──┐  │
  │  │Queue│  │
  │  └─────┘  │
  │     │     │
  ▼     ▼     ▼
┌────┐┌────┐┌────┐
│Redis││Post││Post│
│Cache││DB  ││Repl│
└────┘└────┘└────┘
```

---

## 🔄 Key Changes

### 1. Service Separation

**Phase 3:**
- All functionality in one Go application
- Products, Orders, Users in same codebase

**Phase 4:**
- **Products Service** - Product catalog, inventory
- **Orders Service** - Order processing
- **Users Service** - User management, auth

**Benefits:**
- ✅ Independent deployment
- ✅ Independent scaling
- ✅ Technology flexibility
- ✅ Team autonomy

---

### 2. API Gateway

**Phase 3:**
- Nginx load balancer (simple routing)

**Phase 4:**
- **Kong/Envoy API Gateway**
  - Centralized routing
  - Authentication/Authorization
  - Rate limiting (per service)
  - Request/Response transformation
  - Service discovery integration

**Benefits:**
- ✅ Centralized policies
- ✅ Single entry point
- ✅ Advanced features (auth, transformation)
- ✅ Service mesh ready

---

### 3. Message Queues

**Phase 3:**
- Synchronous processing
- All operations blocking

**Phase 4:**
- **RabbitMQ/Kafka**
  - Async order processing
  - Event-driven architecture
  - Decoupled services
  - Better fault tolerance

**Benefits:**
- ✅ Non-blocking operations
- ✅ Better performance
- ✅ Fault tolerance
- ✅ Event-driven architecture

---

### 4. Database Read Replicas

**Phase 3:**
- Single PostgreSQL database
- All reads/writes to one DB

**Phase 4:**
- **PostgreSQL Primary + Replicas**
  - Write to primary
  - Read from replicas
  - Scale reads horizontally

**Benefits:**
- ✅ Scale reads independently
- ✅ Better performance
- ✅ Fault tolerance
- ✅ Geographic distribution

---

### 5. Container Orchestration

**Phase 3:**
- Manual server management
- Scripts for instance management

**Phase 4:**
- **Docker + Kubernetes**
  - Containerized services
  - Automatic scaling
  - Self-healing
  - Rolling deployments

**Benefits:**
- ✅ Consistent environments
- ✅ Easy scaling
- ✅ Self-healing
- ✅ Zero-downtime deployments

---

## 📊 Service Breakdown

### Products Service
```
Port: 8081
Database: products table
Cache: Redis (product cache)
Endpoints:
  - GET /api/products
  - GET /api/products/:id
  - POST /api/products (admin)
  - PUT /api/products/:id (admin)
```

### Orders Service
```
Port: 8082
Database: orders, order_items tables
Queue: Publishes order.created, order.completed events
Endpoints:
  - POST /api/orders
  - GET /api/orders/:id
  - GET /api/orders/user/:userId
```

### Users Service
```
Port: 8083
Database: users table
Auth: JWT tokens
Endpoints:
  - POST /api/users/register
  - POST /api/users/login
  - GET /api/users/:id
  - PUT /api/users/:id
```

---

## 🔄 Request Flow

### Example: Create Order

```
1. Client → POST /api/orders
   │
   ▼
2. API Gateway (Kong)
   ├─ Authenticate user (JWT)
   ├─ Rate limit check
   ├─ Route to Orders Service
   └─ Add request ID
   │
   ▼
3. Orders Service
   ├─ Validate request
   ├─ Create order in database
   ├─ Publish "order.created" to queue
   └─ Return order ID
   │
   ▼
4. Message Queue (RabbitMQ)
   ├─ Receive "order.created" event
   └─ Notify other services
   │
   ▼
5. Products Service (subscriber)
   ├─ Receive event
   ├─ Update inventory
   └─ Invalidate cache
   │
   ▼
6. Response to client
   └─ Order created successfully
```

---

## 📈 Performance Improvements

### At 10,000 Concurrent Users

**Phase 3 (Monolith):**
```
- Single service: Overloaded
- Database: Bottleneck
- Response time: 200-500ms
- Throughput: 1,500-3,000 req/s
```

**Phase 4 (Microservices):**
```
- Multiple services: Each handles subset
- Read replicas: Distribute read load
- Response time: 10-50ms
- Throughput: 10,000+ req/s
- Independent scaling per service
```

---

## 🎓 Learning Outcomes

1. **Microservices Architecture**
   - Service separation
   - Service communication
   - Data consistency

2. **API Gateway**
   - Centralized routing
   - Authentication
   - Rate limiting

3. **Message Queues**
   - Async processing
   - Event-driven architecture
   - Decoupling

4. **Distributed Systems**
   - Challenges (network, consistency)
   - Solutions (queues, replicas)

5. **Container Orchestration**
   - Docker
   - Kubernetes
   - Service discovery

---

## ✅ Summary

**Phase 4 adds:**
1. ✅ Microservices architecture
2. ✅ API Gateway (Kong/Envoy)
3. ✅ Message queues (RabbitMQ/Kafka)
4. ✅ Database read replicas
5. ✅ Container orchestration
6. ✅ Advanced observability

**Result:**
- **10x throughput** (10,000+ req/s)
- **10x user capacity** (10,000+ users)
- **Independent scaling** per service
- **Better fault tolerance**
- **Production-ready** microservices

---

**Phase 4 transforms your application into a scalable, maintainable microservices architecture!** 🚀

