#!/bin/bash

# Phase 4 Simple Load Test Script
# Tests API Gateway and individual services

echo "🚀 Phase 4 Load Testing"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Test API Gateway
echo -e "${BLUE}🌐 Testing API Gateway (http://localhost)${NC}"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
ab -n 1000 -c 100 http://localhost/api/products 2>&1 | grep -E "(Requests per second|Time per request|Failed requests)"
echo ""

# Test Products Service
echo -e "${BLUE}🔧 Testing Products Service (http://localhost:8081)${NC}"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
ab -n 1000 -c 100 http://localhost:8081/api/products 2>&1 | grep -E "(Requests per second|Time per request|Failed requests)"
echo ""

# Test Orders Service
echo -e "${BLUE}🔧 Testing Orders Service (http://localhost:8082)${NC}"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
ab -n 500 -c 50 http://localhost:8082/api/orders 2>&1 | grep -E "(Requests per second|Time per request|Failed requests)"
echo ""

# Test Users Service
echo -e "${BLUE}🔧 Testing Users Service (http://localhost:8083)${NC}"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
ab -n 500 -c 50 http://localhost:8083/api/users 2>&1 | grep -E "(Requests per second|Time per request|Failed requests)"
echo ""

echo -e "${GREEN}✅ Load testing complete!${NC}"
echo ""
echo "💡 Tips:"
echo "   - For detailed results, use: go run cmd/loadtest/main.go"
echo "   - For professional testing, use: k6 run loadtest/k6-gateway.js"
echo "   - Monitor services during testing for bottlenecks"

