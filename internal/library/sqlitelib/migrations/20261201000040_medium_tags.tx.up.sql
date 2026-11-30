-- The medium tags of ADR 0013, each with a description that serves as its
-- phrase for the classifier (ADR 0047 §8), where the library has no medium
-- of that name yet. They are tags like any other: the owner renames,
-- describes or deletes them, and a deleted one is not put back, as this
-- runs once. Each is due for the classifier at once.
INSERT INTO tags (type, name, name_key, description)
SELECT 'medium', column1, tag_fold(column1), column2 FROM (VALUES
    ('photo', 'a photograph'),
    ('illustration', 'a digital illustration or painting'),
    ('sketch', 'a rough pencil or ink sketch'),
    ('3D render', 'a 3D rendered image'),
    ('screenshot', 'a screenshot of a computer screen, an app or a game'),
    ('pixel art', 'pixel art')
) WHERE NOT EXISTS (SELECT 1 FROM tags AS t WHERE t.type = 'medium' AND t.name_key = tag_fold(column1));

--bun:split
INSERT INTO classifier_due (tag_id, seq)
SELECT t.id, (SELECT COALESCE(MAX(seq), 0) FROM classifier_due) + ROW_NUMBER() OVER (ORDER BY t.id)
FROM tags AS t WHERE t.type = 'medium' AND t.description <> ''
    AND NOT EXISTS (SELECT 1 FROM classifier_due AS d WHERE d.tag_id = t.id);
