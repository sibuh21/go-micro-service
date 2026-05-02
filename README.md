# 🧩 Coding Challenge (Golang)

> [!IMPORTANT]
> **To run this project, please follow the [Getting Started Guide](get-started.md).**

Welcome to the ** Coding Challenge**!

This challenge tests your ability to design and implement a **scalable, secure, and modular backend system** using **Golang microservices**.  
It focuses on **architecture, service communication, and security design** — not UI or boilerplate CRUD.

---

## 🎯 Objective

Build a small microservice ecosystem that represents a subset of a bigger system:

- **Contacts Service** → manages Customers & Vendors  
- **Finance Service** → manages Accounts (increase/decrease balances, transaction history)  
- **Receivable Service** → creates receipts of payment (customer receipts)  
- **Payable Service** → creates payment receipts (vendor payments)  
- **Auth Service** → handles Authentication & Authorization  
- **API Gateway** → routes and secures requests between clients and internal services  

You are expected to demonstrate:
- Sound architectural design choices
- Service isolation and inter-service communication
- Proper security and RBAC
- Working deployment using Docker

---

## 🧠 Functional Overview

### **1. Contact Service**
- Manage `Customer` and `Vendor` entities (CRUD)
- Expose REST API: `/customers`, `/vendors`
- Emit events on `created` or `updated` actions

### **2. Finance Service**
- Manage `Account` entities (CRUD: add, delete, modify)
- Track current account amount (balance)
- Maintain a **transaction history** for each account:
  - Payment receipts (from Receivable Service)
  - Invoice receipts / payment records (from Payable Service)
- Subscribe to events from:
  - Receivable Service (`receivable.payment.receipt`) → Increase account balance / record receipt
  - Payable Service (`payable.payment.receipt`) → Decrease account balance / record payment
- Expose REST API: `/accounts`, `/accounts/{id}/transactions`

### **3. Receivable Service**
- Create **Receipts of Payment** linked to Customers (i.e., when a customer pays an invoice)
- On receipt creation, emit event `receivable.payment.receipt` with payload including account ID, amount, customer ID, receipt metadata
- Status: `Draft`, `Confirmed`, `Recorded`

### **4. Payable Service**
- Create **Payment Receipts** linked to Vendors (i.e., when paying a vendor invoice)
- On payment creation, emit event `payable.payment.receipt` with payload including account ID, amount, vendor ID, payment metadata
- Status: `Draft`, `Confirmed`, `Recorded`

### **5. Auth Service**
- JWT-based Authentication and Authorization
- Support at least two roles:
  - `finance_manager` — full access to finance endpoints
  - `accountant` — create receipts and view transactions
- Validate JWTs issued to users and inter-service tokens

### **6. API Gateway**
- Routes requests to microservices
- Validates JWTs
- Optionally enforce RBAC at the edge and perform request logging

---

## 🧱 Architecture Requirements

Each service must:
- Run independently (own Docker container)
- Have its own database (Postgres or SQLite)
- Use REST APIs and GraphQL (atleast for one of the services) for synchronous communication
- Use a message broker (RabbitMQ, NATS, Kafka, or in-memory pub/sub) for async communication between services
- Implement role-based authorization on key endpoints
- Be documented with OpenAPI/Swagger

---

## ⚙️ Recomended Project Structure Example / Flexible according to your preference.
```bash
microservice-challenge/
├── services/
│   ├── auth/          # Handles authentication and JWT-based authorization
│   ├── contact/       # Manages customer and vendor contact information
│   ├── finance/       # Accounts, balances, transaction history
│   ├── receivable/    # Creates customer payment receipts (increases accounts)
│   └── payable/       # Creates vendor payment receipts (decreases accounts)
├── gateway/           # API gateway for routing and aggregation
├── docker-compose.yml # Container orchestration for local setup
└── README.md          # Documentation and setup guide
```
---

## 🔁 Inter-Service Communication

- **Sync Call Example:**
  
- Receivable Service → Contact Service (GET /customers/{id}) to validate customer details before recording a receipt.
- Payable Service → Contact Service (GET /vendors/{id}) to validate vendor details before recording a payment.

- **Async Event Example:**
- Receivable Service publishes receivable.payment.receipt → Finance Service subscribes → Finance records transaction and increases account balance.
- Payable Service publishes payable.payment.receipt → Finance Service subscribes → Finance records transaction and decreases account balance.

**Important behaviors:**

- Finance Service must keep accurate running balances and an immutable-enough transaction log for auditing.
- Event consumers should be idempotent to handle duplicated events.

---

## 🧠 Architecture Diagram (Mermaid)
# 🧠 Architecture Diagram — Finance-Based Microservice System

```mermaid
flowchart LR
    subgraph Gateway[API Gateway]
        G[Routing + JWT Validation]
    end

    subgraph AuthService[Auth Service]
        A[(User DB)]
    end

    subgraph ContactService[Contact Service]
        C[(Contact DB)]
    end

    subgraph FinanceService[Finance Service]
        F[(Accounts DB)]
    end

    subgraph ReceivableService[Receivable Service]
        R[(Receivable DB)]
    end

    subgraph PayableService[Payable Service]
        P[(Payable DB)]
    end

    MQ((Message Broker))

    G -->|REST| AuthService
    G -->|REST| ContactService
    G -->|REST| FinanceService
    G -->|REST| ReceivableService
    G -->|REST| PayableService

    ReceivableService -->|Validate Customer| ContactService
    PayableService -->|Validate Vendor| ContactService

    ReceivableService -->|Publish receivable.payment.receipt| MQ
    PayableService -->|Publish payable.payment.receipt| MQ
    FinanceService -->|Subscribe to receipts| MQ

    ReceivableService -->|Sync call - optional| FinanceService
    PayableService -->|Sync call - optional| FinanceService

```

## 3️⃣ Example Flow

- Create a Vendor via Contact Service
- Create a Payable (payment to Vendor) via Payable Service → triggers event payable.payment.receipt → Finance Service records transaction and decreases the selected account balance (and stores payment history)
- Create a Customer via Contact Service
- Create a Receivable (customer payment receipt) via Receivable Service → triggers event receivable.payment.receipt → Finance Service records transaction and increases the selected account balance (and stores receipt history)

Account behavior: accounts can be added, deleted, and modified. Each account maintains a history of all payment receipts and invoice receipts that affected its balance. The Finance Service should expose endpoints to query current balance and a paginated transaction history.

## 📦 Submission Instructions

Push your complete solution to this GitHub repository

Include:
- Source code
- Architecture diagram
- Setup guide
- Example API usage (with sample curl or Postman)

Add your name and contact in the README header

## Good luck! 🚀
Use this challenge to show how you approach real-world backend problems — not just syntax, but architecture, communication, and design thinking.
