#!/bin/bash
set -e

# Helper for printing
print_header() {
  echo -e "\n=== $1 ==="
}

WAIT_TIME=1
echo "Waiting for Gateway to be ready..."
sleep 3

print_header "0. Public Endpoints Verification"
echo "Testing Health Check (Should be 200 OK without token)..."
curl -s -f http://localhost:8080/health > /dev/null && echo "Health check OK" || echo "Health check FAILED"

echo "Testing Gateway Swagger (Should be 200 OK without token)..."
curl -s -f http://localhost:8080/swagger/index.html > /dev/null && echo "Gateway Swagger OK" || echo "Gateway Swagger FAILED"

echo "Testing Auth Service Swagger via Gateway (Should be 200 OK without token)..."
curl -s -f http://localhost:8080/v1/auth/swagger/index.html > /dev/null && echo "Auth Service Swagger OK" || echo "Auth Service Swagger FAILED"

echo "Testing Finance Service Swagger via Gateway..."
curl -s -f http://localhost:8080/v1/accounts/swagger/index.html > /dev/null && echo "Finance Service Swagger OK" || echo "Finance Service Swagger FAILED"

echo "Testing Contact Playground (Should be 200 OK without token)..."
curl -s -f http://localhost:8080/contact-playground > /dev/null && echo "Contact Playground OK" || echo "Contact Playground FAILED"

print_header "1. Register & Login"
# Register a finance manager (ignore if already exists)
curl -s -X POST http://localhost:8080/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin_test",
    "email": "admin_test@example.com",
    "password": "password123",
    "role": "finance_manager"
  }' || true

sleep $WAIT_TIME

echo "Logging in..."
LOGIN_RESP=$(curl -s -X POST http://localhost:8080/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin_test@example.com",
    "password": "password123"
  }')

echo "Login Response: $LOGIN_RESP"
# Extract token (assuming standard JSON format)
TOKEN=$(echo $LOGIN_RESP | grep -oP '"access_token":"\K[^"]+')
if [ -z "$TOKEN" ]; then
  echo "Failed to get token!"
  exit 1
fi
echo "Extracted Token: ...${TOKEN: -10}"

sleep $WAIT_TIME

print_header "2. Create Customer & Vendor (via GraphQL)"
echo "Creating Customer..."
CUST_RESP=$(curl -s -X POST http://localhost:8080/query \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "query": "mutation($input: CreateCustomerRequest!) { createCustomer(input: $input) { id name } }",
    "variables": {
      "input": {
        "name": "Abebe Kebede Test",
        "email": "abebe_test_'$RANDOM'@example.com",
        "phone": "+251911'$RANDOM'",
        "address": "Addis Ababa"
      }
    }
  }')
echo "Customer Response: $CUST_RESP"
CUST_ID=$(echo $CUST_RESP | grep -oP '"id":"\K[^"]+')
echo "Customer ID: $CUST_ID"

sleep $WAIT_TIME

echo "Creating Vendor..."
VEND_RESP=$(curl -s -X POST http://localhost:8080/query \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "query": "mutation($input: CreateVendorRequest!) { createVendor(input: $input) { id name } }",
    "variables": {
      "input": {
        "name": "Supply Co Test",
        "email": "supply_test_'$RANDOM'@example.com",
        "phone": "+251922'$RANDOM'",
        "address": "Hawassa"
      }
    }
  }')
echo "Vendor Response: $VEND_RESP"
VEND_ID=$(echo $VEND_RESP | grep -oP '"id":"\K[^"]+')
echo "Vendor ID: $VEND_ID"

sleep $WAIT_TIME

print_header "3. Create an Account"
ACCT_RESP=$(curl -s -X POST http://localhost:8080/v1/accounts \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Main Operating Account Test",
    "currency": "ETB"
  }')
echo "Account Response: $ACCT_RESP"
ACCT_ID=$(echo $ACCT_RESP | grep -oP '"id":"\K[^"]+' | head -n 1) # Sometimes multiple IDs in response depending on schema
echo "Account ID: $ACCT_ID"

sleep $WAIT_TIME

print_header "4. Create & Confirm a Receivable"
echo "Creating Receivable..."
REC_RESP=$(curl -s -X POST http://localhost:8080/v1/receipts \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d "{
    \"customer_id\": \"$CUST_ID\",
    \"account_id\": \"$ACCT_ID\",
    \"amount\": 5000.00,
    \"currency\": \"ETB\",
    \"description\": \"Invoice #001 payment test\"
  }")
echo "Receivable Response: $REC_RESP"
REC_ID=$(echo $REC_RESP | grep -oP '"id":"\K[^"]+')

sleep $WAIT_TIME

echo "Confirming Receivable $REC_ID..."
curl -s -X PATCH http://localhost:8080/v1/receipts/$REC_ID/status \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "CONFIRMED"}' | jq || echo "Confirmation output"

sleep $WAIT_TIME

print_header "5. Create & Confirm a Payable"
echo "Creating Payable..."
PAY_RESP=$(curl -s -X POST http://localhost:8080/v1/payments \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d "{
    \"vendor_id\": \"$VEND_ID\",
    \"account_id\": \"$ACCT_ID\",
    \"amount\": 2000.00,
    \"currency\": \"ETB\",
    \"description\": \"Vendor invoice #042 test\"
  }")
echo "Payable Response: $PAY_RESP"
PAY_ID=$(echo $PAY_RESP | grep -oP '"id":"\K[^"]+')

sleep $WAIT_TIME

echo "Confirming Payable $PAY_ID..."
curl -s -X PATCH http://localhost:8080/v1/payments/$PAY_ID/status \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "CONFIRMED"}' | jq || echo "Confirmation output"

# Wait for events to be completely processed
sleep 3

print_header "6. Check Account Balance & Transaction History"
echo "Checking Account Balance..."
curl -s http://localhost:8080/v1/accounts/$ACCT_ID \
  -H "Authorization: Bearer $TOKEN" | jq

echo -e "\nChecking Transaction History..."
curl -s "http://localhost:8080/v1/accounts/$ACCT_ID/transactions?page=1&page_size=10" \
  -H "Authorization: Bearer $TOKEN" | jq

echo -e "\n=== Test Complete ==="
