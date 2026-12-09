DROP INDEX IF EXISTS entitlements_consumed_guild_id_idx;
DROP INDEX IF EXISTS entitlements_guild_id_idx;
ALTER TABLE custom_bots DROP COLUMN IF EXISTS plan_lapsed_at;
ALTER TABLE custom_bots DROP COLUMN IF EXISTS plan_paused;
DROP TABLE IF EXISTS bot_profiles;
