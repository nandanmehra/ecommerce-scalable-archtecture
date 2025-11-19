# Quick Start: Load Testing with 1000 Users

## Step 1: Start Your Server

Open Terminal 1:
```bash
cd /Users/rekharani/Desktop/Hello
go run .
```

Wait for: `🚀 E-commerce server starting on port 8080`

## Step 2: Run Load Test

Open Terminal 2 (keep server running in Terminal 1):
```bash
cd /Users/rekharani/Desktop/Hello
go run cmd/loadtest/main.go
```

## What the Test Does

- **1000 concurrent users** making requests simultaneously
- Each user makes **100 requests** (mix of GET products, GET product details, GET orders)
- Runs for **60 seconds** (or until all requests complete)
- Measures:
  - Total requests
  - Success/failure rate
  - Response times (min, max, average)
  - Requests per second

## Customize the Test

Edit `cmd/loadtest/main.go` and change these values:

```go
config := LoadTestConfig{
    BaseURL:          "http://localhost:8080",
    ConcurrentUsers:  1000,        // Change this number
    Duration:         60 * time.Second,  // Change duration
    RequestsPerUser:  100,          // Requests per user
}
```

## Example: Test with 500 Users

```go
ConcurrentUsers:  500,
```

## Example: Test for 2 Minutes

```go
Duration:         2 * 60 * time.Second,
```

## Understanding Results

### Good Performance:
- ✅ Requests per second: >500
- ✅ Success rate: >95%
- ✅ Average response time: <200ms

### Needs Optimization:
- ⚠️ Requests per second: <100
- ⚠️ Success rate: <90%
- ⚠️ Average response time: >500ms

## Troubleshooting

### "Server is not running" error:
- Make sure `go run .` is running in another terminal
- Check that port 8080 is not in use

### Test is too slow:
- Reduce `ConcurrentUsers` (start with 100)
- Reduce `RequestsPerUser` (start with 10)
- Reduce `Duration`

### Server crashes:
- Your current setup (SQLite) may struggle with 1000 users
- Try with 100 users first
- Consider switching to PostgreSQL (see README.md Phase 2)

## Alternative: Simple Bash Script

If Go load tester doesn't work, use the bash script:

```bash
chmod +x loadtest_simple.sh
./loadtest_simple.sh 1000 10
```

This runs 1000 users, each making 10 requests.

## Next Steps

1. **Start small**: Test with 10 users first
2. **Scale gradually**: 10 → 100 → 500 → 1000
3. **Monitor resources**: Watch CPU/memory during test
4. **Optimize**: Based on results, implement improvements from README.md

For more advanced testing options, see `LOAD_TESTING.md`


