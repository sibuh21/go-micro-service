# 🚀 Getting Started

This guide will help you get the microservices project up and running on your local machine.

## 📋 Prerequisites

Before you begin, ensure you have the following installed:
- [Docker](https://docs.docker.com/get-docker/) & [Docker Compose](https://docs.docker.com/compose/install/)
- [Go 1.25+](https://go.dev/dl/) (optional, for local development outside Docker)
- A tool for testing APIs (e.g., `curl`, Postman, or Insomnia)

---

## 🛠️ Step 1: Clone and Setup

1. **Clone the repository:**
   ```bash
   git clone https://github.com/BM-Technology-Et/MISGANAW-BE-CC-GO.git
   cd MISGANAW-BE-CC-GO
   ```

2. **Run the Setup Script:**
   This project includes a script to automatically create your `.env` and `config.yaml` files from templates:
   ```bash
   chmod +x setup.sh
   ./setup.sh
   ```
   *The defaults in the example files are pre-configured to work with the Docker Compose setup.*
---

---

## 🏗️ Step 2: Launch the Services

Run the following command to build and start all containers in detached mode:

```bash
docker compose up -d --build
```

### 🔍 Verification
You can check the status of your containers using:
```bash
docker compose ps
```

All containers should show a status of **Up (healthy)** or **Up**. To see the logs for all services:
```bash
docker compose logs -f
```

---

## 📁 Project Architecture

The system consists of several microservices and infrastructure components:

- **API Gateway** (`:8080`): The entry point for all client requests.
- **Auth Service** (`:8081`): Handles JWT registration, login, and validation.
- **Contact Service** (`:8082`): GraphQL-based service for Managing Customers and Vendors.
- **Finance Service** (`:8083`): Manages general ledgers, accounts, and transaction history.
- **Receivable Service** (`:8084`): Handles customer payment receipts.
- **Payable Service** (`:8085`): Handles vendor payment receipts.
- **Infrastructure**: PostgreSQL (multiple databases) and RabbitMQ (event broker).

---

## 📋 Example API Usage

All requests go through the **API Gateway** at `http://localhost:8080`.

### 1. Register & Login

```bash
# Register a finance manager
curl -X POST http://localhost:8080/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "email": "admin@example.com",
    "password": "password123",
    "role": "finance_manager"
  }'

# Login
curl -X POST http://localhost:8080/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "admin@example.com",
    "password": "password123"
  }'

# Save the access_token from the response
export TOKEN="<access_token>"
```

### 2. Create Customer & Vendor (via GraphQL)

Contact Service is now GraphQL-based. All requests should be sent to `/query`.

```bash
# Create a customer
curl -X POST http://localhost:8080/query \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "query": "mutation($input: CreateCustomerRequest!) { createCustomer(input: $input) { id name } }",
    "variables": {
      "input": {
        "name": "Abebe Kebede",
        "email": "abebe@example.com",
        "phone": "+251911123456",
        "address": "Addis Ababa"
      }
    }
  }'

# Create a vendor
curl -X POST http://localhost:8080/query \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "query": "mutation($input: CreateVendorRequest!) { createVendor(input: $input) { id name } }",
    "variables": {
      "input": {
        "name": "Supply Co",
        "email": "supply@example.com",
        "phone": "+251922654321",
        "address": "Hawassa"
      }
    }
  }'
```

### 3. Create an Account

```bash
curl -X POST http://localhost:8080/v1/accounts \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Main Operating Account",
    "currency": "ETB"
  }'
# Save the account ID (UUID)
```

### 4. Create & Confirm a Receivable (Customer Payment)

```bash
# Create receipt (starts as DRAFT)
curl -X POST http://localhost:8080/v1/receipts \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "customer_id": "<customer-uuid>",
    "account_id": "<account-uuid>",
    "amount": 5000.00,
    "currency": "ETB",
    "description": "Invoice #001 payment"
  }'

# Confirm receipt → triggers event → Finance increases balance
curl -X PATCH http://localhost:8080/v1/receipts/<receipt-uuid>/status \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "CONFIRMED"}'
```

### 5. Create & Confirm a Payable (Vendor Payment)

```bash
# Create payment (starts as DRAFT)
curl -X POST http://localhost:8080/v1/payments \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "vendor_id": "<vendor-uuid>",
    "account_id": "<account-uuid>",
    "amount": 2000.00,
    "currency": "ETB",
    "description": "Vendor invoice #042"
  }'

# Confirm payment → triggers event → Finance decreases balance
curl -X PATCH http://localhost:8080/v1/payments/<payment-uuid>/status \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"status": "CONFIRMED"}'
```

### 6. Check Account Balance & Transaction History

```bash
# Get account (shows current balance)
curl http://localhost:8080/v1/accounts/<account-uuid> \
  -H "Authorization: Bearer $TOKEN"

# Get paginated transaction history
curl "http://localhost:8080/v1/accounts/<account-uuid>/transactions?page=1&page_size=10" \
  -H "Authorization: Bearer $TOKEN"
```

---

## 🧪 Service Documentation

Each service provides its own Swagger documentation (where available):
- **Gateway**: `http://localhost:8080/swagger/index.html`
- **Finance**: `http://localhost:8083/swagger/index.html`
- **Contact Playground**: `http://localhost:8082/` (Interactive GraphQL UI)

## 🐳 Useful Docker Commands

- **Stop all services:** `docker compose down`
- **Rebuild a specific service:** `docker compose up -d --build finance`
- **Reset everything (including data):** `docker compose down -v`
