#!/bin/bash

# Performance monitoring script for Go Excel Cold Email Generator

echo "📊 Go Excel Cold Email Generator - Performance Monitor"
echo "=================================================="

SERVER_URL="http://localhost:8080"

# Check if server is running
echo "🔍 Checking server health..."
if curl -s "$SERVER_URL/health" > /dev/null; then
    echo "✅ Server is running"
    
    # Get health status
    echo ""
    echo "📈 Server Status:"
    curl -s "$SERVER_URL/health" | jq '.'
    
    echo ""
    echo "📁 Processed Files:"
    curl -s "$SERVER_URL/files" | jq '.count, .files[] | select(.status == "completed") | .original_name'
    
    echo ""
    echo "⏱️  Performance Stats:"
    
    # Memory usage
    echo "Memory Usage:"
    ps aux | grep go_excel_app | grep -v grep | awk '{print "  RSS: " $6/1024 " MB, VSZ: " $5/1024 " MB"}'
    
    # CPU usage
    echo "CPU Usage:"
    ps aux | grep go_excel_app | grep -v grep | awk '{print "  CPU: " $3 "%"}'
    
    # Disk usage of uploads directory
    echo "Disk Usage (uploads):"
    du -sh uploads/ 2>/dev/null || echo "  uploads/ directory not found"
    
    # Network connections
    echo "Network Connections:"
    netstat -an | grep :8080 | wc -l | awk '{print "  Active connections: " $1}'
    
else
    echo "❌ Server is not running"
    echo "   Start the server with: ./start.sh or make run"
fi

echo ""
echo "🔄 Real-time monitoring: watch -n 5 ./monitor.sh"
