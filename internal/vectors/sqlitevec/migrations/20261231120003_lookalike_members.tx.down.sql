-- Undoes file_id in lookalike_groups_group.
DROP INDEX lookalike_groups_group;

--bun:split
CREATE INDEX lookalike_groups_group ON lookalike_groups (model_id, group_id);
