-- Undoes the faces, and the faces' vectors with them: their numbers name
-- rows of the table faces.

DELETE FROM vectors WHERE view_kind = 'face';

--bun:split
DROP TABLE IF EXISTS faces_seen;

--bun:split
DROP TABLE IF EXISTS faces;
