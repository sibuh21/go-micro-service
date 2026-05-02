-- name: CreateCustomer :exec
INSERT INTO customers (id, name, email, phone, address) 
VALUES ($1, $2, $3, $4, $5);

-- name: GetCustomerByID :one
SELECT id, name, email, phone, address, created_at, updated_at 
FROM customers 
WHERE id = $1;

-- name: ListCustomers :many
SELECT id, name, email, phone, address, created_at, updated_at 
FROM customers 
ORDER BY created_at DESC;

-- name: UpdateCustomer :exec
UPDATE customers 
SET name = $1, email = $2, phone = $3, address = $4, updated_at = NOW() 
WHERE id = $5;

-- name: DeleteCustomer :exec
DELETE FROM customers 
WHERE id = $1;

-- name: CreateVendor :exec
INSERT INTO vendors (id, name, email, phone, address) 
VALUES ($1, $2, $3, $4, $5);

-- name: GetVendorByID :one
SELECT id, name, email, phone, address, created_at, updated_at 
FROM vendors 
WHERE id = $1;

-- name: ListVendors :many
SELECT id, name, email, phone, address, created_at, updated_at 
FROM vendors 
ORDER BY created_at DESC;

-- name: UpdateVendor :exec
UPDATE vendors 
SET name = $1, email = $2, phone = $3, address = $4, updated_at = NOW() 
WHERE id = $5;

-- name: DeleteVendor :exec
DELETE FROM vendors 
WHERE id = $1;
