package sqlitelib

import "testing"

// sourcesKept is the migration of the sources and origins given to a file
// (ADR 0043).
const sourcesKept = "20261231000250"

// Of the sources stored before, only what the file's own read can have
// linked is taken as the read's: the first never fetched, of the site it settled
// on. File 1 was read, then given two more by an import; 2 was read with no site and has
// an import's; 3 was reset to be read again (a removed copy's); 4 was never read.
func TestSourcesKeptMigrateUpAndDown(t *testing.T) {
	t.Parallel()
	migratesUpAndDown(t, columnMigration{
		version: sourcesKept,
		row: `INSERT INTO dirs (id, name, path, path_key, visited_at) VALUES (1, 'a', 'C:\a', 'c:\a', 1);
			INSERT INTO files (id, dir_id, name, name_key, ext, kind, size, created_at, modified_at) VALUES
				(1, 1, 'a.png', 'a.png', 'png', 'image', 1, 1, 1), (2, 1, 'b.png', 'b.png', 'png', 'image', 1, 1, 1),
				(3, 1, 'c.png', 'c.png', 'png', 'image', 1, 1, 1), (4, 1, 'd.png', 'd.png', 'png', 'image', 1, 1, 1);
			INSERT INTO sources (id, site, post_url) VALUES (1, 'pixiv', 'https://p/1'), (2, 'pixiv', 'https://p/2'), (3, 'x', 'https://x/3');
			INSERT INTO file_sources (file_id, source_id) VALUES (1, 1), (1, 2), (1, 3), (2, 1), (3, 1), (4, 1);
			INSERT INTO source_reads (file_id, site, confidence, version, read_at) VALUES (1, 'pixiv', 1, 'v', 1), (2, '', 0, 'v', 1), (3, 'pixiv', 1, '', 1);
			INSERT INTO origins (file_id, zone, host_url, referrer_url) VALUES (1, 3, 'h', ''), (2, 3, 'h', ''), (3, 3, 'h', '');
			INSERT INTO evidence (file_id, producer, kind, payload, created_at) VALUES (1, 'origin', 'source', '{}', 1), (3, 'origin', 'source', '{}', 1);`,
		after: "SELECT v FROM (SELECT 1 AS o, seq, file_id || '-' || source_id || '|' || kept AS v FROM file_sources " +
			"UNION ALL SELECT 2, file_id, 'origin ' || file_id || '|' || kept FROM origins) ORDER BY o, seq",
		want:   "1-1|0;1-2|1;1-3|1;2-1|1;3-1|1;4-1|1;origin 1|0;origin 2|1;origin 3|1",
		before: "SELECT count(*) || ' links' FROM file_sources UNION ALL SELECT count(*) || ' origins' FROM origins",
		was:    "6 links;3 origins",
	})
}
