#!/bin/bash
set -e

BASE_URL="${BASE_URL:-http://localhost:8080}"
VUS="${VUS:-20}"
DURATION="${DURATION:-30s}"

echo "========================================="
echo "Load Test - Master-Slave Architecture"
echo "========================================="
echo "Target:  $BASE_URL"
echo "VUs:     $VUS"
echo "Duration: $DURATION"
echo ""

echo "--- Scenario 1: Read-heavy (90% GET, 10% POST) ---"
k6 run -e BASE_URL="$BASE_URL" -e VUS="$VUS" -e DURATION="$DURATION" -e READ_RATIO=0.9 load-test.js

echo ""
echo "--- Scenario 2: Write-heavy (50% GET, 50% POST) ---"
k6 run -e BASE_URL="$BASE_URL" -e VUS="$VUS" -e DURATION="$DURATION" -e READ_RATIO=0.5 load-test.js

echo ""
echo "--- Scenario 3: Read-only (100% GET) ---"
k6 run -e BASE_URL="$BASE_URL" -e VUS="$VUS" -e DURATION="$DURATION" -e READ_RATIO=1.0 load-test.js

echo ""
echo "Benchmark complete."
