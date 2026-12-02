-- Every webhook the bot has seen in a guild, from WEBHOOKS_UPDATE and from listing a channel's
-- webhooks to send. Rows outlive the webhook so who created it can still be looked up, and are
-- deleted a year after the webhook was. Tokens are never stored.
CREATE TABLE IF NOT EXISTS guild_webhooks (
    id BIGINT PRIMARY KEY,
    guild_id BIGINT NOT NULL,
    channel_id BIGINT NOT NULL,
    -- Discord's webhook type: 1 incoming, 2 channel follower, 3 application
    type SMALLINT NOT NULL,
    name TEXT NOT NULL,
    avatar TEXT,
    application_id BIGINT,
    -- The user who created the webhook. Discord doesn't say for application webhooks.
    creator_id BIGINT,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    deleted_at TIMESTAMP
);

CREATE INDEX IF NOT EXISTS guild_webhooks_guild_id_idx ON guild_webhooks (guild_id);
CREATE INDEX IF NOT EXISTS guild_webhooks_channel_id_idx ON guild_webhooks (channel_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS guild_webhooks_deleted_at_idx ON guild_webhooks (deleted_at) WHERE deleted_at IS NOT NULL;
