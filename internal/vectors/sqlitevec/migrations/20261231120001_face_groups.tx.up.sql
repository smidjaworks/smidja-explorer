-- The groups of the faces no one is named for (ADR 0070 §5). Like the
-- look-alike groups they are made again from the vectors and the owner's
-- answers, and tied to the recogniser whose vectors they were made of;
-- model_id is its ID. A face is its picture's file_id and its number, idx,
-- the view_index of its vector. Only vectors.db fills these tables.
--
-- face_neighbours: a face's nearest among the others, nearest first, each
-- as its picture's file ID (int64), its number (uint16) and the
-- similarity (a half), little endian: 12 bytes.
-- face_groups: a face's place in a group. A group is named by its
-- representative, one of its members (group_file, group_idx); alike is
-- the group's, on each of its rows.

CREATE TABLE face_neighbours (
    model_id TEXT    NOT NULL,
    file_id  INTEGER NOT NULL,
    idx      INTEGER NOT NULL,
    list     BLOB    NOT NULL,
    PRIMARY KEY (model_id, file_id, idx)
) STRICT;

--bun:split
CREATE INDEX face_neighbours_file ON face_neighbours (file_id);

--bun:split
CREATE TABLE face_groups (
    model_id   TEXT    NOT NULL,
    file_id    INTEGER NOT NULL,
    idx        INTEGER NOT NULL,
    group_file INTEGER NOT NULL,
    group_idx  INTEGER NOT NULL,
    alike      REAL    NOT NULL,
    PRIMARY KEY (model_id, file_id, idx)
) STRICT;

--bun:split
CREATE INDEX face_groups_file ON face_groups (file_id);

--bun:split
CREATE INDEX face_groups_group ON face_groups (group_file);
