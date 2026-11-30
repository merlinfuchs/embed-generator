-- What dashboard users did in a guild, and what the bot did for them. Entries are kept 30 days,
-- the longest any plan shows, and never hold message content.
CREATE TABLE IF NOT EXISTS audit_log (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    guild_id BIGINT NOT NULL,
    -- Who did it. For scheduled messages that's who created the schedule.
    user_id BIGINT,
    action TEXT NOT NULL,
    -- The saved message, scheduled message, form, or custom command the entry is about.
    target_id TEXT,
    channel_id BIGINT,
    message_id BIGINT,
    webhook_id BIGINT,
    -- Details for showing the entry, like the saved message's name.
    data JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS audit_log_guild_id_created_at_idx ON audit_log (guild_id, created_at DESC);
CREATE INDEX IF NOT EXISTS audit_log_message_id_idx ON audit_log (message_id) WHERE message_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS audit_log_created_at_idx ON audit_log (created_at);
