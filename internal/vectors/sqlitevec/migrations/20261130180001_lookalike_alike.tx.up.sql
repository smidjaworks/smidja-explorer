-- How alike a look-alike group is (ADR 0047 §7): its files' mean cosine
-- similarity to its medoid, on every row of the group, so the list can
-- show it and put the most alike first. Groups made before have 0 until
-- they are made again, which the job does at the next start.
ALTER TABLE lookalike_groups ADD COLUMN alike REAL NOT NULL DEFAULT 0;
