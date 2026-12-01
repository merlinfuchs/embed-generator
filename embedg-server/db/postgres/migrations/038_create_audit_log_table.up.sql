-- What dashboard users did in a guild, and what the bot did for them. Entries are kept 30 days,
-- the longest any plan shows, and never hold message content.
CREATE TABLE IF NOT EXISTS audit_log (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    guild_id BIGINT NOT NULL,
    -- Who did it. For scheduled messages that's who created the schedule.
    user_id BIGINT NOT NULL,
    -- What the entry is about, like 'saved_message', and what happened to it, like 'created'.
    entity TEXT NOT NULL,
    action TEXT NOT NULL,
    -- The ID of the entity, null for things a guild only has one of, like its custom bot.
    target_id TEXT,
    channel_id BIGINT,
    message_id BIGINT,
    webhook_id BIGINT,
    -- Details for showing the entry, like the saved message's name.
    data JSONB NOT NULL,
    created_at TIMESTAMP NOT NULL
);

-- For the cleanup. Rows arrive in created_at order, so inserts only touch the newest pages. BRIN
-- would be cheaper still, but its ranges only widen as deleted rows' pages get reused. The indexes
-- for reading by guild and by message come with what reads them.
CREATE INDEX IF NOT EXISTS audit_log_created_at_idx ON audit_log (created_at);
