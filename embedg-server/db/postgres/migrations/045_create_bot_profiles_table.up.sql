-- The main bot's profile in a server, which replaces its name and pictures there. Only servers that
-- changed it have a row, so the plan check doesn't have to look at every server.
CREATE TABLE IF NOT EXISTS bot_profiles (
    guild_id TEXT PRIMARY KEY,
    -- Empty fields keep the bot's own name, avatar, banner and bio.
    nick TEXT,
    avatar_hash TEXT,
    banner_hash TEXT,
    bio TEXT,
    updated_by TEXT NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    -- When the plan check first found the server without the plan. The profile is reset once this
    -- is longer ago than the grace period.
    plan_lapsed_at TIMESTAMP
);

-- Set while the server's plan doesn't include a custom bot. The bot stays configured, so it comes
-- back by itself when the plan does.
ALTER TABLE custom_bots ADD COLUMN IF NOT EXISTS plan_paused BOOLEAN NOT NULL DEFAULT false;
-- When the plan check first found the server without the plan. The bot is paused once this is
-- longer ago than the grace period.
ALTER TABLE custom_bots ADD COLUMN IF NOT EXISTS plan_lapsed_at TIMESTAMP;

-- Every plan lookup filters entitlements by server, and the sweeps above do one per server.
CREATE INDEX IF NOT EXISTS entitlements_guild_id_idx ON entitlements (guild_id);
CREATE INDEX IF NOT EXISTS entitlements_consumed_guild_id_idx ON entitlements (consumed_guild_id);
