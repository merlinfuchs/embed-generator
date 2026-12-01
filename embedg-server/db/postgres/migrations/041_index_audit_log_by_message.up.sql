-- For looking up who sent or edited a message. Most entries aren't about a message. Built
-- concurrently so audit log writes don't wait for it.
CREATE INDEX CONCURRENTLY IF NOT EXISTS audit_log_message_id_idx ON audit_log (message_id) WHERE message_id IS NOT NULL;
