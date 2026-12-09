CREATE TABLE IF NOT EXISTS event_triggers (
    id TEXT PRIMARY KEY,
    -- Who saved it last. The actions of the message run with their permissions.
    creator_id TEXT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    guild_id TEXT NOT NULL,
    -- What it listens for, MEMBER_JOIN or MEMBER_LEAVE.
    event TEXT NOT NULL,
    channel_id TEXT NOT NULL,
    saved_message_id TEXT NOT NULL,
    name TEXT NOT NULL,
    enabled BOOLEAN NOT NULL,
    last_triggered_at TIMESTAMP,
    last_error TEXT,
    last_error_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS event_triggers_guild_id_idx ON event_triggers (guild_id);
