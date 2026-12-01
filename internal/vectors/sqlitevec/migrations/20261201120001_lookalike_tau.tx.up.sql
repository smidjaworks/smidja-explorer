-- The τ a look-alike group was made at (ADR 0047 §7): the owner's τ, or
-- higher when the group was split from a larger set, on every row of the
-- group, so its files can say why they are in it. Groups made before have
-- 0 until they are made again, which the job does at the next start.
ALTER TABLE lookalike_groups ADD COLUMN tau REAL NOT NULL DEFAULT 0;
