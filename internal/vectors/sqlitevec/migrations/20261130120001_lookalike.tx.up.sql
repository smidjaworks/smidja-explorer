-- The storage of look-alike groups (ADR 0047 §7). Like the vectors, all of
-- it is made again from the vectors and is tied to one model; file_id is
-- files.id in library.db, swept by the app as the vectors are.
--
-- cells: the centres of a model's k-means cells, at half precision as the
-- vectors are.
-- neighbours: a file's cell and its nearest files, nearest first, each as
-- its file ID (int64) and the similarity (a half), little endian: 10 bytes.
-- lookalike_groups: a file's place in a group. A group is named by its
-- medoid's file ID, a member of the group, so it needs no table of its own.

CREATE TABLE cells (
    model_id TEXT    NOT NULL,
    cell     INTEGER NOT NULL,
    centre   BLOB    NOT NULL,
    PRIMARY KEY (model_id, cell)
) STRICT;

--bun:split
CREATE TABLE neighbours (
    model_id TEXT    NOT NULL,
    file_id  INTEGER NOT NULL,
    cell     INTEGER NOT NULL,
    list     BLOB    NOT NULL,
    PRIMARY KEY (model_id, file_id)
) STRICT;

--bun:split
CREATE INDEX neighbours_file ON neighbours (file_id);

--bun:split
CREATE TABLE lookalike_groups (
    model_id TEXT    NOT NULL,
    file_id  INTEGER NOT NULL,
    group_id INTEGER NOT NULL,
    PRIMARY KEY (model_id, file_id)
) STRICT;

--bun:split
CREATE INDEX lookalike_groups_group ON lookalike_groups (model_id, group_id);

--bun:split
CREATE INDEX lookalike_groups_file ON lookalike_groups (file_id);
