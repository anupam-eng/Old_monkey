#!/bin/bash

# Agent Configuration Test Script
# Tests the Agent config save/load functionality via REST API

set -e

echo "========================================="
echo "Agent Configuration Test"
echo "========================================="
echo ""

# Color definitions
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuration - modify these for your setup
API_BASE_URL="http://localhost:8080"
KB_ID="kb-00000001"  # Change to your knowledge base ID
TENANT_ID="1"

echo "Configuration:"
echo "  API URL: ${API_BASE_URL}"
echo "  Knowledge Base ID: ${KB_ID}"
echo "  Tenant ID: ${TENANT_ID}"
echo ""

# Test 1: Get current configuration
echo -e "${YELLOW}Test 1: Get current configuration${NC}"
echo "GET ${API_BASE_URL}/api/v1/initialization/config/${KB_ID}"
RESPONSE=$(curl -s -X GET "${API_BASE_URL}/api/v1/initialization/config/${KB_ID}")
echo "Response:"
echo "$RESPONSE" | jq '.data.agent' || echo "$RESPONSE"
echo ""

# Test 2: Save Agent configuration
echo -e "${YELLOW}Test 2: Save Agent configuration${NC}"
echo "POST ${API_BASE_URL}/api/v1/initialization/initialize/${KB_ID}"

# Prepare test data (full configuration required)
TEST_DATA='{
  "llm": {
    "source": "local",
    "modelName": "qwen3:0.6b",
    "baseUrl": "",
    "apiKey": ""
  },
  "embedding": {
    "source": "local",
    "modelName": "nomic-embed-text:latest",
    "baseUrl": "",
    "apiKey": "",
    "dimension": 768
  },
  "rerank": {
    "enabled": false
  },
  "multimodal": {
    "enabled": false
  },
  "documentSplitting": {
    "chunkSize": 512,
    "chunkOverlap": 100,
    "separators": ["\n\n", "\n", ". ", "! ", "? ", ";"]
  },
  "nodeExtract": {
    "enabled": false
  },
  "agent": {
    "enabled": true,
    "maxIterations": 8,
    "temperature": 0.8,
    "allowedTools": ["knowledge_search", "multi_kb_search", "list_knowledge_bases"]
  }
}'

RESPONSE=$(curl -s -X POST "${API_BASE_URL}/api/v1/initialization/initialize/${KB_ID}" \
  -H "Content-Type: application/json" \
  -d "$TEST_DATA")

if echo "$RESPONSE" | grep -q '"success":true'; then
  echo -e "${GREEN}✓ Agent configuration saved successfully${NC}"
  echo "$RESPONSE" | jq '.' || echo "$RESPONSE"
else
  echo -e "${RED}✗ Agent configuration save failed${NC}"
  echo "$RESPONSE"
fi
echo ""

# Wait for data to be saved
sleep 1

# Test 3: Verify configuration was saved
echo -e "${YELLOW}Test 3: Verify configuration was saved${NC}"
echo "GET ${API_BASE_URL}/api/v1/initialization/config/${KB_ID}"
RESPONSE=$(curl -s -X GET "${API_BASE_URL}/api/v1/initialization/config/${KB_ID}")
AGENT_CONFIG=$(echo "$RESPONSE" | jq '.data.agent')

echo "Agent Config:"
echo "$AGENT_CONFIG" | jq '.'

# Check if configuration values are correct
ENABLED=$(echo "$AGENT_CONFIG" | jq -r '.enabled')
MAX_ITER=$(echo "$AGENT_CONFIG" | jq -r '.maxIterations')
TEMP=$(echo "$AGENT_CONFIG" | jq -r '.temperature')

if [ "$ENABLED" == "true" ] && [ "$MAX_ITER" == "8" ] && [ "$TEMP" == "0.8" ]; then
  echo -e "${GREEN}✓ Configuration verified - all values correct${NC}"
else
  echo -e "${RED}✗ Configuration verification failed${NC}"
  echo "  enabled: $ENABLED (expected: true)"
  echo "  maxIterations: $MAX_ITER (expected: 8)"
  echo "  temperature: $TEMP (expected: 0.8)"
fi
echo ""

# Test 4: Get configuration using Tenant API
echo -e "${YELLOW}Test 4: Get configuration using Tenant API${NC}"
echo "GET ${API_BASE_URL}/api/v1/tenants/${TENANT_ID}/agent-config"
RESPONSE=$(curl -s -X GET "${API_BASE_URL}/api/v1/tenants/${TENANT_ID}/agent-config")
echo "Response:"
echo "$RESPONSE" | jq '.' || echo "$RESPONSE"
echo ""

# Test 5: Database verification (manual)
echo -e "${YELLOW}Test 5: Database Verification${NC}"
echo "Hint: Run the following SQL queries to verify data manually:"
echo ""
echo "PostgreSQL:"
echo "  psql -U postgres -d OLD-MONKEY -c \"SELECT id, agent_config FROM tenants WHERE id = ${TENANT_ID};\""
echo ""
echo "MySQL:"
echo "  mysql -u root -p old-monkey -e \"SELECT id, agent_config FROM tenants WHERE id = ${TENANT_ID};\""
echo ""

echo "========================================="
echo "Tests Complete!"
echo "========================================="
echo ""
echo "If all tests passed, Agent configuration is working correctly."
echo "If any tests failed, check:"
echo "  1. Backend service is running"
echo "  2. Database migrations have been applied"
echo "  3. Knowledge base ID is correct"
echo ""
