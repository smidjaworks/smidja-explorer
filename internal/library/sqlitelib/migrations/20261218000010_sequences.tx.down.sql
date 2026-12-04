-- Undoes the sequences.

DROP TRIGGER IF EXISTS undo_sequence_not_gone;

--bun:split
DROP TRIGGER IF EXISTS undo_sequence_not_new;

--bun:split
DROP TRIGGER IF EXISTS undo_sequence_steps_gone;

--bun:split
DROP TRIGGER IF EXISTS undo_sequence_steps_changed;

--bun:split
DROP TRIGGER IF EXISTS undo_sequence_steps_new;

--bun:split
DROP TRIGGER IF EXISTS undo_sequences_gone;

--bun:split
DROP TRIGGER IF EXISTS undo_sequences_changed;

--bun:split
DROP TRIGGER IF EXISTS undo_sequences_new;

--bun:split
DROP TABLE IF EXISTS sequence_not;

--bun:split
DROP TABLE IF EXISTS sequence_steps;

--bun:split
DROP TABLE IF EXISTS sequences;
