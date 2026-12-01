-- name: DeleteAuditLogEntriesBefore :execrows
-- Deletes by row location, which plans the same however large the table is.
DELETE FROM audit_log WHERE ctid = ANY(ARRAY(
    SELECT old.ctid FROM audit_log AS old WHERE old.created_at < sqlc.arg(before) LIMIT sqlc.arg(max_rows)
));
