-- The permissions a member needs to see and use the command. NULL lets everyone use it.
ALTER TABLE custom_commands ADD COLUMN default_member_permissions BIGINT;
