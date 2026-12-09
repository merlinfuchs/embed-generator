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
    updated_at TIMESTAMP NOT NULL
);

-- Set while the server's plan doesn't include a custom bot. The bot stays configured, so it comes
-- back by itself when the plan does.
ALTER TABLE custom_bots ADD COLUMN IF NOT EXISTS plan_paused BOOLEAN NOT NULL DEFAULT false;
