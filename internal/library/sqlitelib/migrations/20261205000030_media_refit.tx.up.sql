-- The media are fitted among each other (ADR 0047 §8): a medium the owner
-- taught has its phrase adjusted by its examples and calibrated in the
-- media's softmax, and every medium's share comes from one softmax over
-- all of them. A library fitted before has its taught media's rules
-- calibrated alone and its stored medium scores mixed, so every medium is
-- due for the classifier once, which fits them again and scores them all.
INSERT INTO classifier_due (tag_id, seq)
SELECT t.id, (SELECT COALESCE(MAX(seq), 0) FROM classifier_due) + ROW_NUMBER() OVER (ORDER BY t.id)
FROM tags AS t WHERE t.type = 'medium'
    AND NOT EXISTS (SELECT 1 FROM classifier_due AS d WHERE d.tag_id = t.id);
