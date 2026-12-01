-- name: DeleteAuditLogEntriesBefore :execrows
-- Deletes by row location, which plans the same however large the table is.
DELETE FROM audit_log WHERE ctid = ANY(ARRAY(
    SELECT old.ctid FROM audit_log AS old WHERE old.created_at < sqlc.arg(before) LIMIT sqlc.arg(max_rows)
));

-- name: InsertAuditLogEntry :exec
INSERT INTO audit_log (guild_id, user_id, entity, action, target_id, channel_id, message_id, webhook_id, data, created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);
