-- A failed job the owner set aside (the Queue's "Don't try these again",
-- UX review I2): still failed, so a file's state says so, but no longer
-- counted as failed nor listed with the failures, so the pill can go back
-- to normal. Putting a job back (Ensure with retryFailed, a stand-in
-- adapter's retry, or the owner's Try again) clears it.
ALTER TABLE jobs ADD COLUMN aside INTEGER NOT NULL DEFAULT 0 CHECK (aside IN (0, 1));
