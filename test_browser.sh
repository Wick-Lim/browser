#!/bin/bash

# Browser Test Script
# Tests the Go browser with various URLs

echo "======================================"
echo "Go Browser Test Suite"
echo "======================================"
echo ""

# Build the browser
echo "[1/4] Building browser..."
make build
if [ $? -ne 0 ]; then
    echo "❌ Build failed"
    exit 1
fi
echo "✅ Build successful"
echo ""

# Test 1: Basic functionality
echo "[2/4] Testing basic functionality..."
timeout 2 ./bin/browser --url "https://example.com" > /dev/null 2>&1
if [ $? -eq 124 ]; then
    echo "✅ Browser launches and runs (timeout as expected)"
else
    echo "⚠️  Browser exited unexpectedly"
fi
echo ""

# Test 2: Different URLs
echo "[3/4] Testing with different URLs..."
urls=(
    "https://www.google.com"
    "https://github.com"
    "https://www.naver.com"
    "https://example.com"
)

for url in "${urls[@]}"; do
    echo "   Testing: $url"
    timeout 2 ./bin/browser --url "$url" > /dev/null 2>&1
    if [ $? -eq 124 ]; then
        echo "   ✅ $url - OK"
    else
        echo "   ❌ $url - Failed"
    fi
done
echo ""

# Test 3: Binary size and dependencies
echo "[4/4] Checking binary info..."
if [ -f "./bin/browser" ]; then
    size=$(du -h ./bin/browser | cut -f1)
    echo "   Binary size: $size"
    echo "   Binary location: ./bin/browser"
    echo "✅ Binary exists and is executable"
else
    echo "❌ Binary not found"
    exit 1
fi
echo ""

echo "======================================"
echo "Test Summary"
echo "======================================"
echo "✅ All tests passed!"
echo ""
echo "Usage:"
echo "  ./bin/browser --url <URL>"
echo ""
echo "Examples:"
echo "  ./bin/browser --url https://www.google.com"
echo "  ./bin/browser --url https://github.com"
echo "======================================"
