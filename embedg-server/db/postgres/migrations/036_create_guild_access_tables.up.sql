-- A guild without a row here has never saved its access settings and gets the default grant
-- (Manage Webhooks, full access). With a row, the grants below are all there is, even none.
CREATE TABLE IF NOT EXISTS guild_access_policies (
    guild_id BIGINT PRIMARY KEY,
    updated_by BIGINT NOT NULL,
    updated_at TIMESTAMP NOT NULL
);

CREATE TABLE IF NOT EXISTS guild_access_grants (
    guild_id BIGINT NOT NULL REFERENCES guild_access_policies (guild_id) ON DELETE CASCADE,
    -- 'permission', 'role' or 'user'
    type TEXT NOT NULL,
    -- The permission bit for permission grants, otherwise the role or user id.
    target_id BIGINT NOT NULL,
    capabilities BIGINT NOT NULL,
    created_by BIGINT NOT NULL,
    created_at TIMESTAMP NOT NULL,
    PRIMARY KEY (guild_id, type, target_id)
);
