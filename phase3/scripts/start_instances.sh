#!/bin/bash

# Script to start multiple instances for Phase 3 load balancing
# Usage: ./scripts/start_instances.sh [number_of_instances]

INSTANCES=${1:-3}
BASE_PORT=8080

echo "🚀 Starting $INSTANCES instances for load balancing..."

# Kill any existing instances
echo "🧹 Cleaning up existing instances..."
pkill -f "go run" || true
sleep 2

# Start instances
for i in $(seq 0 $((INSTANCES - 1))); do
    PORT=$((BASE_PORT + i))
    echo "Starting instance on port $PORT..."
    
    # Start in background
    PORT=$PORT go run . > /tmp/ecommerce_$PORT.log 2>&1 &
    PID=$!
    echo "  Instance $i: PID $PID, Port $PORT"
    
    # Wait a bit before starting next instance
    sleep 1
done

echo ""
echo "✅ Started $INSTANCES instances"
echo ""
echo "Instances running on:"
for i in $(seq 0 $((INSTANCES - 1))); do
    PORT=$((BASE_PORT + i))
    echo "  - http://localhost:$PORT"
done
echo ""
echo "📊 Check logs:"
for i in $(seq 0 $((INSTANCES - 1))); do
    PORT=$((BASE_PORT + i))
    echo "  - tail -f /tmp/ecommerce_$PORT.log"
done
echo ""
echo "🛑 To stop all instances: ./scripts/stop_instances.sh"
echo ""

# Wait a moment for servers to start
sleep 3

# Check health
echo "🏥 Health check:"
for i in $(seq 0 $((INSTANCES - 1))); do
    PORT=$((BASE_PORT + i))
    if curl -s http://localhost:$PORT/health > /dev/null; then
        echo "  ✅ Instance $PORT: Healthy"
    else
        echo "  ❌ Instance $PORT: Not responding"
    fi
done

