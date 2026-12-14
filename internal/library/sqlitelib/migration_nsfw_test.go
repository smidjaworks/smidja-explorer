package sqlitelib

import (
	"testing"

	"reflib/internal/testkit"
)

// nsfwMarks is the migration of the marks NSFW (ADR 0079).
const nsfwMarks = "20261231000150"

// A tag nsfw from before becomes the app's, of kind meta, with its files;
// one of another kind with the name stays and marks its files too; the word
// is no other tag's alias. The down script keeps the tag and its files.
func TestNsfwMarksMigrateUpAndDown(t *testing.T) {
	t.Parallel()
	const files = "SELECT a.file_id || '|' || t.name || '|' || t.type || '|' || a.state FROM file_tags AS a JOIN tags AS t ON t.id = a.tag_id ORDER BY a.file_id, t.id"
	migratesUpAndDown(t, columnMigration{
		version: nsfwMarks,
		row: `INSERT INTO dirs (id, name, path, path_key, visited_at) VALUES (1, 'a', 'C:\a', 'c:\a', 1);
			INSERT INTO files (id, dir_id, name, name_key, ext, kind, size, created_at, modified_at) VALUES
				(1, 1, 'a.png', 'a.png', 'png', 'image', 1, 1, 1), (2, 1, 'b.png', 'b.png', 'png', 'image', 1, 1, 1);
			INSERT INTO tags (id, type, name, name_key) VALUES (20, 'general', 'nsfw', 'nsfw'), (21, 'subject', 'Nsfw', 'nsfw'), (22, 'general', 'adult', 'adult');
			INSERT INTO aliases (text, tag_id, origin, site, checked_at) VALUES ('nsfw', 22, '', '', 0);
			INSERT INTO file_tags (file_id, tag_id, state, confidence, producers, updated_at) VALUES
				(1, 20, 'confirmed', 1, '["manual"]', 1), (2, 21, 'confirmed', 1, '["manual"]', 1);
			INSERT INTO undo_steps (id, action, state, created_at) VALUES (1, 'tag.create', 'done', 1), (2, 'tag.create', 'done', 1);
			INSERT INTO undo_rows (step_id, tbl, key, after) VALUES (1, 'tags', '{"id":20}', '{}'), (2, 'tags', '{"id":22}', '{}');`,
		after: "SELECT v FROM (SELECT 1 AS o, id || '|' || type || '|' || name || '|' || builtin AS v FROM tags WHERE id >= 20 AND name_key = 'nsfw' " +
			"UNION ALL SELECT 2, 'aliases ' || COUNT(*) FROM aliases UNION ALL SELECT 3, 'steps ' || group_concat(id) FROM undo_steps " +
			"UNION ALL SELECT 4, 'file ' || file_id FROM file_tags WHERE tag_id = 20 UNION ALL SELECT 5, 'marked ' || SUM(nsfw) FROM dirs) ORDER BY o, v",
		want:   "20|meta|NSFW|nsfw;21|subject|Nsfw|;aliases 0;steps 2;file 1;file 2;marked 0",
		before: files,
		was:    "1|NSFW|meta|confirmed;2|NSFW|meta|confirmed;2|Nsfw|subject|confirmed",
	})
}

// With no such tag before, the app makes one.
func TestNsfwTagIsMadeWhenThereIsNone(t *testing.T) {
	t.Parallel()
	l := open(t)
	id, err := l.NsfwTag(ctx)
	testkit.Must(t, err)
	if tag := l.mustTag(t, int64(id)); tag.Type != "meta" || tag.Name != "NSFW" || tag.Builtin != "nsfw" {
		t.Errorf("the tag is %+v", tag)
	}
}

// mustTag reads one tag's row.
func (l *Library) mustTag(t *testing.T, id int64) tagRow {
	t.Helper()
	var row tagRow
	testkit.Must(t, l.db.NewSelect().Model(&row).Where("id = ?", id).Scan(ctx))
	return row
}
