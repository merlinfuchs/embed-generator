-- name: UpsertSubscription :one
-- Returns no row when the stored state is newer than the event, which leaves it untouched.
INSERT INTO subscriptions (
  id,
  type,
  user_id,
  guild_id,
  customer_id,
  price_id,
  status,
  current_period_ends_at,
  canceled_at,
  event_occurred_at,
  created_at,
  updated_at
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
)
ON CONFLICT (id)
DO UPDATE SET
  price_id = EXCLUDED.price_id,
  status = EXCLUDED.status,
  current_period_ends_at = EXCLUDED.current_period_ends_at,
  canceled_at = EXCLUDED.canceled_at,
  event_occurred_at = EXCLUDED.event_occurred_at,
  updated_at = EXCLUDED.updated_at
WHERE subscriptions.event_occurred_at <= EXCLUDED.event_occurred_at
RETURNING *;

-- name: GetSubscription :one
SELECT * FROM subscriptions WHERE id = $1;

-- name: GetSubscriptionsForUser :many
SELECT * FROM subscriptions WHERE user_id = $1 ORDER BY created_at DESC;
