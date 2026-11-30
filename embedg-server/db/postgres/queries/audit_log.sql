-- name: DeleteAuditLogEntriesBefore :execrows
DELETE FROM audit_log WHERE id IN (
    SELECT old.id FROM audit_log AS old WHERE old.created_at < sqlc.arg(before) LIMIT sqlc.arg(max_rows)
);
