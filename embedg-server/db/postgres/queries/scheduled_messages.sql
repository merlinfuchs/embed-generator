-- Due messages of the guilds on the given shards, oldest first. The shard of a guild is its id
-- shifted right by 22 bits modulo the shard count, same as disgo's sharding.ShardIDByGuild.
-- name: GetDueScheduledMessages :many
SELECT * FROM scheduled_messages
WHERE next_at <= sqlc.arg(now) AND enabled = true
  AND (guild_id::bigint >> 22) % sqlc.arg(shard_count)::int = ANY(sqlc.arg(shard_ids)::int[])
ORDER BY next_at;

-- name: GetScheduledMessages :many
SELECT * FROM scheduled_messages WHERE guild_id = $1 ORDER BY updated_at DESC;

-- name: GetScheduledMessage :one
SELECT * FROM scheduled_messages WHERE id = $1 AND guild_id = $2;

-- name: DeleteScheduledMessage :one
DELETE FROM scheduled_messages WHERE id = $1 AND guild_id = $2 RETURNING *;

-- name: InsertScheduledMessage :one
INSERT INTO scheduled_messages (
    id, 
    creator_id, 
    guild_id, 
    channel_id, 
    message_id, 
    thread_name, 
    saved_message_id, 
    name, 
    description, 
    cron_expression, 
    cron_timezone, 
    start_at, 
    end_at, 
    next_at, 
    run_times, 
    enabled, 
    created_at, 
    updated_at,
    message_webhook_id,
    cron_interval,
    crosspost
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21
) RETURNING *;

-- name: UpdateScheduledMessage :one
UPDATE scheduled_messages SET 
    channel_id = $3, 
    message_id = $4, 
    thread_name = $5, 
    saved_message_id = $6, 
    name = $7, 
    description = $8, 
    cron_expression = $9, 
    next_at = $10, 
    start_at = $11, 
    end_at = $12, 
    run_times = $13, 
    enabled = $14, 
    updated_at = $15, 
    cron_timezone = $16,
    message_webhook_id = $17,
    cron_interval = $18,
    crosspost = $19,
    last_error = NULL,
    last_error_at = NULL,
    last_crosspost_error = NULL
WHERE id = $1 AND guild_id = $2 RETURNING *;

-- name: RecordScheduledMessageRun :exec
UPDATE scheduled_messages SET
    next_at = sqlc.arg(next_at),
    -- Only ever turns it off, the user may have disabled it while it was sending.
    enabled = enabled AND sqlc.arg(enabled),
    last_sent_at = COALESCE(sqlc.narg(last_sent_at), last_sent_at),
    last_error = sqlc.narg(last_error),
    last_error_at = sqlc.narg(last_error_at),
    last_crosspost_error = sqlc.narg(last_crosspost_error),
    updated_at = sqlc.arg(updated_at)
WHERE id = sqlc.arg(id) AND guild_id = sqlc.arg(guild_id);

-- name: CountScheduledMessages :one
SELECT COUNT(*) FROM scheduled_messages WHERE guild_id = $1;

-- Messages that repeat or are sent on more than one date, leaving out the one being edited.
-- name: CountPeriodicScheduledMessages :one
SELECT COUNT(*) FROM scheduled_messages
WHERE guild_id = sqlc.arg(guild_id) AND id != sqlc.arg(exclude_id)
  AND (run_times IS NULL OR cardinality(run_times) > 1);
