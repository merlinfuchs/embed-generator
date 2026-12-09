-- name: UpsertBotProfile :one
INSERT INTO bot_profiles (guild_id, nick, avatar_hash, banner_hash, bio, updated_by, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7)
ON CONFLICT (guild_id) DO UPDATE SET nick = $2, avatar_hash = $3, banner_hash = $4, bio = $5, updated_by = $6, updated_at = $7, plan_lapsed_at = NULL
RETURNING *;

-- name: SetBotProfilePlanLapsedAt :exec
UPDATE bot_profiles SET plan_lapsed_at = $2 WHERE guild_id = $1;

-- name: GetBotProfile :one
SELECT * FROM bot_profiles WHERE guild_id = $1;

-- name: GetBotProfiles :many
SELECT * FROM bot_profiles;

-- name: DeleteBotProfile :exec
DELETE FROM bot_profiles WHERE guild_id = $1;
