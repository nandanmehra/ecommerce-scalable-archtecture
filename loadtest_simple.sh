#!/bin/bash

# Simple load test script using curl
# Usage: ./loadtest_simple.sh [number_of_users] [requests_per_user]

USERS=${1:-1000}
REQUESTS=${2:-10}
BASE_URL="http://localhost:8080"

echo "🚀 Starting Load Test"
echo "Users: $USERS"
echo "Requests per user: $REQUESTS"
echo "Base URL: $BASE_URL"
echo ""

# Check if server is running
if ! curl -s "$BASE_URL/api/products" > /dev/null; then
    echo "❌ Server is not running! Please start the server first:"
    echo "   go run ."
    exit 1
fi

echo "✅ Server is running"
echo "Starting load test..."
echo ""

start_time=$(date +%s)

# Function to simulate a user
simulate_user() {
    local user_id=$1
    local success=0
    local failed=0
    
    for i in $(seq 1 $REQUESTS); do
        # Randomly choose endpoint
        case $((i % 3)) in
            0)
                response=$(curl -s -o /dev/null -w "%{http_code}" "$BASE_URL/api/products")
                ;;
            1)
                product_id=$((i % 8 + 1))
                response=$(curl -s -o /dev/null -w "%{http_code}" "$BASE_URL/api/product?id=$product_id")
                ;;
            2)
                response=$(curl -s -o /dev/null -w "%{http_code}" "$BASE_URL/api/orders/user?user_id=user_$user_id")
                ;;
        esac
        
        if [ "$response" -ge 200 ] && [ "$response" -lt 300 ]; then
            ((success++))
        else
            ((failed++))
        fi
        
        sleep 0.01  # Small delay
    done
    
    echo "$success $failed"
}

# Run users in parallel
export -f simulate_user
export BASE_URL REQUESTS

total_success=0
total_failed=0

# Use GNU parallel if available, otherwise run sequentially
if command -v parallel &> /dev/null; then
    results=$(seq 1 $USERS | parallel -j $USERS simulate_user {})
else
    # Fallback: run in background with limited parallelism
    results=$(seq 1 $USERS | xargs -P 50 -I {} bash -c 'simulate_user {}')
fi

# Count results
while IFS= read -r line; do
    success=$(echo $line | cut -d' ' -f1)
    failed=$(echo $line | cut -d' ' -f2)
    total_success=$((total_success + success))
    total_failed=$((total_failed + failed))
done <<< "$results"

end_time=$(date +%s)
duration=$((end_time - start_time))
total_requests=$((total_success + total_failed))
req_per_sec=$(echo "scale=2; $total_requests / $duration" | bc)

echo ""
echo "============================================================"
echo "📈 LOAD TEST RESULTS"
echo "============================================================"
echo "Total Requests:        $total_requests"
echo "Successful Requests:   $total_success ($(echo "scale=2; $total_success * 100 / $total_requests" | bc)%)"
echo "Failed Requests:       $total_failed ($(echo "scale=2; $total_failed * 100 / $total_requests" | bc)%)"
echo "Duration:              ${duration}s"
echo "Requests per Second:   $req_per_sec"
echo "============================================================"


