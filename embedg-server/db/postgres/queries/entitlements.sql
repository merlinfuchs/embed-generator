-- name: GetActiveEntitlementsForGuild :many
SELECT * FROM entitlements 
WHERE deleted = false 
  AND (starts_at IS NULL OR starts_at < NOW()) 
  AND (ends_at IS NULL OR ends_at > NOW()) 
  AND (guild_id = $1 OR consumed_guild_id = $1);

-- name: GetActiveEntitlementsForUser :many
SELECT * FROM entitlements 
WHERE deleted = false 
  AND (starts_at IS NULL OR starts_at < NOW()) 
  AND (ends_at IS NULL OR ends_at > NOW()) 
  AND user_id = $1;

-- name: GetEntitlements :many
SELECT * FROM entitlements;

-- name: GetEntitlement :one
SELECT * FROM entitlements WHERE id = $1 AND user_id = $2;

-- name: UpdateEntitlementConsumedGuildID :one
UPDATE entitlements SET consumed = true, consumed_guild_id = $2 WHERE id = $1 AND consumed_guild_id IS NULL RETURNING *;

-- name: UpsertEntitlement :one
INSERT INTO entitlements (
  id,
  user_id,
  guild_id,
  updated_at,
  deleted,
  sku_id,
  starts_at,
  ends_at,
  consumed
) VALUES (
  $1,
  $2,
  $3,
  $4,
  $5,
  $6,
  $7,
  $8,
  $9
) 
ON CONFLICT (id) 
DO UPDATE SET 
  deleted = $5, 
  starts_at = $7, 
  ends_at = $8, 
  updated_at = $4, 
  consumed = $9
RETURNING *;

-- name: GetEntitledUserIDs :many
SELECT DISTINCT user_id FROM entitlements;

-- name: UpsertBillingEntitlement :one
-- The entitlement of a subscription or purchase made outside Discord. Unlike Discord's, its plan
-- and server can change, so every column is updated.
INSERT INTO entitlements (
  id,
  user_id,
  guild_id,
  updated_at,
  deleted,
  sku_id,
  starts_at,
  ends_at,
  consumed,
  consumed_guild_id,
  subscription_id,
  purchase_id
) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12
)
ON CONFLICT (id)
DO UPDATE SET
  user_id = EXCLUDED.user_id,
  guild_id = EXCLUDED.guild_id,
  updated_at = EXCLUDED.updated_at,
  deleted = EXCLUDED.deleted,
  sku_id = EXCLUDED.sku_id,
  starts_at = EXCLUDED.starts_at,
  ends_at = EXCLUDED.ends_at,
  consumed = EXCLUDED.consumed,
  consumed_guild_id = EXCLUDED.consumed_guild_id
RETURNING *;

-- name: SetPurchaseEntitlementDeleted :exec
UPDATE entitlements SET deleted = true, updated_at = $2 WHERE purchase_id = $1;
