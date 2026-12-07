-- name: GetEnabledStickyMessages :many
-- Only those of guilds on the given shards, see sharding.ShardIDByGuild.
SELECT * FROM sticky_messages
WHERE enabled = true
  AND (guild_id::bigint >> 22) % sqlc.arg(shard_count)::bigint = ANY(sqlc.arg(shard_ids)::bigint[]);

-- name: GetStickyMessages :many
SELECT * FROM sticky_messages WHERE guild_id = $1 ORDER BY created_at, id;

-- name: GetStickyMessage :one
SELECT * FROM sticky_messages WHERE id = $1 AND guild_id = $2;

-- name: DeleteStickyMessage :one
DELETE FROM sticky_messages WHERE id = $1 AND guild_id = $2 RETURNING *;

-- name: InsertStickyMessage :one
INSERT INTO sticky_messages (
    id,
    creator_id,
    guild_id,
    channel_id,
    saved_message_id,
    name,
    cooldown_seconds,
    enabled,
    repost_pending,
    created_at,
    updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
) RETURNING *;

-- name: UpdateStickyMessage :one
UPDATE sticky_messages SET
    creator_id = $3,
    channel_id = $4,
    saved_message_id = $5,
    name = $6,
    cooldown_seconds = $7,
    enabled = $8,
    repost_pending = $9,
    updated_at = $10,
    last_error = NULL,
    last_error_at = NULL
WHERE id = $1 AND guild_id = $2 RETURNING *;

-- Only applies while the sticky message is still as it was when posting started, and nobody else
-- recorded a post since. Two posts at once would otherwise leave one that nothing removes.
-- name: RecordStickyMessagePost :execrows
UPDATE sticky_messages SET
    message_id = sqlc.arg(message_id),
    message_channel_id = channel_id,
    message_webhook_id = sqlc.narg(message_webhook_id),
    last_posted_at = sqlc.arg(last_posted_at),
    repost_pending = false,
    last_error = NULL,
    last_error_at = NULL
WHERE id = sqlc.arg(id) AND guild_id = sqlc.arg(guild_id) AND updated_at = sqlc.arg(updated_at) AND enabled = true
    AND message_id IS NOT DISTINCT FROM sqlc.narg(previous_message_id);

-- name: StopStickyMessage :exec
UPDATE sticky_messages SET
    enabled = false,
    last_error = sqlc.arg(last_error),
    last_error_at = sqlc.arg(last_error_at)
WHERE id = sqlc.arg(id) AND guild_id = sqlc.arg(guild_id) AND updated_at = sqlc.arg(updated_at);
