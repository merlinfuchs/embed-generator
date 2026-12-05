-- name: InsertSavedMessage :one
INSERT INTO saved_messages (id, creator_id, guild_id, updated_at, name, description, data, editor_permissions) VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING *;

-- name: UpdateSavedMessageForCreator :one
UPDATE saved_messages SET updated_at = $3, name = $4, description = $5, data = COALESCE(sqlc.narg(data), data), editor_permissions = CASE WHEN @replace_editor::boolean THEN sqlc.narg(editor_permissions)::jsonb ELSE editor_permissions END WHERE id = $1 AND creator_id = $2 AND guild_id IS NULL RETURNING *;

-- name: UpdateSavedMessageForGuild :one
UPDATE saved_messages SET updated_at = $3, name = $4, description = $5, data = COALESCE(sqlc.narg(data), data), editor_permissions = CASE WHEN @replace_editor::boolean THEN sqlc.narg(editor_permissions)::jsonb ELSE editor_permissions END WHERE id = $1 AND guild_id = $2 RETURNING *;

-- name: DeleteSavedMessageForCreator :exec
DELETE FROM saved_messages WHERE id = $1 AND creator_id = $2;

-- name: DeleteSavedMessageForGuild :one
DELETE FROM saved_messages WHERE id = $1 AND guild_id = $2 RETURNING *;

-- name: GetSavedMessagesForCreator :many
SELECT * FROM saved_messages WHERE creator_id = $1 AND guild_id IS NULL ORDER BY updated_at DESC;

-- name: GetSavedMessagesForGuild :many
SELECT * FROM saved_messages WHERE guild_id = $1 ORDER BY updated_at DESC;

-- name: GetSavedMessageNamesForGuild :many
SELECT id, name FROM saved_messages WHERE guild_id = @guild_id ORDER BY updated_at DESC LIMIT @max_count;

-- name: GetSavedMessageForGuild :one
SELECT * FROM saved_messages WHERE guild_id = $1 AND id = $2;

-- name: CountSavedMessagesForCreator :one
SELECT COUNT(*) FROM saved_messages WHERE creator_id = $1 AND guild_id IS NULL;

-- name: CountSavedMessagesForGuild :one
SELECT COUNT(*) FROM saved_messages WHERE guild_id = $1;
