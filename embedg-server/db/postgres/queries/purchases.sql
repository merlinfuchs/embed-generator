-- name: InsertPurchase :one
-- Returns no row when the purchase is already stored, as the provider may send it more than once.
INSERT INTO purchases (
  id,
  type,
  user_id,
  guild_id,
  customer_id,
  price_id,
  created_at,
  updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8
)
ON CONFLICT (id) DO NOTHING
RETURNING *;

-- name: GetPurchase :one
SELECT * FROM purchases WHERE id = $1;

-- name: GetPurchasesForUser :many
SELECT * FROM purchases WHERE user_id = $1 ORDER BY created_at DESC;

-- name: SetPurchaseRefunded :one
UPDATE purchases SET refunded_at = $2, updated_at = $3 WHERE id = $1 AND refunded_at IS NULL RETURNING *;
