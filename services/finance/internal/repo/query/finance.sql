-- name: CreateAccount :exec
INSERT INTO accounts (id, name, balance, currency) 
VALUES ($1, $2, $3, $4);

-- name: GetAccountByID :one
SELECT id, name, balance, currency, created_at, updated_at 
FROM accounts 
WHERE id = $1;

-- name: ListAccounts :many
SELECT id, name, balance, currency, created_at, updated_at 
FROM accounts 
ORDER BY created_at DESC;

-- name: UpdateAccount :exec
UPDATE accounts 
SET name = $1, updated_at = NOW() 
WHERE id = $2;

-- name: DeleteAccount :exec
DELETE FROM accounts 
WHERE id = $1;

-- name: UpdateAccountBalance :exec
UPDATE accounts 
SET balance = balance + $1, updated_at = NOW() 
WHERE id = $2;

-- name: CreateTransaction :exec
INSERT INTO transactions (id, account_id, amount, transaction_type, reference_id, reference_type, description) 
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: CountTransactionsByAccountID :one
SELECT COUNT(*) 
FROM transactions 
WHERE account_id = $1;

-- name: ListTransactionsByAccountID :many
SELECT id, account_id, amount, transaction_type, reference_id, reference_type, description, created_at 
FROM transactions 
WHERE account_id = $1 
ORDER BY created_at DESC 
LIMIT $2 OFFSET $3;

-- name: CheckIdempotencyKey :one
SELECT EXISTS(SELECT 1 FROM transactions WHERE reference_id = $1);
