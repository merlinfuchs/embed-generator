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

-- name: GetOpenSubscriptionForGuild :one
-- A subscription of the server that still bills, whoever bought it. Paused and canceled ones don't.
SELECT * FROM subscriptions WHERE guild_id = $1 AND status IN ('active', 'trialing', 'past_due') ORDER BY created_at DESC LIMIT 1;

-- name: GetLatestCustomerID :one
-- The Paddle customer of the user's latest subscription or purchase.
SELECT customer_id FROM (
  SELECT customer_id, created_at FROM subscriptions WHERE subscriptions.user_id = $1
  UNION ALL
  SELECT customer_id, created_at FROM purchases WHERE purchases.user_id = $1
) AS orders
WHERE customer_id <> ''
ORDER BY created_at DESC
LIMIT 1;
