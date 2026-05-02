-- name: CreatePayment :exec
INSERT INTO payments (id, vendor_id, account_id, amount, currency, description, status) 
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetPaymentByID :one
SELECT id, vendor_id, account_id, amount, currency, description, status, created_at, updated_at 
FROM payments 
WHERE id = $1;

-- name: ListPayments :many
SELECT id, vendor_id, account_id, amount, currency, description, status, created_at, updated_at 
FROM payments 
ORDER BY created_at DESC;

-- name: UpdatePaymentStatus :one
UPDATE payments 
SET status = $1, updated_at = NOW() 
WHERE id = $2 
RETURNING id, vendor_id, account_id, amount, currency, description, status, created_at, updated_at;
