-- Undoes the labelled pairs of sequences.

DROP TRIGGER IF EXISTS undo_sequence_labels_gone;

--bun:split
DROP TRIGGER IF EXISTS undo_sequence_labels_new;

--bun:split
DROP TABLE IF EXISTS sequence_labels;
