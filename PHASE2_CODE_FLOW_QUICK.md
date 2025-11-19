# Phase 2 Code Flow - Quick Reference

## 🚀 Application Startup

```
main()
  ├─ LoadConfig() → Read environment variables
  ├─ NewCache() → Connect to Redis
  ├─ InitDB() → Connect to PostgreSQL
  │   ├─ sql.Open("postgres", dbURL)
  │   ├─ Set connection pooling
  │   └─ createTables() → Create tables & indexes
  ├─ SeedProducts() → Add sample products
  └─ ListenAndServe() → Start HTTP server
```

## 📦 Get Products Flow

### Cache Hit (90% of requests)
```
Request → Handler → db.GetProducts()
  ├─ Cache.Get("products:all") → HIT ✨
  └─ Return cached data (1-3ms)
```

### Cache Miss (10% of requests)
```
Request → Handler → db.GetProducts()
  ├─ Cache.Get("products:all") → MISS
  ├─ db.Query("SELECT * FROM products") → PostgreSQL (50ms)
  ├─ Process rows → []Product
  ├─ Cache.Set("products:all", products, 5min) → Redis
  └─ Return products (51ms)
```

## 🛒 Create Order Flow

```
Request → Handler → db.CreateOrder()
  ├─ db.Begin() → Start transaction
  ├─ INSERT INTO orders → PostgreSQL
  ├─ For each item:
  │   ├─ INSERT INTO order_items → PostgreSQL
  │   ├─ UPDATE products SET stock → PostgreSQL
  │   └─ Cache.Delete("product:X") → Redis
  ├─ tx.Commit() → Commit transaction
  ├─ Cache.Delete("products:all") → Redis
  └─ Return orderID (50-70ms)
```

## 💾 Cache Operations

### Get
```
Cache.Get(key, dest)
  ├─ redis.Get(key) → Redis
  ├─ json.Unmarshal() → Go struct
  └─ Return data
```

### Set
```
Cache.Set(key, value, ttl)
  ├─ json.Marshal(value) → JSON string
  └─ redis.Set(key, json, ttl) → Redis
```

### Delete
```
Cache.Delete(key)
  └─ redis.Del(key) → Redis
```

## 🗄️ Database Operations

### Query
```
db.Query(sql)
  ├─ Get connection from pool
  ├─ Execute query → PostgreSQL
  ├─ Process rows
  └─ Return connection to pool
```

### Transaction
```
db.Begin()
  ├─ Get connection from pool
  ├─ Start transaction
  ├─ Execute queries
  ├─ Commit/Rollback
  └─ Return connection to pool
```

## 📊 Performance

| Operation | Cache Hit | Cache Miss |
|-----------|-----------|------------|
| Get Products | 1-3ms | 50-60ms |
| Get Product | 1-2ms | 30-40ms |
| Create Order | N/A | 50-70ms |

## 🎯 Key Patterns

1. **Cache-Aside**: Check cache → Query DB if miss → Store in cache
2. **Cache Invalidation**: Delete cache on data updates
3. **Connection Pooling**: Maintain a pool of active PostgreSQL connections. When a new user (request) arrives, it can quickly borrow a connection from the pool, use it for its queries, and then return it. This avoids the overhead of creating new connections each time and allows multiple users to perform operations concurrently (up to the pool limit), improving efficiency and scalability.
4. **Transaction Management**: Ensure data consistency

---

**For detailed code flow, see `PHASE2_CODE_FLOW.md`**

