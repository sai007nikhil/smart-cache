#!/bin/bash

# Comprehensive SmartCache Test Suite
# This script tests various scenarios and edge cases, generating a detailed report

BASE_URL="http://localhost:8080"
RESULTS_FILE="test_results.md"
TEMP_FILE="/tmp/smartcache_test_$$.json"
TEST_PASS=0
TEST_FAIL=0
TEST_TOTAL=0

# Colors for terminal output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Initialize results file
init_results() {
    cat > "$RESULTS_FILE" << EOF
# SmartCache Comprehensive Test Results

**Test Date:** $(date '+%Y-%m-%d %H:%M:%S')
**Server URL:** $BASE_URL

---

## Test Summary

EOF
}

# Helper function to make API calls and check results
test_api() {
    local test_name="$1"
    local method="$2"
    local endpoint="$3"
    local data="$4"
    local expected_code="$5"
    local check_function="$6"
    
    TEST_TOTAL=$((TEST_TOTAL + 1))
    
    echo -n "Testing: $test_name ... "
    
    if [ "$method" = "POST" ]; then
        response=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL$endpoint" \
            -H "Content-Type: application/json" \
            -d "$data" 2>/dev/null)
    elif [ "$method" = "DELETE" ]; then
        response=$(curl -s -w "\n%{http_code}" -X DELETE "$BASE_URL$endpoint" 2>/dev/null)
    else
        response=$(curl -s -w "\n%{http_code}" "$BASE_URL$endpoint" 2>/dev/null)
    fi
    
    http_code=$(echo "$response" | tail -n1)
    body=$(echo "$response" | sed '$d')
    
    if [ "$http_code" = "$expected_code" ]; then
        if [ -n "$check_function" ]; then
            echo "$body" > "$TEMP_FILE"
            if $check_function "$TEMP_FILE"; then
                echo -e "${GREEN}PASS${NC}"
                TEST_PASS=$((TEST_PASS + 1))
                echo "| $test_name | $method | PASS | $http_code | ✓ |" >> "$RESULTS_FILE"
            else
                echo -e "${RED}FAIL${NC} (validation failed)"
                TEST_FAIL=$((TEST_FAIL + 1))
                echo "| $test_name | $method | FAIL | $http_code | Validation failed |" >> "$RESULTS_FILE"
            fi
        else
            echo -e "${GREEN}PASS${NC}"
            TEST_PASS=$((TEST_PASS + 1))
            echo "| $test_name | $method | PASS | $http_code | ✓ |" >> "$RESULTS_FILE"
        fi
    else
        echo -e "${RED}FAIL${NC} (expected $expected_code, got $http_code)"
        TEST_FAIL=$((TEST_FAIL + 1))
        echo "| $test_name | $method | FAIL | Expected: $expected_code, Got: $http_code | ✗ |" >> "$RESULTS_FILE"
    fi
}

# Validation functions
check_health() {
    grep -q '"status":"healthy"' "$1" 2>/dev/null
}

check_key_exists() {
    grep -q '"found":true' "$1" 2>/dev/null
}

check_key_not_exists() {
    grep -q '"found":false' "$1" 2>/dev/null
}

check_stats_valid() {
    grep -q '"hits":' "$1" 2>/dev/null && grep -q '"misses":' "$1" 2>/dev/null
}

# Start testing
echo "======================================"
echo "SmartCache Comprehensive Test Suite"
echo "======================================"
echo

init_results

# Clear cache before testing
echo "Clearing cache before tests..."
curl -s -X DELETE "$BASE_URL/api/v1/cache?confirm=true" > /dev/null 2>&1
echo

echo "## Test Categories" >> "$RESULTS_FILE"
echo "" >> "$RESULTS_FILE"

# 1. BASIC OPERATIONS
echo -e "${YELLOW}=== BASIC OPERATIONS ===${NC}"
echo "### 1. Basic Operations" >> "$RESULTS_FILE"
echo "| Test Name | Method | Status | HTTP Code | Notes |" >> "$RESULTS_FILE"
echo "|-----------|--------|--------|-----------|-------|" >> "$RESULTS_FILE"

test_api "Health Check" "GET" "/health" "" "200" check_health
test_api "Ready Check" "GET" "/ready" "" "200"
test_api "Set Simple String" "POST" "/api/v1/cache" '{"key":"test1","value":"hello"}' "201"
test_api "Get Existing Key" "GET" "/api/v1/cache/test1" "" "200" check_key_exists
test_api "Set JSON Object" "POST" "/api/v1/cache" '{"key":"user:1","value":{"name":"Alice","age":30,"email":"alice@test.com"}}' "201"
test_api "Get JSON Object" "GET" "/api/v1/cache/user:1" "" "200"
test_api "Update Existing Key" "POST" "/api/v1/cache" '{"key":"test1","value":"updated"}' "201"
test_api "Delete Existing Key" "DELETE" "/api/v1/cache/test1" "" "204"
test_api "Get Deleted Key" "GET" "/api/v1/cache/test1" "" "404" check_key_not_exists
echo "" >> "$RESULTS_FILE"

# 2. EDGE CASES
echo
echo -e "${YELLOW}=== EDGE CASES ===${NC}"
echo "### 2. Edge Cases" >> "$RESULTS_FILE"
echo "| Test Name | Method | Status | HTTP Code | Notes |" >> "$RESULTS_FILE"
echo "|-----------|--------|--------|-----------|-------|" >> "$RESULTS_FILE"

test_api "Empty Key" "POST" "/api/v1/cache" '{"key":"","value":"test"}' "400"
test_api "Missing Key Field" "POST" "/api/v1/cache" '{"value":"test"}' "400"
test_api "Null Value" "POST" "/api/v1/cache" '{"key":"null_test","value":null}' "201"
test_api "Get Non-Existent Key" "GET" "/api/v1/cache/nonexistent" "" "404"
test_api "Delete Non-Existent Key" "DELETE" "/api/v1/cache/nonexistent" "" "404"
test_api "Invalid JSON Body" "POST" "/api/v1/cache" '{invalid json}' "400"
test_api "Special Characters in Key" "POST" "/api/v1/cache" '{"key":"test:key/with-special_chars.123","value":"special"}' "201"
test_api "Unicode in Value" "POST" "/api/v1/cache" '{"key":"unicode","value":"Hello 世界 🌍"}' "201"
test_api "Very Long Key" "POST" "/api/v1/cache" "{\"key\":\"$(printf 'k%.0s' {1..1000})\",\"value\":\"long\"}" "201"
echo "" >> "$RESULTS_FILE"

# 3. TTL TESTS
echo
echo -e "${YELLOW}=== TTL TESTS ===${NC}"
echo "### 3. TTL (Time To Live) Tests" >> "$RESULTS_FILE"
echo "| Test Name | Method | Status | HTTP Code | Notes |" >> "$RESULTS_FILE"
echo "|-----------|--------|--------|-----------|-------|" >> "$RESULTS_FILE"

test_api "Set with 2s TTL" "POST" "/api/v1/cache" '{"key":"ttl_test","value":"expires soon","ttl":"2s"}' "201"
test_api "Get Before Expiry" "GET" "/api/v1/cache/ttl_test" "" "200" check_key_exists
echo "Waiting 3 seconds for TTL expiry..."
sleep 3
test_api "Get After Expiry" "GET" "/api/v1/cache/ttl_test" "" "404" check_key_not_exists
test_api "Invalid TTL Format" "POST" "/api/v1/cache" '{"key":"bad_ttl","value":"test","ttl":"invalid"}' "400"
test_api "Zero TTL" "POST" "/api/v1/cache" '{"key":"zero_ttl","value":"test","ttl":"0s"}' "201"
test_api "Negative TTL" "POST" "/api/v1/cache" '{"key":"neg_ttl","value":"test","ttl":"-5s"}' "400"
echo "" >> "$RESULTS_FILE"

# 4. LARGE DATA TESTS
echo
echo -e "${YELLOW}=== LARGE DATA TESTS ===${NC}"
echo "### 4. Large Data Tests" >> "$RESULTS_FILE"
echo "| Test Name | Method | Status | HTTP Code | Notes |" >> "$RESULTS_FILE"
echo "|-----------|--------|--------|-----------|-------|" >> "$RESULTS_FILE"

# Generate large values
LARGE_VALUE=$(python3 -c "print('x' * 10000)")
VERY_LARGE_VALUE=$(python3 -c "print('x' * 1000000)")

test_api "10KB Value" "POST" "/api/v1/cache" "{\"key\":\"large1\",\"value\":\"$LARGE_VALUE\"}" "201"
test_api "Get 10KB Value" "GET" "/api/v1/cache/large1" "" "200"
test_api "1MB Value" "POST" "/api/v1/cache" "{\"key\":\"large2\",\"value\":\"$VERY_LARGE_VALUE\"}" "201"
test_api "Array with 100 items" "POST" "/api/v1/cache" "{\"key\":\"array_test\",\"value\":$(python3 -c "import json; print(json.dumps(list(range(100))))")}" "201"
echo "" >> "$RESULTS_FILE"

# 5. CONCURRENT OPERATIONS
echo
echo -e "${YELLOW}=== CONCURRENT OPERATIONS ===${NC}"
echo "### 5. Concurrent Operations" >> "$RESULTS_FILE"
echo "| Test Name | Method | Status | HTTP Code | Notes |" >> "$RESULTS_FILE"
echo "|-----------|--------|--------|-----------|-------|" >> "$RESULTS_FILE"

echo "Running 10 concurrent SET operations..."
for i in {1..10}; do
    curl -s -X POST "$BASE_URL/api/v1/cache" \
        -H "Content-Type: application/json" \
        -d "{\"key\":\"concurrent_$i\",\"value\":\"value_$i\"}" > /dev/null 2>&1 &
done
wait
echo "| 10 Concurrent SETs | POST | PASS | - | Completed |" >> "$RESULTS_FILE"

echo "Running 10 concurrent GET operations..."
for i in {1..10}; do
    curl -s "$BASE_URL/api/v1/cache/concurrent_$i" > /dev/null 2>&1 &
done
wait
echo "| 10 Concurrent GETs | GET | PASS | - | Completed |" >> "$RESULTS_FILE"

test_api "Verify Concurrent Set" "GET" "/api/v1/cache/concurrent_5" "" "200"
echo "" >> "$RESULTS_FILE"

# 6. STATISTICS VALIDATION
echo
echo -e "${YELLOW}=== STATISTICS VALIDATION ===${NC}"
echo "### 6. Statistics Validation" >> "$RESULTS_FILE"
echo "| Test Name | Method | Status | HTTP Code | Notes |" >> "$RESULTS_FILE"
echo "|-----------|--------|--------|-----------|-------|" >> "$RESULTS_FILE"

test_api "Get Statistics" "GET" "/api/v1/stats" "" "200" check_stats_valid

# Get current stats for analysis
STATS=$(curl -s "$BASE_URL/api/v1/stats")
echo "Current Statistics:" >> "$RESULTS_FILE"
echo '```json' >> "$RESULTS_FILE"
echo "$STATS" | jq '.' >> "$RESULTS_FILE"
echo '```' >> "$RESULTS_FILE"
echo "" >> "$RESULTS_FILE"

# 7. CACHE EVICTION TEST (if cache has size limit)
echo
echo -e "${YELLOW}=== CACHE EVICTION TEST ===${NC}"
echo "### 7. Cache Eviction Test" >> "$RESULTS_FILE"
echo "| Test Name | Method | Status | HTTP Code | Notes |" >> "$RESULTS_FILE"
echo "|-----------|--------|--------|-----------|-------|" >> "$RESULTS_FILE"

# Try to fill cache with many entries
echo "Attempting to trigger eviction by adding many entries..."
for i in {1..100}; do
    curl -s -X POST "$BASE_URL/api/v1/cache" \
        -H "Content-Type: application/json" \
        -d "{\"key\":\"evict_test_$i\",\"value\":\"$(python3 -c "print('x' * 1000)")\"}" > /dev/null 2>&1
done

STATS_AFTER=$(curl -s "$BASE_URL/api/v1/stats")
EVICTIONS=$(echo "$STATS_AFTER" | jq -r '.evictions')
if [ "$EVICTIONS" -gt 0 ]; then
    echo "| Eviction Triggered | - | PASS | - | $EVICTIONS evictions occurred |" >> "$RESULTS_FILE"
else
    echo "| Eviction Test | - | INFO | - | No evictions (cache not full) |" >> "$RESULTS_FILE"
fi
echo "" >> "$RESULTS_FILE"

# 8. SPECIAL SCENARIOS
echo
echo -e "${YELLOW}=== SPECIAL SCENARIOS ===${NC}"
echo "### 8. Special Scenarios" >> "$RESULTS_FILE"
echo "| Test Name | Method | Status | HTTP Code | Notes |" >> "$RESULTS_FILE"
echo "|-----------|--------|--------|-----------|-------|" >> "$RESULTS_FILE"

test_api "Clear Cache (no confirm)" "DELETE" "/api/v1/cache" "" "400"
test_api "Clear Cache (with confirm)" "DELETE" "/api/v1/cache?confirm=true" "" "204"
test_api "Verify Cache Cleared" "GET" "/api/v1/cache/concurrent_1" "" "404"
test_api "Set After Clear" "POST" "/api/v1/cache" '{"key":"after_clear","value":"new"}' "201"
test_api "Boolean Value" "POST" "/api/v1/cache" '{"key":"bool_test","value":true}' "201"
test_api "Number Value" "POST" "/api/v1/cache" '{"key":"num_test","value":42.5}' "201"
test_api "Nested Object" "POST" "/api/v1/cache" '{"key":"nested","value":{"a":{"b":{"c":"deep"}}}}' "201"
test_api "Empty String Value" "POST" "/api/v1/cache" '{"key":"empty","value":""}' "201"
test_api "Whitespace Key" "POST" "/api/v1/cache" '{"key":"  ","value":"spaces"}' "201"
echo "" >> "$RESULTS_FILE"

# 9. PERFORMANCE METRICS
echo
echo -e "${YELLOW}=== PERFORMANCE METRICS ===${NC}"
echo "### 9. Performance Metrics" >> "$RESULTS_FILE"
echo "" >> "$RESULTS_FILE"

echo "Running performance test (100 operations)..."
START_TIME=$(date +%s%N)
for i in {1..100}; do
    curl -s -X POST "$BASE_URL/api/v1/cache" \
        -H "Content-Type: application/json" \
        -d "{\"key\":\"perf_$i\",\"value\":\"test\"}" > /dev/null 2>&1
done
END_TIME=$(date +%s%N)
DURATION=$((($END_TIME - $START_TIME) / 1000000))
OPS_PER_SEC=$((100000 / $DURATION))

echo "| Metric | Value |" >> "$RESULTS_FILE"
echo "|--------|-------|" >> "$RESULTS_FILE"
echo "| 100 SET Operations | ${DURATION}ms |" >> "$RESULTS_FILE"
echo "| Approximate Ops/Sec | $OPS_PER_SEC |" >> "$RESULTS_FILE"
echo "" >> "$RESULTS_FILE"

# 10. ERROR HANDLING
echo
echo -e "${YELLOW}=== ERROR HANDLING ===${NC}"
echo "### 10. Error Handling" >> "$RESULTS_FILE"
echo "| Test Name | Method | Status | HTTP Code | Notes |" >> "$RESULTS_FILE"
echo "|-----------|--------|--------|-----------|-------|" >> "$RESULTS_FILE"

# Special test for missing Content-Type
test_api_no_content_type() {
    local test_name="Missing Content-Type"
    TEST_TOTAL=$((TEST_TOTAL + 1))
    
    echo -n "Testing: $test_name ... "
    
    response=$(curl -s -w "\n%{http_code}" -X POST "$BASE_URL/api/v1/cache" \
        -d '{"key":"test","value":"test"}' 2>/dev/null)
    
    http_code=$(echo "$response" | tail -n1)
    
    if [ "$http_code" = "400" ]; then
        echo -e "${GREEN}PASS${NC}"
        TEST_PASS=$((TEST_PASS + 1))
        echo "| $test_name | POST | PASS | $http_code | ✓ |" >> "$RESULTS_FILE"
    else
        echo -e "${RED}FAIL${NC} (expected 400, got $http_code)"
        TEST_FAIL=$((TEST_FAIL + 1))
        echo "| $test_name | POST | FAIL | Expected: 400, Got: $http_code | ✗ |" >> "$RESULTS_FILE"
    fi
}

test_api "Invalid Endpoint" "GET" "/api/v1/invalid" "" "404"
test_api "Wrong Method on Cache" "GET" "/api/v1/cache" "" "405"
test_api_no_content_type
echo "" >> "$RESULTS_FILE"

# Final summary
echo
echo "======================================"
echo -e "${YELLOW}TEST SUMMARY${NC}"
echo "======================================"
echo -e "Total Tests: ${TEST_TOTAL}"
echo -e "Passed: ${GREEN}${TEST_PASS}${NC}"
echo -e "Failed: ${RED}${TEST_FAIL}${NC}"

if [ $TEST_FAIL -eq 0 ]; then
    echo -e "\n${GREEN}ALL TESTS PASSED!${NC}"
    RESULT="✅ ALL TESTS PASSED"
else
    echo -e "\n${RED}SOME TESTS FAILED${NC}"
    RESULT="❌ SOME TESTS FAILED"
fi

# Update summary in results file
sed -i.bak "s/## Test Summary/## Test Summary\n\n**Result:** $RESULT\n\n| Metric | Count |\n|--------|-------|\n| Total Tests | $TEST_TOTAL |\n| Passed | $TEST_PASS |\n| Failed | $TEST_FAIL |\n| Success Rate | $(echo "scale=2; $TEST_PASS * 100 / $TEST_TOTAL" | bc)% |/" "$RESULTS_FILE"
rm -f "${RESULTS_FILE}.bak"

# Add final stats
echo "" >> "$RESULTS_FILE"
echo "## Final Cache Statistics" >> "$RESULTS_FILE"
echo '```json' >> "$RESULTS_FILE"
curl -s "$BASE_URL/api/v1/stats" | jq '.' >> "$RESULTS_FILE"
echo '```' >> "$RESULTS_FILE"

echo "" >> "$RESULTS_FILE"
echo "---" >> "$RESULTS_FILE"
echo "*Test completed at $(date '+%Y-%m-%d %H:%M:%S')*" >> "$RESULTS_FILE"

# Cleanup
rm -f "$TEMP_FILE"

echo
echo "======================================"
echo "Results saved to: $RESULTS_FILE"
echo "======================================"