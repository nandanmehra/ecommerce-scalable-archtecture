#!/bin/bash

# Script to check status of all instances

echo "📊 Instance Status Check"
echo "========================"
echo ""

INSTANCES=${1:-3}
BASE_PORT=8080

for i in $(seq 0 $((INSTANCES - 1))); do
    PORT=$((BASE_PORT + i))
    echo "Instance $i (Port $PORT):"
    
    # Check if process is running
    if pgrep -f "PORT=$PORT go run" > /dev/null; then
        echo "  ✅ Process: Running"
    else
        echo "  ❌ Process: Not running"
    fi
    
    # Check health endpoint
    if curl -s http://localhost:$PORT/health > /dev/null 2>&1; then
        echo "  ✅ Health: Healthy"
        HEALTH=$(curl -s http://localhost:$PORT/health)
        echo "  📋 Response: $HEALTH"
    else
        echo "  ❌ Health: Not responding"
    fi
    
    # Check readiness
    if curl -s http://localhost:$PORT/ready > /dev/null 2>&1; then
        READY=$(curl -s http://localhost:$PORT/ready)
        echo "  ✅ Ready: $READY"
    else
        echo "  ❌ Ready: Not ready"
    fi
    
    # Check API endpoint
    if curl -s http://localhost:$PORT/api/products > /dev/null 2>&1; then
        echo "  ✅ API: Responding"
    else
        echo "  ❌ API: Not responding"
    fi
    
    echo ""
done

echo "Load Balancer (Nginx on port 80):"
if curl -s http://localhost/health > /dev/null 2>&1; then
    echo "  ✅ Nginx: Running and routing"
else
    echo "  ⚠️  Nginx: Not configured or not running"
    echo "     Configure nginx.conf and restart nginx"
fi

