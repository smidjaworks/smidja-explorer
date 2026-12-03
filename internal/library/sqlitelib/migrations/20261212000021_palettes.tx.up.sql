-- The colour palette of each image (ADR 0057): made in Go from its
-- thumbnail, with the version of the extraction, so a better one makes
-- the palettes again. A file with no colour (a transparent image, a
-- thumbnail that could not be read) has its row and no colours.
CREATE TABLE palettes (
    file_id INTEGER PRIMARY KEY REFERENCES files (id) ON DELETE CASCADE,
    version INTEGER NOT NULL
) STRICT;

--bun:split
-- Its colours, the largest share first (rank 0): OKLab and the share of
-- the image in thousandths, and the cell of OKLab the colour is in
-- (internal/palette.Cell), so a colour searched for reads only the cells
-- near it.
CREATE TABLE palette_colours (
    file_id INTEGER NOT NULL REFERENCES palettes (file_id) ON DELETE CASCADE,
    rank    INTEGER NOT NULL,
    l       INTEGER NOT NULL,
    a       INTEGER NOT NULL,
    b       INTEGER NOT NULL,
    share   INTEGER NOT NULL,
    cell    INTEGER NOT NULL,
    PRIMARY KEY (file_id, rank)
) STRICT, WITHOUT ROWID;

--bun:split
-- A color: term reads the cells near its colour through this index
-- alone: the share and the colour are tested in it, and it gives the file.
CREATE INDEX palette_colours_cell ON palette_colours (cell, share, l, a, b, file_id);
