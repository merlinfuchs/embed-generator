-- name: MarkMissingChannelWebhooksDeleted :exec
-- Marks the channel's webhooks that weren't in the list as deleted. now is when the list was
-- fetched, so webhooks created after that aren't missing from it.
UPDATE guild_webhooks SET deleted_at = sqlc.arg(now), updated_at = sqlc.arg(now)
WHERE channel_id = sqlc.arg(channel_id)
  AND deleted_at IS NULL
  AND created_at < sqlc.arg(now)
  AND NOT (id = ANY(sqlc.arg(keep_ids)::bigint[]));

-- name: MarkMissingGuildWebhooksDeleted :exec
-- Like MarkMissingChannelWebhooksDeleted for a whole guild's list.
UPDATE guild_webhooks SET deleted_at = sqlc.arg(now), updated_at = sqlc.arg(now)
WHERE guild_id = sqlc.arg(guild_id)
  AND deleted_at IS NULL
  AND created_at < sqlc.arg(now)
  AND NOT (id = ANY(sqlc.arg(keep_ids)::bigint[]));

-- name: DeleteGuildWebhooksDeletedBefore :execrows
DELETE FROM guild_webhooks WHERE deleted_at < $1;

-- name: DeleteGuildWebhooksOfGuildsLeftBefore :execrows
-- Catches guilds the bot left while it was offline, which never got a GUILD_DELETE.
DELETE FROM guild_webhooks USING guilds
WHERE guilds.id = guild_webhooks.guild_id AND guilds.left_at < $1;

-- name: ListGuildWebhooks :many
-- A guild's incoming and channel follower webhooks, newest first. Deleted ones are kept a year.
SELECT * FROM guild_webhooks
WHERE guild_id = sqlc.arg(guild_id) AND type IN (1, 2)
  AND (sqlc.arg(include_deleted)::bool OR deleted_at IS NULL)
ORDER BY created_at DESC;

-- name: GetGuildWebhook :one
SELECT * FROM guild_webhooks WHERE id = sqlc.arg(id) AND guild_id = sqlc.arg(guild_id);
