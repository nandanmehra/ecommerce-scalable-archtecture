#!/bin/bash

# Script to stop all running instances

echo "🛑 Stopping all e-commerce instances..."

# Kill all go run processes
pkill -f "go run" || true

# Wait a moment
sleep 2

# Check if any are still running
if pgrep -f "go run" > /dev/null; then
    echo "⚠️  Some instances may still be running"
    echo "   Force kill: pkill -9 -f 'go run'"
else
    echo "✅ All instances stopped"
fi

