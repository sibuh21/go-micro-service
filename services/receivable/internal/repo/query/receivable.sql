-- name: CreateReceipt :exec
INSERT INTO receipts (id, customer_id, account_id, amount, currency, description, status) 
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: GetReceiptByID :one
SELECT id, customer_id, account_id, amount, currency, description, status, created_at, updated_at 
FROM receipts 
WHERE id = $1;

-- name: ListReceipts :many
SELECT id, customer_id, account_id, amount, currency, description, status, created_at, updated_at 
FROM receipts 
ORDER BY created_at DESC;

-- name: UpdateReceiptStatus :one
UPDATE receipts 
SET status = $1, updated_at = NOW() 
WHERE id = $2 
RETURNING id, customer_id, account_id, amount, currency, description, status, created_at, updated_at;
