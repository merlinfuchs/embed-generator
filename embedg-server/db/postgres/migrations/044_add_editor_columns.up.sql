-- What the last editor of a saved message's actions may do with them, and who last saved a scheduled
-- message. NULL for rows from before, whose actions get no permissions until they're saved again.
ALTER TABLE saved_messages ADD COLUMN editor_permissions JSONB;
ALTER TABLE scheduled_messages ADD COLUMN editor_id TEXT;
