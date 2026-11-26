-- The keys stay folded with NFKC: the earlier form cannot be made again,
-- and the earlier app reads them as they are.
DROP INDEX review_items_group;

--bun:split
ALTER TABLE review_items DROP COLUMN score;

--bun:split
ALTER TABLE review_items DROP COLUMN key;

--bun:split
DROP TABLE ignored_names;

--bun:split
DROP TABLE merge_due;
