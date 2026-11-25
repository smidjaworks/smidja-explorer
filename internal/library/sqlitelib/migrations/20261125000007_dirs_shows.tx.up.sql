-- The kind filter the owner picked in a folder (ADR 0020): 'media', 'image',
-- 'video' or 'other'; empty for every kind. The folder shows it again when
-- it is opened again.
ALTER TABLE dirs ADD COLUMN shows TEXT NOT NULL DEFAULT '';
