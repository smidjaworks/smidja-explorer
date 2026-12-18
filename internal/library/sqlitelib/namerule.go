package sqlitelib

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
)

// The library records the name rule its keys were made by (ADR 0011):
// dirs.path_key, files.name_key, sources.site_key and written_files.path_key
// are contracts' keys, which fold case on Windows and keep it on Linux. A
// library opened under the other rule than it was made by, moved from one
// system to the other, has those keys made again before anything reads
// them, in one transaction. Under a rule that folds, two names that were two
// become one: of each such pair the row on screen keeps the key and the
// other is set aside, as a hidden row is (asideKey).

// Name rules as name_rule.rule spells them.
const (
	ruleFold = "fold"
	ruleCase = "case"
)

// ruleOf is a name rule's spelling.
func ruleOf(fold bool) string {
	if fold {
		return ruleFold
	}
	return ruleCase
}

// keepNameRule makes the keys again when they were made by the other rule
// than fold, and records fold.
func keepNameRule(ctx context.Context, db *bun.DB, fold bool) error {
	var made string
	if err := db.NewRaw("SELECT rule FROM name_rule WHERE id = 1").Scan(ctx, &made); err != nil {
		return err
	}
	if made == ruleOf(fold) {
		return nil
	}
	return db.RunInTx(ctx, nil, func(ctx context.Context, tx bun.Tx) error {
		for _, t := range keyedColumns(fold) {
			if err := rekeyColumn(ctx, tx, t); err != nil {
				return err
			}
		}
		_, err := tx.NewRaw("UPDATE name_rule SET rule = ? WHERE id = 1", ruleOf(fold)).Exec(ctx)
		return err
	})
}

// keyedColumn is one column of keys made by the name rule.
type keyedColumn struct {
	table, column string
	read          string                // its rows, as keyedRow
	unique        bool                  // the key is unique within its scope
	key           func(s string) string // the key under the new rule
}

// keyedColumns is every column of keys the name rule makes, as fold makes
// them.
func keyedColumns(fold bool) []keyedColumn {
	name := func(s string) string { return c.NameKeyBy(fold, s) }
	path := func(s string) string { return c.PathKeyBy(fold, s) }
	return []keyedColumn{
		{"dirs", "path_key", "SELECT id, 0 AS scope, path AS made_of, path_key AS now_key, missing AS gone FROM dirs", true, path},
		{"files", "name_key", "SELECT id, dir_id AS scope, name AS made_of, name_key AS now_key, missing OR deleted_at <> 0 AS gone FROM files", true, name},
		{"sources", "site_key", "SELECT id, 0 AS scope, site AS made_of, site_key AS now_key, 0 AS gone FROM sources", false, name},
		{"written_files", "path_key", "SELECT id, 0 AS scope, path AS made_of, path_key AS now_key, 0 AS gone FROM written_files", false, path},
	}
}

// keyedRow is a row of a keyedColumn's table.
type keyedRow struct {
	ID    int64  `bun:"id"`
	Scope int64  `bun:"scope"`   // what the key is unique in: the folder of a file
	Of    string `bun:"made_of"` // what the key is made of
	Key   string `bun:"now_key"` // the key as it is
	Gone  bool   `bun:"gone"`    // missing or deleted: set aside first
}

// rekeyedRow is a row's new key, in the scratch table rekey.
type rekeyedRow struct {
	bun.BaseModel `bun:"table:rekey"`

	ID  int64  `bun:"id,pk"`
	Key string `bun:"key"`
}

// rekeyColumn makes one column's keys again. The rows that change take a
// key no row has first, then their new one, so no key is ever held twice
// on the way.
func rekeyColumn(ctx context.Context, tx bun.Tx, t keyedColumn) error {
	var rows []keyedRow
	if err := tx.NewRaw(t.read).Scan(ctx, &rows); err != nil {
		return err
	}
	changed := newKeys(rows, t.key, t.unique)
	if len(changed) == 0 {
		return nil
	}
	if _, err := tx.NewRaw("CREATE TEMP TABLE rekey (id INTEGER PRIMARY KEY, key TEXT NOT NULL)").Exec(ctx); err != nil {
		return err
	}
	if err := insertChunks(ctx, tx, changed); err != nil {
		return err
	}
	for _, set := range []string{"'//rekey/' || id", "(SELECT r.key FROM temp.rekey AS r WHERE r.id = ?0.id)"} {
		if _, err := tx.NewRaw("UPDATE ?0 SET ?1 = "+set+" WHERE id IN (SELECT id FROM temp.rekey)",
			bun.Ident(t.table), bun.Ident(t.column)).Exec(ctx); err != nil {
			return err
		}
	}
	_, err := tx.NewRaw("DROP TABLE temp.rekey").Exec(ctx)
	return err
}

// insertChunks writes the new keys into the scratch table, a part at a time.
func insertChunks(ctx context.Context, tx bun.Tx, rows []rekeyedRow) error {
	for part := range slices.Chunk(rows, 500) {
		if _, err := tx.NewInsert().Model(&part).ModelTableExpr("temp.rekey").Exec(ctx); err != nil {
			return err
		}
	}
	return nil
}

// newKeys is the rows whose key changes under key, with their new key. A
// row set aside stays aside under its new key; where unique, a second row
// of a scope with one key is set aside, the rows on screen first and then
// the oldest keeping theirs.
func newKeys(rows []keyedRow, key func(string) string, unique bool) []rekeyedRow {
	slices.SortFunc(rows, func(a, b keyedRow) int {
		if a.Gone != b.Gone {
			if a.Gone {
				return 1
			}
			return -1
		}
		return cmp.Compare(a.ID, b.ID)
	})
	type scoped struct {
		scope int64
		key   string
	}
	taken := map[scoped]bool{}
	var out []rekeyedRow
	for _, r := range rows {
		k := key(r.Of)
		aside := strings.Contains(r.Key, asideMark) || (unique && taken[scoped{r.Scope, k}])
		if aside {
			k = asideKey(k, r.ID)
		} else {
			taken[scoped{r.Scope, k}] = true
		}
		if k != r.Key {
			out = append(out, rekeyedRow{ID: r.ID, Key: k})
		}
	}
	return out
}
