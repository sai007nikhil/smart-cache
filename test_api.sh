#!/bin/bash

BASE_URL="http://localhost:8080"

echo "Testing SmartCache API..."
echo

echo "1. Health Check"
curl -s $BASE_URL/health | jq .
echo

echo "2. Set a value with TTL"
curl -s -X POST $BASE_URL/api/v1/cache \
  -H "Content-Type: application/json" \
  -d '{"key":"user:123","value":{"name":"John","age":30},"ttl":"5m"}' | jq .
echo

echo "3. Get the value"
curl -s $BASE_URL/api/v1/cache/user:123 | jq .
echo

echo "4. Set another value"
curl -s -X POST $BASE_URL/api/v1/cache \
  -H "Content-Type: application/json" \
  -d '{"key":"product:456","value":{"name":"Laptop","price":999.99}}' | jq .
echo

echo "5. Get cache statistics"
curl -s $BASE_URL/api/v1/stats | jq .
echo

echo "6. Delete a value"
curl -s -X DELETE $BASE_URL/api/v1/cache/user:123
echo "Deleted user:123"
echo

echo "7. Try to get deleted value"
curl -s $BASE_URL/api/v1/cache/user:123 | jq .
echo

echo "8. Final statistics"
curl -s $BASE_URL/api/v1/stats | jq .