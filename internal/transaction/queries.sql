-- name: CreateTransaction :one
INSERT INTO transactions (date, description, category, type, amount, attachments, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetTransaction :one
SELECT * FROM transactions WHERE id = $1;

-- name: ListTransactions :many
SELECT * FROM transactions
WHERE ($1::timestamptz IS NULL OR date >= $1)
  AND ($2::timestamptz IS NULL OR date <  $2)
  AND ($3 = '' OR category = $3)   -- <- kosong = no filter
  AND ($4 = '' OR type     = $4)   -- <- kosong = no filter
ORDER BY date DESC, id DESC
LIMIT $5 OFFSET $6;


-- name: UpdateTransaction :one
UPDATE transactions SET
  date        = $2,
  description = $3,
  category    = $4,
  type        = $5,
  amount      = $6,
  attachments = $7
WHERE id = $1
RETURNING *;

-- name: DeleteTransaction :one
DELETE FROM transactions WHERE id = $1
RETURNING *;
