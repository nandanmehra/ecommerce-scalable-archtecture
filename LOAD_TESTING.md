# Load Testing Guide

This guide shows you how to test your e-commerce website with 1000 concurrent users.

## Prerequisites

1. **Start your server:**
   ```bash
   go run .
   ```

2. **Verify it's running:**
   ```bash
   curl http://localhost:8080/api/products
   ```

## Method 1: Go Load Tester (Recommended)

A custom Go-based load tester that simulates realistic user behavior.

### Run the load test:

```bash
go run loadtest.go
```

### Customize the test:

Edit `loadtest.go` to change:
- `ConcurrentUsers`: Number of simultaneous users (default: 1000)
- `Duration`: How long to run the test (default: 60 seconds)
- `RequestsPerUser`: Requests each user makes (default: 100)

### Example: Test with 1000 users for 2 minutes

```go
config := LoadTestConfig{
    BaseURL:          "http://localhost:8080",
    ConcurrentUsers:  1000,
    Duration:         2 * 60 * time.Second,
    RequestsPerUser:  200,
}
```

## Method 2: Using k6 (Professional Tool)

k6 is a modern load testing tool written in Go.

### Install k6:

```bash
# macOS
brew install k6

# Linux
sudo gpg -k
sudo gpg --no-default-keyring --keyring /usr/share/keyrings/k6-archive-keyring.gpg --keyserver hkp://keyserver.ubuntu.com:80 --recv-keys C5AD17C747E3415A3642D57D77C6C491D6AC1D9
echo "deb [signed-by=/usr/share/keyrings/k6-archive-keyring.gpg] https://dl.k6.io/deb stable main" | sudo tee /etc/apt/sources.list.d/k6.list
sudo apt-get update
sudo apt-get install k6
```

### Create k6 test script (`k6_test.js`):

```javascript
import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  stages: [
    { duration: '30s', target: 100 },   // Ramp up to 100 users
    { duration: '1m', target: 500 },    // Ramp up to 500 users
    { duration: '2m', target: 1000 },   // Stay at 1000 users
    { duration: '30s', target: 0 },     // Ramp down
  ],
  thresholds: {
    http_req_duration: ['p(95)<500'],   // 95% of requests under 500ms
    http_req_failed: ['rate<0.01'],     // Less than 1% failures
  },
};

const BASE_URL = 'http://localhost:8080';

export default function () {
  // Get products (most common operation)
  let res = http.get(`${BASE_URL}/api/products`);
  check(res, { 'products status 200': (r) => r.status === 200 });
  sleep(1);

  // Get single product
  let productId = Math.floor(Math.random() * 8) + 1;
  res = http.get(`${BASE_URL}/api/product?id=${productId}`);
  check(res, { 'product status 200': (r) => r.status === 200 });
  sleep(1);

  // Get user orders
  let userId = `user_${Math.floor(Math.random() * 1000)}`;
  res = http.get(`${BASE_URL}/api/orders/user?user_id=${userId}`);
  check(res, { 'orders status 200': (r) => r.status === 200 });
  sleep(1);
}
```

### Run k6 test:

```bash
k6 run k6_test.js
```

## Method 3: Apache Bench (Simple)

Apache Bench (ab) is a simple HTTP benchmarking tool.

### Install Apache Bench:

```bash
# macOS (pre-installed)
# Linux
sudo apt-get install apache2-utils
```

### Run test:

```bash
# 1000 concurrent users, 10000 total requests
ab -n 10000 -c 1000 http://localhost:8080/api/products
```

### More realistic test (multiple endpoints):

```bash
# Test products endpoint
ab -n 5000 -c 500 http://localhost:8080/api/products

# Test product detail endpoint
ab -n 3000 -c 300 "http://localhost:8080/api/product?id=1"

# Test orders endpoint
ab -n 2000 -c 200 "http://localhost:8080/api/orders/user?user_id=user_1"
```

## Method 4: wrk (High Performance)

wrk is a modern HTTP benchmarking tool.

### Install wrk:

```bash
# macOS
brew install wrk

# Linux
sudo apt-get install wrk
```

### Run test:

```bash
# 1000 connections, 12 threads, 30 seconds
wrk -t12 -c1000 -d30s http://localhost:8080/api/products
```

### With custom Lua script for realistic load:

Create `test.lua`:
```lua
math.randomseed(os.time())

request = function()
    local endpoints = {
        "/api/products",
        "/api/product?id=1",
        "/api/product?id=2",
        "/api/product?id=3",
        "/api/orders/user?user_id=user_" .. math.random(1000)
    }
    local endpoint = endpoints[math.random(#endpoints)]
    return wrk.format("GET", endpoint)
end
```

Run:
```bash
wrk -t12 -c1000 -d30s -s test.lua http://localhost:8080
```

## Method 5: Simple Bash Script

Use the provided bash script:

```bash
chmod +x loadtest_simple.sh
./loadtest_simple.sh 1000 10
```

## Monitoring During Load Test

### 1. Monitor Server Resources:

```bash
# CPU and Memory usage
top -p $(pgrep -f "go run")

# Or use htop
htop
```

### 2. Monitor Database:

```bash
# Check database file size
ls -lh ecommerce.db

# Monitor SQLite connections (if using PostgreSQL later)
# psql -c "SELECT count(*) FROM pg_stat_activity;"
```

### 3. Monitor Network:

```bash
# Network connections
netstat -an | grep 8080 | wc -l

# Or use ss
ss -tn | grep :8080 | wc -l
```

### 4. Add Logging to Your Server:

Add this to `main.go` to track requests:

```go
mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
    start := time.Now()
    // ... your handler code ...
    duration := time.Since(start)
    log.Printf("%s %s - %v", r.Method, r.URL.Path, duration)
})
```

## Expected Results

### Phase 1 (Current Setup - SQLite):
- **10 users**: ~100-500 req/s, <50ms response time
- **100 users**: ~50-200 req/s, 100-500ms response time
- **1000 users**: May struggle, 500ms+ response time, some failures

### After Optimization (PostgreSQL + Caching):
- **1000 users**: ~500-1000 req/s, <200ms response time
- **10,000 users**: Requires load balancing

## Troubleshooting

### Server crashes or becomes unresponsive:
1. Check database connection limits
2. Add connection pooling
3. Implement rate limiting
4. Add request timeouts

### High memory usage:
1. Check for memory leaks
2. Limit concurrent connections
3. Implement request queuing

### Database locks:
1. SQLite doesn't handle high concurrency well
2. Switch to PostgreSQL for 100+ users
3. Use read replicas for scaling

## Next Steps

1. **Start with 10 users** - Verify everything works
2. **Scale to 100 users** - Identify bottlenecks
3. **Scale to 1000 users** - Implement optimizations
4. **Monitor and optimize** - Use results to improve

## Performance Tips

1. **Add connection pooling** in `models.go`:
   ```go
   db.SetMaxOpenConns(25)
   db.SetMaxIdleConns(5)
   ```

2. **Add response caching** for product listings
3. **Use prepared statements** for repeated queries
4. **Add database indexes** on frequently queried columns
5. **Implement rate limiting** to prevent abuse

## Example: Full Load Test Workflow

```bash
# Terminal 1: Start server
go run .

# Terminal 2: Monitor resources
watch -n 1 'ps aux | grep "go run" | head -1'

# Terminal 3: Run load test
go run loadtest.go

# Or with k6
k6 run k6_test.js
```

Happy load testing! 🚀


