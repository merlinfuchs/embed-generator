CREATE TABLE IF NOT EXISTS sticky_messages (
    id TEXT PRIMARY KEY,
    -- Who saved it last. The actions of the message run with their permissions.
    creator_id TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    guild_id TEXT NOT NULL,
    channel_id TEXT NOT NULL,
    saved_message_id TEXT NOT NULL,
    name TEXT NOT NULL,
    -- The least time between two posts, so a busy channel isn't flooded.
    cooldown_seconds INTEGER NOT NULL,
    enabled BOOLEAN NOT NULL,
    -- Set when saved, so the message is posted again even if nothing was sent after it.
    repost_pending BOOLEAN NOT NULL,
    -- The posted message, in the channel it was posted in, which an edit may have moved away from.
    message_id TEXT,
    message_channel_id TEXT,
    message_webhook_id TEXT,
    last_posted_at TIMESTAMP,
    last_error TEXT,
    last_error_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
);

-- Two sticky messages in a channel would keep pushing each other up.
CREATE UNIQUE INDEX IF NOT EXISTS sticky_messages_channel_id_idx ON sticky_messages (channel_id);
CREATE INDEX IF NOT EXISTS sticky_messages_guild_id_idx ON sticky_messages (guild_id);
