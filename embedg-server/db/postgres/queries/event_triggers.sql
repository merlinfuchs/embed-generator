-- name: GetEnabledEventTriggerGuildIDs :many
-- The guilds whose custom bot has to listen for members joining and leaving.
SELECT DISTINCT guild_id FROM event_triggers WHERE enabled = true;

-- name: GetEnabledEventTriggersForEvent :many
SELECT * FROM event_triggers WHERE guild_id = $1 AND event = $2 AND enabled = true ORDER BY created_at, id;

-- name: GetEventTriggers :many
SELECT * FROM event_triggers WHERE guild_id = $1 ORDER BY created_at, id;

-- name: GetEventTrigger :one
SELECT * FROM event_triggers WHERE id = $1 AND guild_id = $2;

-- name: DeleteEventTrigger :one
DELETE FROM event_triggers WHERE id = $1 AND guild_id = $2 RETURNING *;

-- name: InsertEventTrigger :one
INSERT INTO event_triggers (
    id,
    creator_id,
    guild_id,
    event,
    channel_id,
    saved_message_id,
    name,
    enabled,
    created_at,
    updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
) RETURNING *;

-- name: UpdateEventTrigger :one
UPDATE event_triggers SET
    creator_id = $3,
    event = $4,
    channel_id = $5,
    saved_message_id = $6,
    name = $7,
    enabled = $8,
    updated_at = $9,
    last_error = NULL,
    last_error_at = NULL
WHERE id = $1 AND guild_id = $2 RETURNING *;

-- name: RecordEventTriggerRun :exec
UPDATE event_triggers SET last_triggered_at = sqlc.arg(last_triggered_at)
WHERE id = sqlc.arg(id) AND guild_id = sqlc.arg(guild_id);

-- Only applies while the trigger is still as it was when it ran, a save in between may have fixed it.
-- name: StopEventTrigger :exec
UPDATE event_triggers SET
    enabled = false,
    last_error = sqlc.arg(last_error),
    last_error_at = sqlc.arg(last_error_at)
WHERE id = sqlc.arg(id) AND guild_id = sqlc.arg(guild_id) AND updated_at = sqlc.arg(updated_at);

-- name: StopEventTriggersForGuilds :exec
-- Stops every enabled trigger of the guilds, when their custom bot can't listen for members.
UPDATE event_triggers SET
    enabled = false,
    last_error = sqlc.arg(last_error),
    last_error_at = sqlc.arg(last_error_at)
WHERE enabled = true AND guild_id = ANY(sqlc.arg(guild_ids)::text[]);
