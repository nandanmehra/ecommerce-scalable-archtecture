package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

type LoadTestConfig struct {
	Target          string
	ConcurrentUsers int
	Duration        time.Duration
	RequestsPerUser int
	Endpoints       []string
	Method          string
	Body            string
	Scenario        string
}

type LoadTestResults struct {
	TotalRequests      int64
	SuccessfulRequests int64
	FailedRequests     int64
	RateLimited        int64
	TotalTime          time.Duration
	AvgResponseTime    time.Duration
	P50ResponseTime    time.Duration
	P95ResponseTime    time.Duration
	P99ResponseTime    time.Duration
	RequestsPerSec     float64
	ErrorRate          float64
}

var (
	totalRequests    int64
	successRequests  int64
	failedRequests   int64
	rateLimited      int64
	responseTimes    []time.Duration
	responseTimeLock sync.Mutex
)

func main() {
	var (
		target          = flag.String("target", "http://localhost", "Target URL (API Gateway or service)")
		users           = flag.Int("users", 1000, "Number of concurrent users")
		duration        = flag.Duration("duration", 60*time.Second, "Test duration")
		requestsPerUser = flag.Int("requests", 100, "Requests per user")
		endpoints       = flag.String("endpoints", "/api/products", "Comma-separated endpoints")
		method          = flag.String("method", "GET", "HTTP method")
		body            = flag.String("body", "", "Request body (for POST)")
		scenario        = flag.String("scenario", "default", "Test scenario (default, mixed)")
		gateway         = flag.Bool("gateway", false, "Test through API Gateway")
		service         = flag.String("service", "", "Test specific service (products, orders, users)")
		allServices     = flag.Bool("all", false, "Test all services")
	)
	flag.Parse()

	config := LoadTestConfig{
		Target:          *target,
		ConcurrentUsers: *users,
		Duration:        *duration,
		RequestsPerUser: *requestsPerUser,
		Endpoints:       parseEndpoints(*endpoints),
		Method:          *method,
		Body:            *body,
		Scenario:        *scenario,
	}

	// Adjust target based on flags
	if *gateway {
		config.Target = "http://localhost"
		fmt.Println("🌐 Testing through API Gateway")
	} else if *service != "" {
		config.Target = getServiceURL(*service)
		fmt.Printf("🔧 Testing %s service directly\n", *service)
	} else if *allServices {
		testAllServices(*users, *duration)
		return
	}

	fmt.Println("🚀 Starting Phase 4 Load Test")
	fmt.Printf("📊 Configuration:\n")
	fmt.Printf("   Target: %s\n", config.Target)
	fmt.Printf("   Concurrent Users: %d\n", config.ConcurrentUsers)
	fmt.Printf("   Duration: %v\n", config.Duration)
	fmt.Printf("   Requests per User: %d\n", config.RequestsPerUser)
	fmt.Printf("   Endpoints: %v\n", config.Endpoints)
	fmt.Println()

	startTime := time.Now()
	var wg sync.WaitGroup

	// Start concurrent users
	for i := 0; i < config.ConcurrentUsers; i++ {
		wg.Add(1)
		go func(userID int) {
			defer wg.Done()
			runUser(config, userID)
		}(i)
	}

	// Wait for duration
	time.Sleep(config.Duration)

	// Stop all users
	wg.Wait()

	totalTime := time.Since(startTime)
	results := calculateResults(totalTime)
	printResults(results)
}

func parseEndpoints(endpointsStr string) []string {
	endpoints := []string{}
	for _, ep := range splitString(endpointsStr, ",") {
		endpoints = append(endpoints, trimSpace(ep))
	}
	return endpoints
}

func splitString(s, sep string) []string {
	parts := []string{}
	current := ""
	for _, char := range s {
		if string(char) == sep {
			if current != "" {
				parts = append(parts, current)
				current = ""
			}
		} else {
			current += string(char)
		}
	}
	if current != "" {
		parts = append(parts, current)
	}
	return parts
}

func trimSpace(s string) string {
	start := 0
	end := len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t') {
		end--
	}
	return s[start:end]
}

func getServiceURL(service string) string {
	services := map[string]string{
		"products": "http://localhost:8081",
		"orders":   "http://localhost:8082",
		"users":    "http://localhost:8083",
	}
	if url, ok := services[service]; ok {
		return url
	}
	return "http://localhost:8081"
}

func testAllServices(users int, duration time.Duration) {
	services := []string{"products", "orders", "users"}
	for _, service := range services {
		fmt.Printf("\n🔧 Testing %s service...\n", service)
		config := LoadTestConfig{
			Target:          getServiceURL(service),
			ConcurrentUsers: users / len(services),
			Duration:        duration,
			RequestsPerUser: 100,
			Endpoints:       []string{getServiceEndpoint(service)},
			Method:          "GET",
		}
		runTest(config)
		time.Sleep(5 * time.Second) // Pause between services
	}
}

func getServiceEndpoint(service string) string {
	endpoints := map[string]string{
		"products": "/api/products",
		"orders":   "/api/orders",
		"users":    "/api/users",
	}
	if ep, ok := endpoints[service]; ok {
		return ep
	}
	return "/api/products"
}

func runTest(config LoadTestConfig) {
	// Reset counters
	atomic.StoreInt64(&totalRequests, 0)
	atomic.StoreInt64(&successRequests, 0)
	atomic.StoreInt64(&failedRequests, 0)
	atomic.StoreInt64(&rateLimited, 0)
	responseTimeLock.Lock()
	responseTimes = []time.Duration{}
	responseTimeLock.Unlock()

	startTime := time.Now()
	var wg sync.WaitGroup

	for i := 0; i < config.ConcurrentUsers; i++ {
		wg.Add(1)
		go func(userID int) {
			defer wg.Done()
			runUser(config, userID)
		}(i)
	}

	time.Sleep(config.Duration)
	wg.Wait()

	totalTime := time.Since(startTime)
	results := calculateResults(totalTime)
	printResults(results)
}

func runUser(config LoadTestConfig, userID int) {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	endTime := time.Now().Add(config.Duration)
	requestCount := 0

	for time.Now().Before(endTime) && requestCount < config.RequestsPerUser {
		// Select endpoint based on scenario
		endpoint := selectEndpoint(config)

		// Make request
		start := time.Now()
		statusCode, err := makeRequest(client, config.Target+endpoint, config.Method, config.Body)
		duration := time.Since(start)

		atomic.AddInt64(&totalRequests, 1)
		responseTimeLock.Lock()
		responseTimes = append(responseTimes, duration)
		responseTimeLock.Unlock()

		if err != nil {
			atomic.AddInt64(&failedRequests, 1)
		} else if statusCode == 200 || statusCode == 201 {
			atomic.AddInt64(&successRequests, 1)
		} else if statusCode == 429 {
			atomic.AddInt64(&rateLimited, 1)
			atomic.AddInt64(&failedRequests, 1)
		} else {
			atomic.AddInt64(&failedRequests, 1)
		}

		requestCount++
		time.Sleep(100 * time.Millisecond) // Small delay between requests
	}
}

func selectEndpoint(config LoadTestConfig) string {
	if config.Scenario == "mixed" {
		// 70% products, 20% product details, 8% orders, 2% users
		rand := time.Now().UnixNano() % 100
		if rand < 70 {
			return "/api/products"
		} else if rand < 90 {
			return "/api/products?id=1"
		} else if rand < 98 {
			return "/api/orders"
		} else {
			return "/api/users?id=1"
		}
	}
	// Default: use first endpoint
	if len(config.Endpoints) > 0 {
		return config.Endpoints[0]
	}
	return "/api/products"
}

func makeRequest(client *http.Client, url, method, body string) (int, error) {
	var req *http.Request
	var err error

	if method == "POST" && body != "" {
		req, err = http.NewRequest(method, url, bytes.NewBufferString(body))
		if err != nil {
			return 0, err
		}
		req.Header.Set("Content-Type", "application/json")
	} else {
		req, err = http.NewRequest(method, url, nil)
		if err != nil {
			return 0, err
		}
	}

	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	// Read response body (discard)
	io.Copy(io.Discard, resp.Body)

	return resp.StatusCode, nil
}

func calculateResults(totalTime time.Duration) LoadTestResults {
	total := atomic.LoadInt64(&totalRequests)
	success := atomic.LoadInt64(&successRequests)
	failed := atomic.LoadInt64(&failedRequests)
	rateLimit := atomic.LoadInt64(&rateLimited)

	responseTimeLock.Lock()
	times := make([]time.Duration, len(responseTimes))
	copy(times, responseTimes)
	responseTimeLock.Unlock()

	var avgTime, p50, p95, p99 time.Duration
	if len(times) > 0 {
		// Calculate average
		var sum time.Duration
		for _, t := range times {
			sum += t
		}
		avgTime = sum / time.Duration(len(times))

		// Sort for percentiles (simple bubble sort)
		sorted := make([]time.Duration, len(times))
		copy(sorted, times)
		for i := 0; i < len(sorted)-1; i++ {
			for j := 0; j < len(sorted)-i-1; j++ {
				if sorted[j] > sorted[j+1] {
					sorted[j], sorted[j+1] = sorted[j+1], sorted[j]
				}
			}
		}

		// Calculate percentiles
		if len(sorted) > 0 {
			p50 = sorted[len(sorted)*50/100]
			p95 = sorted[len(sorted)*95/100]
			p99 = sorted[len(sorted)*99/100]
		}
	}

	reqPerSec := float64(total) / totalTime.Seconds()
	errorRate := float64(failed) / float64(total) * 100

	return LoadTestResults{
		TotalRequests:      total,
		SuccessfulRequests: success,
		FailedRequests:     failed,
		RateLimited:        rateLimit,
		TotalTime:          totalTime,
		AvgResponseTime:    avgTime,
		P50ResponseTime:    p50,
		P95ResponseTime:    p95,
		P99ResponseTime:    p99,
		RequestsPerSec:     reqPerSec,
		ErrorRate:          errorRate,
	}
}

func printResults(results LoadTestResults) {
	fmt.Println("\n📊 Load Test Results:")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Printf("Total Requests:     %d\n", results.TotalRequests)
	fmt.Printf("Successful:         %d (%.2f%%)\n", results.SuccessfulRequests, float64(results.SuccessfulRequests)/float64(results.TotalRequests)*100)
	fmt.Printf("Failed:             %d (%.2f%%)\n", results.FailedRequests, results.ErrorRate)
	fmt.Printf("Rate Limited (429): %d\n", results.RateLimited)
	fmt.Printf("Total Time:         %v\n", results.TotalTime)
	fmt.Printf("Requests/sec:       %.2f\n", results.RequestsPerSec)
	fmt.Println()
	fmt.Println("Response Times:")
	fmt.Printf("  Average:          %v\n", results.AvgResponseTime)
	fmt.Printf("  P50 (Median):     %v\n", results.P50ResponseTime)
	fmt.Printf("  P95:              %v\n", results.P95ResponseTime)
	fmt.Printf("  P99:              %v\n", results.P99ResponseTime)
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
}
