package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type LoadTestConfig struct {
	BaseURL      string
	ConcurrentUsers int
	Duration        time.Duration
	RequestsPerUser int
}

type LoadTestResults struct {
	TotalRequests    int64
	SuccessfulRequests int64
	FailedRequests   int64
	TotalTime        time.Duration
	AvgResponseTime  time.Duration
	MinResponseTime  time.Duration
	MaxResponseTime  time.Duration
	RequestsPerSec   float64
}

var (
	totalRequests    int64
	successRequests  int64
	failedRequests   int64
	responseTimes    []time.Duration
	responseTimeLock sync.Mutex
)

func main() {
	config := LoadTestConfig{
		BaseURL:          "http://localhost:8080",
		ConcurrentUsers:  1000,
		Duration:        60 * time.Second, // 1 minute test
		RequestsPerUser: 100,              // Each user makes 100 requests
	}

	fmt.Println("🚀 Starting Load Test")
	fmt.Printf("📊 Configuration:\n")
	fmt.Printf("   Base URL: %s\n", config.BaseURL)
	fmt.Printf("   Concurrent Users: %d\n", config.ConcurrentUsers)
	fmt.Printf("   Duration: %v\n", config.Duration)
	fmt.Printf("   Requests per User: %d\n", config.RequestsPerUser)
	fmt.Println()

	// Check if server is running
	if !checkServer(config.BaseURL) {
		fmt.Println("❌ Server is not running! Please start the server first:")
		fmt.Println("   go run .")
		return
	}

	startTime := time.Now()
	var wg sync.WaitGroup

	// Start concurrent users
	for i := 0; i < config.ConcurrentUsers; i++ {
		wg.Add(1)
		go func(userID int) {
			defer wg.Done()
			simulateUser(config, userID)
		}(i)
	}

	// Wait for duration or all users to finish
	done := make(chan bool)
	go func() {
		wg.Wait()
		done <- true
	}()

	select {
	case <-done:
		fmt.Println("\n✅ All users completed")
	case <-time.After(config.Duration):
		fmt.Println("\n⏱️  Test duration reached")
	}

	totalTime := time.Since(startTime)
	results := calculateResults(totalTime)
	printResults(results)
}

func checkServer(baseURL string) bool {
	resp, err := http.Get(baseURL + "/api/products")
	if err != nil {
		return false
	}
	resp.Body.Close()
	return resp.StatusCode == 200
}

func simulateUser(config LoadTestConfig, userID int) {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	// Each user performs a mix of operations
	for i := 0; i < config.RequestsPerUser; i++ {
		// Randomly choose an operation
		operation := i % 4

		var start time.Time
		var resp *http.Response
		var err error

		switch operation {
		case 0: // Get products (most common)
			start = time.Now()
			resp, err = client.Get(config.BaseURL + "/api/products")
		case 1: // Get single product
			productID := (i % 8) + 1
			start = time.Now()
			resp, err = client.Get(fmt.Sprintf("%s/api/product?id=%d", config.BaseURL, productID))
		case 2: // Get orders (if user exists)
			start = time.Now()
			resp, err = client.Get(fmt.Sprintf("%s/api/orders/user?user_id=user_%d", config.BaseURL, userID))
		case 3: // Create order (less frequent)
			if i%10 == 0 { // Only 10% of requests create orders
				start = time.Now()
				orderData := map[string]interface{}{
					"user_id": fmt.Sprintf("user_%d", userID),
					"items": []map[string]interface{}{
						{
							"product_id": 1,
							"name":       "Laptop",
							"price":      999.99,
							"quantity":   1,
							"image_url":  "https://via.placeholder.com/300x200?text=Laptop",
						},
					},
				}
				jsonData, _ := json.Marshal(orderData)
				resp, err = client.Post(config.BaseURL+"/api/orders", "application/json", bytes.NewBuffer(jsonData))
			} else {
				continue
			}
		}

		if err == nil && resp != nil {
			responseTime := time.Since(start)
			atomic.AddInt64(&totalRequests, 1)

			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				atomic.AddInt64(&successRequests, 1)
			} else {
				atomic.AddInt64(&failedRequests, 1)
			}

			// Track response times
			responseTimeLock.Lock()
			responseTimes = append(responseTimes, responseTime)
			responseTimeLock.Unlock()

			// Drain response body
			io.Copy(io.Discard, resp.Body)
			resp.Body.Close()
		} else {
			atomic.AddInt64(&totalRequests, 1)
			atomic.AddInt64(&failedRequests, 1)
		}

		// Small delay between requests
		time.Sleep(10 * time.Millisecond)
	}
}

func calculateResults(totalTime time.Duration) LoadTestResults {
	responseTimeLock.Lock()
	defer responseTimeLock.Unlock()

	if len(responseTimes) == 0 {
		return LoadTestResults{
			TotalRequests: atomic.LoadInt64(&totalRequests),
			FailedRequests: atomic.LoadInt64(&failedRequests),
			TotalTime: totalTime,
		}
	}

	var totalResponseTime time.Duration
	minTime := responseTimes[0]
	maxTime := responseTimes[0]

	for _, rt := range responseTimes {
		totalResponseTime += rt
		if rt < minTime {
			minTime = rt
		}
		if rt > maxTime {
			maxTime = rt
		}
	}

	avgTime := totalResponseTime / time.Duration(len(responseTimes))
	reqPerSec := float64(atomic.LoadInt64(&totalRequests)) / totalTime.Seconds()

	return LoadTestResults{
		TotalRequests:      atomic.LoadInt64(&totalRequests),
		SuccessfulRequests: atomic.LoadInt64(&successRequests),
		FailedRequests:     atomic.LoadInt64(&failedRequests),
		TotalTime:          totalTime,
		AvgResponseTime:    avgTime,
		MinResponseTime:    minTime,
		MaxResponseTime:    maxTime,
		RequestsPerSec:     reqPerSec,
	}
}

func printResults(results LoadTestResults) {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("📈 LOAD TEST RESULTS")
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("Total Requests:        %d\n", results.TotalRequests)
	fmt.Printf("Successful Requests:   %d (%.2f%%)\n", 
		results.SuccessfulRequests, 
		float64(results.SuccessfulRequests)/float64(results.TotalRequests)*100)
	fmt.Printf("Failed Requests:       %d (%.2f%%)\n", 
		results.FailedRequests,
		float64(results.FailedRequests)/float64(results.TotalRequests)*100)
	fmt.Printf("Total Time:            %v\n", results.TotalTime)
	fmt.Printf("Requests per Second:   %.2f\n", results.RequestsPerSec)
	fmt.Println()
	fmt.Println("Response Times:")
	fmt.Printf("  Average:             %v\n", results.AvgResponseTime)
	fmt.Printf("  Minimum:             %v\n", results.MinResponseTime)
	fmt.Printf("  Maximum:             %v\n", results.MaxResponseTime)
	fmt.Println(strings.Repeat("=", 60))

	// Performance assessment
	if results.RequestsPerSec > 1000 {
		fmt.Println("✅ Excellent performance!")
	} else if results.RequestsPerSec > 500 {
		fmt.Println("✅ Good performance")
	} else if results.RequestsPerSec > 100 {
		fmt.Println("⚠️  Moderate performance - consider optimization")
	} else {
		fmt.Println("❌ Poor performance - needs optimization")
	}

	failureRate := float64(results.FailedRequests) / float64(results.TotalRequests) * 100
	if failureRate > 5 {
		fmt.Printf("⚠️  High failure rate: %.2f%% - check server logs\n", failureRate)
	}
}

