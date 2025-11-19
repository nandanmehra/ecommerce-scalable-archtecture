# Phase 2 Architecture Flow & Why PostgreSQL + Redis

> **Note:** This document describes **Phase 2** architecture (PostgreSQL + Redis).  
> - For **Phase 1** architecture (SQLite only), see [`PHASE1_ARCHITECTURE.md`](PHASE1_ARCHITECTURE.md)
> - For **detailed code flow**, see [`PHASE2_CODE_FLOW.md`](PHASE2_CODE_FLOW.md)
> - For **quick reference**, see [`PHASE2_CODE_FLOW_QUICK.md`](PHASE2_CODE_FLOW_QUICK.md)

## 📋 Table of Contents
1. [Application Flow](#application-flow)
2. [Why PostgreSQL for Phase 2?](#why-postgresql-for-phase-2)
3. [Why Redis for Phase 2?](#why-redis-for-phase-2)
4. [Impact Without PostgreSQL & Redis](#impact-without-postgresql--redis)
5. [Performance Comparison](#performance-comparison)
6. [Real-World Scenario](#real-world-scenario)

---

## 🔄 Application Flow

### Phase 2 Architecture (PostgreSQL + Redis)

```
┌─────────────┐
│   Client    │
│  (Browser)  │
└──────┬──────┘
       │ HTTP Request
       ▼
┌─────────────────────────────────┐
│      Go Web Server              │
│   (main.go - Port 8080)         │
└──────┬──────────────────────────┘
       │
       ├───────────┬───────────────┐
       │           │               │
       ▼           ▼               ▼
┌──────────┐  ┌─────────┐  ┌──────────┐
│ Handlers │  │  Cache  │  │ Database │
│(handlers)│  │ (Redis) │  │(Postgres)│
└──────────┘  └─────────┘  └──────────┘
```

### Request Flow Example: Get Products

1. **Client Request**
   ```
   GET /api/products
   ```

2. **Handler Receives Request**
   - `GetProductsHandler()` in `handlers.go`
   - Calls `db.GetProducts()`

3. **Cache Check and Populate (Redis)**
   ```
   1. Handler requests product list.
   2. Check Redis cache for key: "products:all"
      ├─ Cache HIT → Redis returns product data (no call to database), response sent back to handler (very fast, <1ms)
      └─ Cache MISS → Handler connects to PostgreSQL to fetch product data:
           - Handler executes SQL query (e.g., SELECT id, name, price FROM products)
           - PostgreSQL returns product list to handler
           - Handler serializes product list to JSON
           - Handler stores JSON in Redis under key "products:all" (with TTL, e.g., 5 minutes)
           - Response returned to client

   Example of cache miss:
     - Redis: (miss)
        GET "products:all" → nil
     - Handler: Queries database
        SELECT id, name, ... FROM products;
     - Handler: Stores result in Redis
        SET "products:all" [JSON array] EX 300

   (Redis and PostgreSQL do NOT connect directly—handler code integrates both: it checks cache, decides if DB query is needed, and updates cache accordingly.)
   ```
   *The cache is first populated (on a MISS) by copying product data from the database and storing it in Redis. Subsequent requests read from Redis until cache expiry or manual invalidation.*
4. **Database Query (PostgreSQL)**
   ```
   SELECT id, name, description, price, image_url, stock 
   FROM products 
   ORDER BY id
   ```

5. **Cache Store (Redis)**
   ```
   (First time cache population)
   Set Redis key "products:all" with value = JSON array of products
   Set TTL (expiration) to 5 minutes
   ```

6. **Response to Client**
   ```
   Return JSON array of products
   ```

### Request Flow Example: Create Order

1. **Client Request**
   // This step represents an HTTP POST request made by the frontend client (e.g., from a React/Vue/JS fetch call or form submit)
   // It would look like this in JavaScript:
   /*
   fetch("/api/orders", {
     method: "POST",
     headers: {
       "Content-Type": "application/json"
     },
     body: JSON.stringify({ user_id: "user_123", items: [...] })
   })
   */

2. **Handler Receives Request**
   - `CreateOrderHandler()` in `handlers.go`
   - Calls `db.CreateOrder()`

3. **Database Transaction (PostgreSQL)**
   ```
   BEGIN TRANSACTION
   ├─ INSERT INTO orders (user_id, total, status)
   ├─ INSERT INTO order_items (order_id, product_id, ...)
   ├─ UPDATE products SET stock = stock - quantity
   └─ COMMIT TRANSACTION
   ```

4. **Cache Invalidation (Redis)**
   ```
   DELETE "products:all" (invalidate product list)
   DELETE "product:1" (invalidate specific product)
   DELETE "product:2" (invalidate specific product)
   ```

5. **Response to Client**
   ```
   Return { order_id: 123, status: "success" }
   ```

---

## 🐘 Why PostgreSQL for Phase 2?

### Problem with SQLite at Scale (100+ Users)

#### 1. **Concurrency Limitations**

**SQLite:**
- Uses file-level locking
- Only ONE write operation at a time
- Multiple reads can block writes
- **Bottleneck:** Database locks cause requests to queue

**PostgreSQL:**
- Row-level locking
- Supports multiple concurrent writes — for example, ten users can create orders at the exact same moment and each will be handled in parallel without waiting.
- MVCC (Multi-Version Concurrency Control): Each transaction sees a consistent snapshot of the database, so readers and writers never block each other.

  - *Real-world Example: Multiple Concurrent Users*
    1. Alice, Bob, and Charlie all try to place orders within the same second.
    2. All three POST requests hit `/api/orders` at nearly the same time.
    3. PostgreSQL starts a separate transaction for each:
       - Alice’s transaction inserts an order, updates product stock.
       - Bob’s transaction inserts his order, updates stock.
       - Charlie does the same.
    4. Thanks to row-level locking, each transaction only locks *the rows each user is updating* — not the whole database.
    5. While Alice’s write is happening, Bob and Charlie’s transactions can also update stock on other products, or even the same product (with proper isolation!), without being blocked or waiting for Alice to finish.
    6. Simultaneously, dozens of other users can be reading product lists, order status, or their carts — these reads won’t be blocked by any of the ongoing writes.
    7. When each transaction commits, the changes become instantly visible to new readers.

- **Benefit:** PostgreSQL can safely handle hundreds of users writing and reading at once, enabling high throughput and minimal contention even when multiple users manipulate the same data concurrently.

#### 2. **Connection Management**

**SQLite:**
```go
// SQLite struggles with connection pooling
db.SetMaxOpenConns(1)  // Usually limited to 1-5 connections
```
- Limited connection pool
- Connections are file handles
- Cannot scale horizontally

**PostgreSQL:**
```go
// PostgreSQL handles connection pooling efficiently
db.SetMaxOpenConns(25)  // Can handle 25+ connections
db.SetMaxIdleConns(5)
```
- Efficient connection pooling
- Built for concurrent access
- Can scale horizontally with read replicas

#### 3. **Performance Under Load**

**SQLite Performance:**
```
10 users:    ✅ Fast (50-100 req/s)
50 users:    ⚠️  Slowing down (20-50 req/s)
100 users:   ❌ Very slow (5-20 req/s)
1000 users:  ❌ Crashes or timeout
```

**PostgreSQL Performance:**
```
10 users:    ✅ Fast (100-200 req/s)
50 users:    ✅ Fast (100-200 req/s)
100 users:   ✅ Good (80-150 req/s)
1000 users:  ✅ Works (50-100 req/s with proper setup)
```

#### 4. **Transaction Handling**

**SQLite:**
- Supports simple transactions, but not fully ACID-compliant under high concurrency
- Relies on file locks during writes
- All writes are sequential (no parallelism)

**PostgreSQL:**
- Fully ACID compliant (Atomicity, Consistency, Isolation, Durability)
- Utilizes row-level locking for fine-grained concurrency control
- Handles many concurrent transactions safely and efficiently
- Well-suited for e-commerce scenarios (orders, inventory, payments)

---

## 🔴 Why Redis for Phase 2?

### Problem: Database Overload

#### 1. **Repeated Database Queries**

**Without Redis:**
```
User 1 requests products → Database Query (50ms)
User 2 requests products → Database Query (50ms)
User 3 requests products → Database Query (50ms)
...
User 100 requests products → Database Query (50ms)

Total: 100 queries × 50ms = 5 seconds of database time
Database is doing the SAME work 100 times!
```

**With Redis:**
```
User 1 requests products → Database Query (50ms) → Cache (1ms)
User 2 requests products → Cache HIT (1ms) ✨
User 3 requests products → Cache HIT (1ms) ✨
...
User 100 requests products → Cache HIT (1ms) ✨

Total: 1 database query + 99 cache hits = 50ms + 99ms = 149ms
Database load reduced by 99%!
```

#### 2. **Response Time Improvement**

**Without Redis:**
```
GET /api/products
├─ Database query: 50-100ms
├─ JSON serialization: 5ms
└─ Total: 55-105ms per request
```

**With Redis:**
```
GET /api/products (cache hit)
├─ Redis lookup: <1ms
├─ JSON deserialization: 2ms
└─ Total: <3ms per request (18x faster!)
```

#### 3. **Database Load Reduction**

**Scenario: 1000 requests/minute for products**

**Without Redis:**
```
1000 requests × 50ms = 50,000ms = 50 seconds
Database is busy 83% of the time
```

**With Redis (assuming 90% cache hit rate):**
```
100 cache misses × 50ms = 5,000ms
900 cache hits × 1ms = 900ms
Total: 5.9 seconds
Database is busy only 10% of the time
```

#### 4. **Scalability**

**Without Redis:**
- Every request hits the database
- Database becomes the bottleneck
- Cannot scale beyond database capacity

**With Redis:**
- Most requests served from cache
- Database handles only cache misses
- Can scale by adding more Redis instances

---

## ⚠️ Impact Without PostgreSQL & Redis

### Scenario: 100 Concurrent Users

#### With SQLite Only (Phase 1)

**Performance Issues:**
```
✅ Works: 10 users (50 req/s)
⚠️  Slow: 50 users (20 req/s, 200-500ms response time)
❌ Fails: 100 users (5-10 req/s, 1-5s response time, timeouts)
```

**Problems:**
1. **Database Locks**
   - SQLite uses file-level locking
   - Only one write at a time
   - Reads block writes
   - Requests queue up

2. **Connection Exhaustion**
   - Limited to 1-5 connections
   - Connections become bottlenecks
   - New requests wait for connections

3. **Slow Response Times**
   - Every request queries database
   - No caching
   - Repeated queries for same data
   - Database becomes overloaded

4. **User Experience**
   - Slow page loads (1-5 seconds)
   - Timeouts
   - Failed requests
   - Poor user experience

#### With PostgreSQL Only (No Redis)

**Performance:**
```
✅ Works: 100 users (80-150 req/s, 50-200ms response time)
⚠️  Strain: 500 users (40-80 req/s, 200-500ms response time)
❌ Struggles: 1000 users (20-40 req/s, 500ms-2s response time)
```

**Problems:**
1. **Database Overload**
   - Every request hits PostgreSQL
   - Repeated queries for same data
   - Database CPU/memory usage high
   - Connection pool exhausted

2. **Slow Response Times**
   - No caching
   - Product listings queried every time
   - 50-100ms per request
   - Adds up with many users

3. **Scalability Limits**
   - Database becomes bottleneck
   - Cannot scale beyond database capacity
   - Need to upgrade database hardware

#### With PostgreSQL + Redis (Phase 2)

**Performance:**
```
✅ Excellent: 100 users (500-1000 req/s, <10ms response time)
✅ Good: 500 users (200-500 req/s, 10-50ms response time)
✅ Works: 1000 users (100-200 req/s, 50-200ms response time)
```

**Benefits:**
1. **Fast Response Times**
   - Cache hits: <3ms
   - Cache misses: 50-100ms
   - Average: 10-50ms

2. **Reduced Database Load**
   - 90%+ cache hit rate
   - Database handles only 10% of requests
   - Database can handle more users

3. **Scalability**
   - Can scale by adding Redis instances
   - Database not the bottleneck
   - Ready for load balancing (Phase 3)

---

## 📊 Performance Comparison

### Request per Second (RPS)

| Users | SQLite | PostgreSQL | PostgreSQL + Redis |
|-------|--------|------------|-------------------|
| 10    | 50     | 100        | 500               |
| 50    | 20     | 80         | 400               |
| 100   | 5      | 100        | 800               |
| 500   | ❌     | 50         | 300               |
| 1000  | ❌     | 20         | 150               |

### Response Time (ms)

| Users | SQLite | PostgreSQL | PostgreSQL + Redis |
|-------|--------|------------|-------------------|
| 10    | 50     | 50         | 3 (cache)         |
| 50    | 200    | 80         | 5 (cache)         |
| 100   | 1000   | 100        | 10 (cache)        |
| 500   | ❌     | 300        | 50 (mixed)        |
| 1000  | ❌     | 800        | 100 (mixed)       |

### Database Load

| Users | SQLite | PostgreSQL | PostgreSQL + Redis |
|-------|--------|------------|-------------------|
| 10    | Low    | Low        | Very Low (cache)  |
| 50    | High   | Medium     | Low (cache)       |
| 100   | ❌     | High       | Low (cache)       |
| 500   | ❌     | Very High  | Medium (cache)    |
| 1000  | ❌     | ❌         | High (cache)      |

---

## 🎯 Real-World Scenario

### E-Commerce Store with 100 Active Users

#### Scenario: Product Listing Page

**100 users browsing products simultaneously**

#### Without PostgreSQL & Redis (SQLite Only)

```
Request Flow:
1. User 1: GET /api/products → Database (50ms) → Response
2. User 2: GET /api/products → Database (50ms) → Response
3. User 3: GET /api/products → Database (50ms) → Response
...
100. User 100: GET /api/products → Database (50ms) → Response

Problems:
- 100 database queries for SAME data
- Database locked during writes (orders)
- Requests queue up
- Response time: 50ms - 5 seconds (depending on queue)
- Database CPU: 90-100%
- User experience: Slow, timeouts, errors
```

#### With PostgreSQL & Redis

```
Request Flow:
1. User 1: GET /api/products → Database (50ms) → Cache → Response
2. User 2: GET /api/products → Cache HIT (1ms) → Response ✨
3. User 3: GET /api/products → Cache HIT (1ms) → Response ✨
...
100. User 100: GET /api/products → Cache HIT (1ms) → Response ✨

Benefits:
- 1 database query + 99 cache hits
- Database load: 10-20%
- Response time: 1-3ms (cache hits)
- No queuing
- User experience: Fast, smooth, no errors
```

### Impact Summary

| Metric | Without Redis/PostgreSQL | With Redis/PostgreSQL |
|--------|-------------------------|----------------------|
| **Response Time** | 50ms - 5s | 1-3ms (cache) |
| **Database Queries** | 100 queries | 1 query |
| **Database Load** | 90-100% | 10-20% |
| **Throughput** | 5-20 req/s | 500-1000 req/s |
| **User Experience** | ❌ Slow, timeouts | ✅ Fast, smooth |
| **Scalability** | ❌ Limited to 50 users | ✅ Handles 1000+ users |

---

## 🔍 Key Takeaways

### Why PostgreSQL?
1. **Concurrency**: Handles 100+ simultaneous connections
2. **Performance**: Row-level locking, better query optimization
3. **Scalability**: Can scale horizontally with read replicas
4. **Reliability**: ACID compliance, better for e-commerce

### Why Redis?
1. **Speed**: 18x faster response times (1ms vs 50ms)
2. **Efficiency**: Reduces database load by 90%+
3. **Scalability**: Allows database to handle more users
4. **User Experience**: Fast, smooth, no timeouts

### Combined Impact
- **100 users**: 500-1000 req/s (vs 5-20 req/s without)
- **Response time**: 1-3ms (vs 50ms-5s without)
- **Database load**: 10-20% (vs 90-100% without)
- **User experience**: Excellent (vs Poor without)

---

## 🚀 Conclusion

**PostgreSQL + Redis is essential for Phase 2 (100 users) because:**

1. **SQLite cannot handle 100 concurrent users** - File locks cause bottlenecks
2. **Without Redis, database becomes overloaded** - Repeated queries slow everything down
3. **With both, you get 50-100x performance improvement** - Ready for scaling
4. **Better user experience** - Fast, reliable, scalable

**The investment in PostgreSQL + Redis pays off immediately** when you have 50+ concurrent users, and becomes critical at 100+ users.

---

## 📚 Next Steps

- **Phase 1 (10 users)**: SQLite is sufficient
- **Phase 2 (100 users)**: PostgreSQL + Redis required
- **Phase 3 (1000 users)**: Add load balancing
- **Phase 4 (10,000 users)**: Microservices architecture

For setup instructions, see `PHASE2_SETUP.md`

