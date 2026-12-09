-- Queries of the variables migration, see entry/variables. They select what contains {{, the
-- start of every legacy template. They only write a row that is still as it was read, so an edit
-- made while the migration runs isn't overwritten.

-- name: GetSavedMessagesWithLegacyVariables :many
SELECT id, data FROM saved_messages WHERE data::text LIKE '%{{%' ORDER BY id;

-- name: SetSavedMessageData :execrows
UPDATE saved_messages SET data = @data WHERE id = @id AND data = @old_data;

-- All the sets of a message, since a restored message takes the engine of its first set, see
-- actions.VariablesOfActionSets.
-- name: GetMessageActionSetsWithLegacyVariables :many
SELECT id, message_id, actions FROM message_action_sets WHERE message_id IN (
    SELECT message_id FROM message_action_sets WHERE actions::text LIKE '%{{%'
) ORDER BY message_id, id;

-- name: SetMessageActionSetActions :execrows
UPDATE message_action_sets SET actions = @actions WHERE id = @id AND actions = @old_actions;

-- name: GetCustomCommandsWithLegacyVariables :many
SELECT id, actions FROM custom_commands WHERE actions::text LIKE '%{{%' ORDER BY id;

-- name: SetCustomCommandActions :execrows
UPDATE custom_commands SET actions = @actions WHERE id = @id AND actions = @old_actions;

-- name: GetFormsWithLegacyVariables :many
SELECT id, actions FROM forms WHERE actions::text LIKE '%{{%' ORDER BY id;

-- name: SetFormActions :execrows
UPDATE forms SET actions = @actions WHERE id = @id AND actions = @old_actions;
