DROP INDEX identity_choices_candidate;

--bun:split
DROP TABLE identity_choices;

--bun:split
ALTER TABLE files DROP COLUMN fresh;
