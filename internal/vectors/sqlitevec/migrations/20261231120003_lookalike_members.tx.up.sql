-- A look-alike group's members in order (ADR 0047 §7), read from the index
-- alone: lookalike_groups_group gains file_id. With (model_id, group_id)
-- only, SQLite read a group's members through the key (model_id, file_id),
-- every grouped file of the model, to give them in the order of their ID.
DROP INDEX lookalike_groups_group;

--bun:split
CREATE INDEX lookalike_groups_group ON lookalike_groups (model_id, group_id, file_id);
