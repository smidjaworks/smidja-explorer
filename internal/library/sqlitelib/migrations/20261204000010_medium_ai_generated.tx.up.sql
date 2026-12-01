-- The medium AI-generated (ADR 0013), with a description that serves as
-- its phrase for the classifier (ADR 0047 §8), where the library has no
-- medium of that name yet. A tag like the other seeded media: the owner
-- renames, describes or deletes it, and a deleted one is not put back, as
-- this runs once. It is due for the classifier at once, which scores
-- every medium again, as they compete.
INSERT INTO tags (type, name, name_key, description)
SELECT 'medium', 'AI-generated', tag_fold('AI-generated'), 'an AI-generated image'
WHERE NOT EXISTS (SELECT 1 FROM tags AS t WHERE t.type = 'medium' AND t.name_key = tag_fold('AI-generated'));

--bun:split
INSERT INTO classifier_due (tag_id, seq)
SELECT t.id, (SELECT COALESCE(MAX(seq), 0) FROM classifier_due) + 1
FROM tags AS t WHERE t.type = 'medium' AND t.name_key = tag_fold('AI-generated') AND t.description <> ''
    AND NOT EXISTS (SELECT 1 FROM classifier_due AS d WHERE d.tag_id = t.id);
