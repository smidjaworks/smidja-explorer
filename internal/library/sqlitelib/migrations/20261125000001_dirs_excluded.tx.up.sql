-- Why a folder inside a library folder is left out of the library (ADR
-- 0025): 'setting' (chosen in the settings), 'pattern' (its name matches an
-- excluded name) or 'ignore' (it holds a .ignore file); empty when it is not.
-- The listing of its parent sets it. A folder with a mark, and everything
-- below it, is outside the library.
ALTER TABLE dirs ADD COLUMN excluded TEXT NOT NULL DEFAULT '';
