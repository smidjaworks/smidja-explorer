-- Which links to sources and which recorded origins a file was given (by an
-- import, or by a removed copy folded into it), not by the read of its own
-- sources: a read replaces only its own (ADR 0043).
ALTER TABLE file_sources ADD COLUMN kept INTEGER NOT NULL DEFAULT 0 CHECK (kept IN (0, 1));

--bun:split

ALTER TABLE origins ADD COLUMN kept INTEGER NOT NULL DEFAULT 0 CHECK (kept IN (0, 1));

--bun:split

-- A read links one source at most, of the site it settled on, and starts
-- from none, so its link is the first of that site. Any other link was
-- given, and so may be every link of a file not read, or to be read again.
UPDATE file_sources SET kept = 1 WHERE NOT EXISTS (
    SELECT 1 FROM source_reads AS r JOIN sources AS s ON s.id = file_sources.source_id
    WHERE r.file_id = file_sources.file_id AND r.version <> '' AND r.site <> '' AND s.site = r.site
    AND NOT EXISTS (
        SELECT 1 FROM file_sources AS e JOIN sources AS es ON es.id = e.source_id
        WHERE e.file_id = file_sources.file_id AND e.seq < file_sources.seq AND es.site = r.site AND es.fetched_at = 0
    )
);

--bun:split

-- A read that found an origin wrote evidence of it.
UPDATE origins SET kept = 1 WHERE NOT EXISTS (
    SELECT 1 FROM source_reads AS r WHERE r.file_id = origins.file_id AND r.version <> ''
) OR NOT EXISTS (
    SELECT 1 FROM evidence AS e WHERE e.file_id = origins.file_id AND e.producer = 'origin'
);
