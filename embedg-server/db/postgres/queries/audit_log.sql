-- name: DeleteAuditLogEntriesBefore :execrows
-- Deletes by row location, which plans the same however large the table is.
DELETE FROM audit_log WHERE ctid = ANY(ARRAY(
    SELECT old.ctid FROM audit_log AS old WHERE old.created_at < sqlc.arg(before) LIMIT sqlc.arg(max_rows)
));

-- name: InsertAuditLogEntry :exec
INSERT INTO audit_log (guild_id, user_id, entity, action, target_id, channel_id, message_id, webhook_id, data, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: ListAuditLogEntries :many
-- A guild's entries newest first, with webhooks created and deleted outside the bot mixed in as
-- entries of their own. Webhooks of the bot's and the guild's custom bot's application are left
-- out, the sends they were made for are in the log already. A webhook's deletion is only known
-- from when the bot noticed, and who deleted it isn't known at all. user_id is 0 where nobody is
-- known. entity '' lists everything.
--
-- Entries sort by (created_at, kind, sort_id), kind 0 for stored entries, 1 for created and 2 for
-- deleted webhooks, so entries with the same time still have an order. A page starts after the
-- cursor, the last entry of the page before. Stored entries have their own limit so a page stops
-- reading the index early.
SELECT * FROM (
    (
        SELECT a.user_id, a.entity, a.action, a.target_id, a.channel_id, a.message_id, a.webhook_id, a.data, a.created_at,
            0::smallint AS kind, a.id AS sort_id
        FROM audit_log AS a
        WHERE a.guild_id = sqlc.arg(guild_id)
          AND a.created_at >= sqlc.arg(since) AND a.created_at <= sqlc.arg(before)
          AND (a.created_at, 0::smallint, a.id) < (sqlc.arg(before), sqlc.arg(before_kind)::smallint, sqlc.arg(before_id)::bigint)
          AND (sqlc.arg(entity)::text = '' OR a.entity = sqlc.arg(entity)::text)
        ORDER BY a.created_at DESC, a.id DESC
        LIMIT sqlc.arg(max_rows)
    )
    UNION ALL
    SELECT e.user_id, 'webhook', e.action, NULL, w.channel_id, NULL, w.id, jsonb_build_object('name', w.name), e.at,
        e.kind, w.id
    FROM guild_webhooks AS w
    CROSS JOIN LATERAL (VALUES
        ('created', w.created_at, COALESCE(w.creator_id, 0), 1::smallint),
        ('deleted', w.deleted_at, 0::bigint, 2::smallint)
    ) AS e (action, at, user_id, kind)
    WHERE w.guild_id = sqlc.arg(guild_id) AND w.type IN (1, 2)
      -- The same applications isEmbedGeneratorApp in command/cmd_who_sent.go checks for.
      AND w.application_id IS DISTINCT FROM sqlc.arg(app_id)::bigint
      AND NOT EXISTS (
          SELECT 1 FROM custom_bots AS cb
          WHERE cb.guild_id = w.guild_id::text AND cb.application_id = w.application_id::text
      )
      AND sqlc.arg(entity)::text IN ('', 'webhook')
      AND e.at >= sqlc.arg(since)
      AND (e.at, e.kind, w.id) < (sqlc.arg(before), sqlc.arg(before_kind)::smallint, sqlc.arg(before_id)::bigint)
) AS entries
ORDER BY entries.created_at DESC, entries.kind DESC, entries.sort_id DESC
LIMIT sqlc.arg(max_rows);

-- name: ListMessageAuditLogEntries :many
-- The latest send and the latest edit of a message, as far back as since. 'sent' sorts after
-- 'edited', so descending puts the send first.
SELECT DISTINCT ON (action) * FROM audit_log
WHERE message_id = sqlc.arg(message_id) AND guild_id = sqlc.arg(guild_id)
  AND entity = 'message' AND created_at >= sqlc.arg(since)
ORDER BY action DESC, created_at DESC;
