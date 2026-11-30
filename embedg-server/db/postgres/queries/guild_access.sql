-- name: GetGuildAccessPolicy :one
SELECT * FROM guild_access_policies WHERE guild_id = $1;

-- name: GetGuildAccessGrants :many
SELECT * FROM guild_access_grants WHERE guild_id = $1 ORDER BY created_at, type, target_id;

-- name: UpsertGuildAccessPolicy :exec
INSERT INTO guild_access_policies (guild_id, updated_by, updated_at) VALUES ($1, $2, $3)
ON CONFLICT (guild_id) DO UPDATE SET updated_by = EXCLUDED.updated_by, updated_at = EXCLUDED.updated_at;

-- name: DeleteGuildAccessGrants :exec
DELETE FROM guild_access_grants WHERE guild_id = $1;

-- name: InsertGuildAccessGrant :exec
INSERT INTO guild_access_grants (guild_id, type, target_id, capabilities, created_by, created_at)
VALUES ($1, $2, $3, $4, $5, $6);
