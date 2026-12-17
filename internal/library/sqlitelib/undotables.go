package sqlitelib

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/uptrace/bun"
	"github.com/uptrace/bun/schema"

	c "reflib/internal/contracts"
)

// The tables the undo log tracks (ADR 0046 §3). The triggers undo_* of the
// schema write their
// rows as JSON objects of these columns, in this order; undo reads a row
// the same way, so a row as the step left it is the same text.

// undoTable is one tracked table: the columns that make a row's key, the
// columns logged, and those of them that name a file. A partial table logs
// some columns of a row that a step never adds or removes (a file's note).
// soft says a row is the merge's own (a suggestion): a step may overwrite
// one the merge wrote since.
type undoTable struct {
	name    string
	keys    []string
	cols    []string
	files   []string
	partial bool
	soft    func(row map[string]any) bool
}

// suggested is a row of file_tags the merge owns.
func suggested(row map[string]any) bool { return row == nil || row["state"] == string(c.TagSuggested) }

var undoTables = map[string]undoTable{}

// faceTables are the tables of the owner's answers for faces (ADR 0065,
// 0070).
var faceTables = []undoTable{
	{
		name: "tag_faces", keys: []string{"id", "file_id"}, files: []string{"file_id"},
		cols: []string{"id", "file_id", "tag_id", "x", "y", "w", "h", "answer"},
	},
	{
		name: "face_apart", keys: []string{"id", "file_a", "file_b"}, files: []string{"file_a", "file_b"},
		cols: []string{"id", "file_a", "xa", "ya", "wa", "ha", "file_b", "xb", "yb", "wb", "hb"},
	},
	{name: "face_hidden", keys: []string{"id", "file_id"}, files: []string{"file_id"}, cols: []string{"id", "file_id", "x", "y", "w", "h"}},
	{
		name: "face_marks", keys: []string{"id", "file_id"}, files: []string{"file_id"},
		cols: []string{"id", "file_id", "kind", "x", "y", "w", "h", "points", "marked_at"},
	},
}

// groupTables are the tables of the file groups (ADR 0083).
var groupTables = []undoTable{
	{
		name: "file_group_parts", keys: []string{"file_id", "lead_id"}, files: []string{"file_id", "lead_id"},
		cols: []string{"file_id", "lead_id", "role", "label", "found_by"},
	},
	{
		name: "file_ungrouped", keys: []string{"lead_id", "file_id"}, files: []string{"lead_id", "file_id"},
		cols: []string{"lead_id", "file_id"},
	},
}

// ownCaptionTable is the owner's own descriptions: the triggers log no
// other row of evidence.
var ownCaptionTable = undoTable{
	name: "evidence", keys: []string{"id", "file_id"}, files: []string{"file_id"},
	cols: []string{
		"id", "file_id", "view_kind", "view_index", "view_time_ms", "producer", "model", "kind", "source_id", "payload", "created_at",
	},
}

func init() {
	for _, t := range []undoTable{
		{
			name: "file_tags", keys: []string{"file_id", "tag_id"}, files: []string{"file_id"}, soft: suggested,
			cols: []string{"file_id", "tag_id", "state", "confidence", "producers", "updated_at"},
		},
		{name: "tags", keys: []string{"id"}, cols: []string{"id", "type", "name", "name_key", "parent_id", "description", "media", "by_face"}},
		{name: "aliases", keys: []string{"text"}, cols: []string{"text", "tag_id", "origin", "site", "checked_at"}},
		{name: "tag_links", keys: []string{"tag_id", "position"}, cols: []string{"tag_id", "position", "url", "title"}},
		{name: "tag_pictures", keys: []string{"tag_id"}, cols: []string{"tag_id", "came_from", "file_id", "path", "x", "y", "w", "h", "turn", "set_at", "cut"}},
		{name: "character_series", keys: []string{"character_id", "series_id"}, cols: []string{"character_id", "series_id"}},
		{name: "ignored_names", keys: []string{"key"}, cols: []string{"key", "ignored", "changed_at"}},
		{
			name: "duplicate_answers", keys: []string{"file_a", "file_b"}, files: []string{"file_a", "file_b"},
			cols: []string{"file_a", "file_b", "answer", "answered_at"},
		},
		{name: "tag_not_duplicates", keys: []string{"tag_a", "tag_b"}, cols: []string{"tag_a", "tag_b", "answered_at"}},
		{name: "collections", keys: []string{"id"}, cols: []string{"id", "name", "name_key", "builtin", "position", "created_at"}},
		{
			name: "collection_files", keys: []string{"collection_id", "file_id"}, files: []string{"file_id"},
			cols: []string{"collection_id", "file_id", "added_at", "position"},
		},
		{
			name: "saved_views", keys: []string{"id"},
			cols: []string{"id", "name", "name_key", "query", "position", "created_at", "dir_id", "path"},
		},
		{name: "files", keys: []string{"id"}, files: []string{"id"}, cols: []string{"note"}, partial: true},
		{name: "dirs", keys: []string{"id"}, cols: []string{"nsfw"}, partial: true},
		{name: "batches", keys: []string{"id"}, cols: []string{"label"}, partial: true},
		{name: "batch_files", keys: []string{"file_id"}, files: []string{"file_id"}, cols: []string{"file_id", "batch_id"}},
		{name: "role_rules", keys: []string{"dir_id", "role"}, cols: []string{"dir_id", "role", "mode"}},
		{
			name: "lookalike_dismissed", keys: []string{"file_id", "anchor_id"}, files: []string{"file_id", "anchor_id"},
			cols: []string{"file_id", "anchor_id"},
		},
		{
			name: "sequences", keys: []string{"id"},
			cols: []string{"id", "uid", "name", "state", "found_by", "created_at", "changed_at", "found_with", "confidence", "maybe"},
		},
		{
			name: "sequence_steps", keys: []string{"file_id"}, files: []string{"file_id"},
			cols: []string{"file_id", "sequence_id", "position", "role", "offered"},
		},
		{
			name: "sequence_not", keys: []string{"file_a", "file_b"}, files: []string{"file_a", "file_b"},
			cols: []string{"file_a", "file_b"},
		},
		{
			name: "sequence_labels", keys: []string{"id", "file_a", "file_b"}, files: []string{"file_a", "file_b"},
			cols: []string{"id", "file_a", "file_b", "same", "source", "missed", "answered_at", "finder", "features"},
		},
	} {
		undoTables[t.name] = t
	}
	for _, t := range append(append(faceTables, groupTables...), ownCaptionTable) {
		undoTables[t.name] = t
	}
}

// jsonOf is the expression of a row's logged columns as the triggers write
// it. The names are this file's, never input.
func (t undoTable) jsonOf() schema.QueryWithArgs {
	parts := make([]string, 0, len(t.cols))
	args := make([]any, 0, 2*len(t.cols))
	for _, col := range t.cols {
		parts = append(parts, "?, ?")
		args = append(args, col, bun.Ident(col))
	}
	return bun.SafeQuery("json_object("+strings.Join(parts, ", ")+")", args...)
}

// keyArgs is the condition on a row's key, for an update or a delete.
func (t undoTable) keyArgs(key string) (string, []any) {
	parts := make([]string, 0, len(t.keys))
	args := make([]any, 0, 3*len(t.keys))
	for _, k := range t.keys {
		parts = append(parts, "? = json_extract(?, ?)")
		args = append(args, bun.Ident(k), key, "$."+k)
	}
	return strings.Join(parts, " AND "), args
}

// settable are the columns an update writes: the logged ones but the key.
func (t undoTable) settable() []string {
	out := []string{}
	for _, col := range t.cols {
		if t.partial || !slices.Contains(t.keys, col) {
			out = append(out, col)
		}
	}
	return out
}

// fileIDs are the files a row's key names.
func (t undoTable) fileIDs(key string) ([]c.FileID, error) {
	if len(t.files) == 0 {
		return nil, nil
	}
	var k map[string]int64
	if err := json.Unmarshal([]byte(key), &k); err != nil {
		return nil, fmt.Errorf("undo: the key %s of %s: %w", key, t.name, err)
	}
	out := make([]c.FileID, 0, len(t.files))
	for _, col := range t.files {
		out = append(out, c.FileID(k[col]))
	}
	return out, nil
}

// isSoft says whether a row, as JSON, is the merge's own.
func (t undoTable) isSoft(row *string) bool {
	if t.soft == nil {
		return false
	}
	if row == nil {
		return t.soft(nil)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(*row), &m); err != nil {
		return false
	}
	return t.soft(m)
}
