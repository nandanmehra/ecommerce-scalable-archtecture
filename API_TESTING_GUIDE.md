# API Testing Guide

## 🚀 Starting the Server

### With SQLite (Default - No setup required):
```bash
go run .
```

### With PostgreSQL + Redis:
```bash
export DATABASE_TYPE=postgres
export DATABASE_URL="postgres://user:pass@localhost/ecommerce?sslmode=disable"
export REDIS_ENABLED=true
export REDIS_URL="redis://localhost:6379/0"
go run .
```

## 📡 API Endpoints

### 1. Get All Products

**Request:**
```bash
curl -s http://localhost:8080/api/products | python3 -m json.tool
```

**Expected Response:**
```json
[
  {
    "id": 1,
    "name": "Laptop",
    "description": "High-performance laptop for work and gaming",
    "price": 999.99,
    "image_url": "https://via.placeholder.com/300x200?text=Laptop",
    "stock": 50
  },
  {
    "id": 2,
    "name": "Smartphone",
    "description": "Latest smartphone with advanced features",
    "price": 699.99,
    "image_url": "https://via.placeholder.com/300x200?text=Smartphone",
    "stock": 100
  },
  {
    "id": 3,
    "name": "Headphones",
    "description": "Wireless noise-cancelling headphones",
    "price": 199.99,
    "image_url": "https://via.placeholder.com/300x200?text=Headphones",
    "stock": 75
  },
  {
    "id": 4,
    "name": "Smart Watch",
    "description": "Fitness tracking smartwatch",
    "price": 299.99,
    "image_url": "https://via.placeholder.com/300x200?text=Smart+Watch",
    "stock": 60
  },
  {
    "id": 5,
    "name": "Tablet",
    "description": "10-inch tablet for reading and browsing",
    "price": 399.99,
    "image_url": "https://via.placeholder.com/300x200?text=Tablet",
    "stock": 40
  },
  {
    "id": 6,
    "name": "Camera",
    "description": "Professional DSLR camera",
    "price": 1299.99,
    "image_url": "https://via.placeholder.com/300x200?text=Camera",
    "stock": 25
  },
  {
    "id": 7,
    "name": "Keyboard",
    "description": "Mechanical gaming keyboard",
    "price": 149.99,
    "image_url": "https://via.placeholder.com/300x200?text=Keyboard",
    "stock": 80
  },
  {
    "id": 8,
    "name": "Mouse",
    "description": "Wireless gaming mouse",
    "price": 79.99,
    "image_url": "https://via.placeholder.com/300x200?text=Mouse",
    "stock": 90
  }
]
```

**Response Time:**
- Without Redis: ~50ms
- With Redis (cache hit): ~1-3ms

### 2. Get Single Product

**Request:**
```bash
curl -s "http://localhost:8080/api/product?id=1" | python3 -m json.tool
```

**Expected Response:**
```json
{
  "id": 1,
  "name": "Laptop",
  "description": "High-performance laptop for work and gaming",
  "price": 999.99,
  "image_url": "https://via.placeholder.com/300x200?text=Laptop",
  "stock": 50
}
```

### 3. Create Order

**Request:**
```bash
curl -s -X POST http://localhost:8080/api/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user_123",
    "items": [
      {
        "product_id": 1,
        "name": "Laptop",
        "price": 999.99,
        "quantity": 1,
        "image_url": "https://via.placeholder.com/300x200?text=Laptop"
      },
      {
        "product_id": 2,
        "name": "Smartphone",
        "price": 699.99,
        "quantity": 2,
        "image_url": "https://via.placeholder.com/300x200?text=Smartphone"
      }
    ]
  }' | python3 -m json.tool
```

**Expected Response:**
```json
{
  "order_id": 1,
  "status": "success"
}
```

**What Happens:**
1. Creates order in database
2. Creates order items
3. Updates product stock
4. Invalidates Redis cache for affected products
5. Returns order ID

### 4. Get User Orders

**Request:**
```bash
curl -s "http://localhost:8080/api/orders/user?user_id=user_123" | python3 -m json.tool
```

**Expected Response:**
```json
[
  {
    "id": 1,
    "user_id": "user_123",
    "total": 2399.97,
    "status": "pending",
    "created_at": "2025-01-07T10:30:00Z",
    "items": [
      {
        "product_id": 1,
        "name": "Laptop",
        "price": 999.99,
        "quantity": 1
      },
      {
        "product_id": 2,
        "name": "Smartphone",
        "price": 699.99,
        "quantity": 2
      }
    ]
  }
]
```

## 🔍 Testing Cache Behavior

### Test Cache Hit (With Redis)

```bash
# First request - cache miss
time curl -s http://localhost:8080/api/products > /dev/null
# Expected: ~50ms (database query)

# Second request - cache hit
time curl -s http://localhost:8080/api/products > /dev/null
# Expected: ~1-3ms (cache hit)
```

### Verify Redis Cache

```bash
# Connect to Redis
redis-cli

# Check cached keys
KEYS *

# Get cached products
GET products:all

# Check TTL (time to live)
TTL products:all
```

## 📊 Performance Testing

### Single Request Test

```bash
curl -w "\nTime: %{time_total}s\n" -s http://localhost:8080/api/products > /dev/null
```

### Multiple Requests Test

```bash
# Test 100 requests
for i in {1..100}; do
  curl -s http://localhost:8080/api/products > /dev/null
done
```

### Load Test with Apache Bench

```bash
# 1000 requests, 100 concurrent
ab -n 1000 -c 100 http://localhost:8080/api/products
```

## 🔄 Complete Test Flow

### 1. Start Server
```bash
go run .
```

### 2. Test Products Endpoint
```bash
curl -s http://localhost:8080/api/products | python3 -m json.tool | head -30
```

### 3. Test Single Product
```bash
curl -s "http://localhost:8080/api/product?id=1" | python3 -m json.tool
```

### 4. Create Order
```bash
curl -s -X POST http://localhost:8080/api/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "test_user",
    "items": [{
      "product_id": 1,
      "name": "Laptop",
      "price": 999.99,
      "quantity": 1,
      "image_url": "https://via.placeholder.com/300x200?text=Laptop"
    }]
  }' | python3 -m json.tool
```

### 5. Get User Orders
```bash
curl -s "http://localhost:8080/api/orders/user?user_id=test_user" | python3 -m json.tool
```

### 6. Verify Cache (if Redis enabled)
```bash
redis-cli GET products:all
```

## 🌐 Web Interface

### Access Web Pages

```bash
# Home page (product listing)
open http://localhost:8080

# Cart page
open http://localhost:8080/cart

# Checkout page
open http://localhost:8080/checkout

# Orders page
open http://localhost:8080/orders
```

## 🐛 Troubleshooting

### Server Not Starting

```bash
# Check if port is in use
lsof -i :8080

# Check for errors
go run . 2>&1 | head -20
```

### Database Connection Issues

```bash
# Test PostgreSQL connection
psql -U ecommerce_user -d ecommerce -c "SELECT 1;"

# Test Redis connection
redis-cli ping
```

### Cache Not Working

```bash
# Check Redis is running
redis-cli ping
# Should return: PONG

# Check environment variables
echo $REDIS_ENABLED
echo $REDIS_URL
```

## 📈 Expected Performance

### Without Redis (SQLite/PostgreSQL only)
- Response time: 50-100ms
- Throughput: 50-200 req/s
- Database queries: 100% of requests

### With Redis (PostgreSQL + Redis)
- Response time: 1-3ms (cache hit), 50ms (cache miss)
- Throughput: 500-1000 req/s
- Database queries: 1-10% of requests (90%+ cache hit rate)

## ✅ Success Criteria

### API Endpoints Working
- ✅ GET /api/products returns product list
- ✅ GET /api/product?id=X returns single product
- ✅ POST /api/orders creates order
- ✅ GET /api/orders/user?user_id=X returns user orders

### Cache Working (if enabled)
- ✅ First request: cache miss (database query)
- ✅ Second request: cache hit (Redis)
- ✅ Response time improvement: 10-50x faster

### Database Working
- ✅ Products seeded automatically
- ✅ Orders created successfully
- ✅ Stock updated correctly
- ✅ Orders retrieved correctly

---

## 🎯 Quick Test Script

Save this as `test_api.sh`:

```bash
#!/bin/bash

BASE_URL="http://localhost:8080"

echo "Testing Products API..."
curl -s "$BASE_URL/api/products" | python3 -m json.tool | head -20

echo -e "\n\nTesting Single Product API..."
curl -s "$BASE_URL/api/product?id=1" | python3 -m json.tool

echo -e "\n\nTesting Create Order API..."
curl -s -X POST "$BASE_URL/api/orders" \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "test_user",
    "items": [{
      "product_id": 1,
      "name": "Laptop",
      "price": 999.99,
      "quantity": 1,
      "image_url": "https://via.placeholder.com/300x200?text=Laptop"
    }]
  }' | python3 -m json.tool

echo -e "\n\nTesting Get Orders API..."
curl -s "$BASE_URL/api/orders/user?user_id=test_user" | python3 -m json.tool
```

Make it executable and run:
```bash
chmod +x test_api.sh
./test_api.sh
```

---

For more information, see:
- `ARCHITECTURE_FLOW.md` - Complete architecture explanation
- `FLOW_DIAGRAM.md` - Visual flow diagrams
- `PHASE2_SETUP.md` - Setup instructions


