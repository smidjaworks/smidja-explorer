-- The sent list is kept 90 days (ADR 0028): the clean-up removes the
-- older rows, and the Privacy section counts the files sent since then,
-- both by the time of the row.
CREATE INDEX sent_log_at ON sent_log (at);
