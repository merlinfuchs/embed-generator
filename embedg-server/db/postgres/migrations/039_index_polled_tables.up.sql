-- Every instance polls for due scheduled messages every 10 seconds, only enabled ones can be due.
CREATE INDEX IF NOT EXISTS scheduled_messages_next_at_idx ON scheduled_messages (next_at) WHERE enabled;

-- For the cleanup of expired shared messages.
CREATE INDEX IF NOT EXISTS shared_messages_expires_at_idx ON shared_messages (expires_at);
