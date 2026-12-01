-- For reading a guild's log newest first.
CREATE INDEX IF NOT EXISTS audit_log_guild_id_created_at_idx ON audit_log (guild_id, created_at DESC);
