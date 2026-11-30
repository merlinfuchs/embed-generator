-- name: MarkMissingChannelWebhooksDeleted :exec
-- Marks the channel's webhooks that weren't in the latest list as deleted.
UPDATE guild_webhooks SET deleted_at = sqlc.arg(now), updated_at = sqlc.arg(now)
WHERE channel_id = sqlc.arg(channel_id)
  AND deleted_at IS NULL
  AND NOT (id = ANY(sqlc.arg(keep_ids)::bigint[]));

-- name: MarkMissingGuildWebhooksDeleted :exec
-- Marks the guild's webhooks that weren't in the latest list as deleted.
UPDATE guild_webhooks SET deleted_at = sqlc.arg(now), updated_at = sqlc.arg(now)
WHERE guild_id = sqlc.arg(guild_id)
  AND deleted_at IS NULL
  AND NOT (id = ANY(sqlc.arg(keep_ids)::bigint[]));

-- name: MarkChannelGuildWebhooksDeleted :exec
UPDATE guild_webhooks SET deleted_at = $2, updated_at = $2
WHERE channel_id = $1 AND deleted_at IS NULL;

-- name: DeleteGuildWebhooksDeletedBefore :execrows
DELETE FROM guild_webhooks WHERE deleted_at < $1;
