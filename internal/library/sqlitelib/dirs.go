package sqlitelib

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"time"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
)

// inSubtree is a list of folder IDs for an IN test: the given folders and
// every folder below them. Its first argument is bun.List(ids); the second
// says whether hidden folders and what is below them are taken too.
const inSubtree = `(
	WITH RECURSIVE sub (id) AS (
		SELECT id FROM dirs WHERE id IN (?)
		UNION ALL
		SELECT d.id FROM dirs AS d JOIN sub ON d.parent_id = sub.id WHERE ? OR NOT d.hidden
	)
	SELECT id FROM sub
)`

// inLibrarySubtree is inSubtree without the excluded folders and what is
// below them. Its arguments are those of inSubtree.
const inLibrarySubtree = `(
	WITH RECURSIVE sub (id) AS (
		SELECT id FROM dirs WHERE id IN (?)
		UNION ALL
		SELECT d.id FROM dirs AS d JOIN sub ON d.parent_id = sub.id
		WHERE (d.excluded = '' OR d.own_library) AND (? OR NOT d.hidden)
	)
	SELECT id FROM sub
)`

// libraryAt answers whether a folder is in a library: it or a folder above
// it is marked, and no excluded folder comes first on the way up. Its one
// argument is the folder's ID.
const libraryAt = `
	WITH RECURSIVE up (parent_id, own, excl, depth) AS (
		SELECT parent_id, own_library, excluded <> '', 0 FROM dirs WHERE id = ?
		UNION ALL
		SELECT d.parent_id, d.own_library, d.excluded <> '', up.depth + 1 FROM dirs AS d JOIN up ON d.id = up.parent_id
	)
	SELECT COALESCE((SELECT MIN(depth) FROM up WHERE own) <= COALESCE((SELECT MIN(depth) FROM up WHERE excl AND NOT own), 1 << 30), 0)`

// keptDirs is the head of a query: the folders PruneVisited leaves alone.
// A folder stays if it is a library folder or below one (excluded or not),
// is open in the app or below one that is (its first argument, a JSON list
// of path keys), was visited since the cutoff (its second argument), holds
// a file with something that cannot be made again, or has such a folder
// below it.
const keptDirs = `
	WITH RECURSIVE
	held (id) AS (
		SELECT id FROM dirs WHERE own_library OR path_key IN (SELECT value FROM json_each(?))
		UNION
		SELECT d.id FROM dirs AS d JOIN held ON d.parent_id = held.id
	),
	keep (id) AS (
		SELECT id FROM held
		UNION
		SELECT id FROM dirs WHERE visited_at >= ?
		UNION
		SELECT f.dir_id FROM files AS f
		WHERE f.note <> ''
			OR EXISTS (SELECT 1 FROM file_sources AS s WHERE s.file_id = f.id)
			OR EXISTS (SELECT 1 FROM file_tags AS a WHERE a.file_id = f.id AND a.state <> 'suggested')
		UNION
		SELECT d.parent_id FROM dirs AS d JOIN keep ON d.id = keep.id WHERE d.parent_id IS NOT NULL
	)`

// ensureDir returns the row of a folder, creating it and any missing parents.
func ensureDir(ctx context.Context, db bun.IDB, path string) (dirRow, error) {
	path = c.CleanDirPath(path)
	var row dirRow
	err := db.NewSelect().Model(&row).Where("path_key = ?", key(path)).Scan(ctx)
	if err == nil || !errors.Is(err, sql.ErrNoRows) {
		return row, err
	}
	row = dirRow{Name: path, Path: path, PathKey: key(path)} // a drive root has no last element worth showing
	if up := filepath.Dir(path); up != path {
		parent, err := ensureDir(ctx, db, up)
		if err != nil {
			return row, err
		}
		row.ParentID, row.Name = parent.ID, filepath.Base(path)
	}
	_, err = db.NewInsert().Model(&row).Exec(ctx)
	return row, err
}

// isLibrary reports whether the folder or any folder above it is marked.
func isLibrary(ctx context.Context, db bun.IDB, id int64) (bool, error) {
	var on bool
	err := db.NewRaw(libraryAt, id).Scan(ctx, &on)
	return on, err
}

// view is a folder as the contracts describe it, with the inherited flag.
func view(ctx context.Context, db bun.IDB, row dirRow) (c.Dir, error) {
	inherited, err := isLibrary(ctx, db, row.ID)
	return row.dir(inherited), err
}

// EnsureDir also counts as a visit: it is what opening a folder calls.
func (l *Library) EnsureDir(ctx context.Context, path string) (c.Dir, error) {
	var out c.Dir
	err := l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		row, err := ensureDir(ctx, tx, path)
		if err != nil {
			return err
		}
		row.VisitedAt, row.Missing = nanos(l.clock()), false
		if _, err := tx.NewUpdate().Model(&row).Column("visited_at", "missing").WherePK().Exec(ctx); err != nil {
			return err
		}
		out, err = view(ctx, tx, row)
		return err
	})
	return out, err
}

func (l *Library) Dir(ctx context.Context, id c.DirID) (c.Dir, error) {
	var row dirRow
	if err := l.db.NewSelect().Model(&row).Where("id = ?", int64(id)).Scan(ctx); err != nil {
		return c.Dir{}, found(err)
	}
	return view(ctx, l.db, row)
}

// FileCounts counts the files directly in each folder with one grouped read.
func (l *Library) FileCounts(ctx context.Context, dirs []c.DirID, showHidden bool) (map[c.DirID]int, error) {
	out := map[c.DirID]int{}
	if len(dirs) == 0 {
		return out, nil
	}
	var rows []struct {
		DirID int64 `bun:"dir_id"`
		N     int   `bun:"n"`
	}
	q := l.db.NewSelect().Model((*fileRow)(nil)).ColumnExpr("f.dir_id, count(*) AS n").
		Where("f.dir_id IN (?)", bun.List(raw(dirs))).Where("NOT f.missing").Where("f.deleted_at = 0").
		Group("f.dir_id")
	if !showHidden {
		q = q.Where("NOT f.hidden")
	}
	if err := q.Scan(ctx, &rows); err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[c.DirID(r.DirID)] = r.N
	}
	return out, nil
}

// ChildDirs returns the subfolders sorted by name. Parent 0 lists the roots.
func (l *Library) ChildDirs(ctx context.Context, parent c.DirID) ([]c.Dir, error) {
	q := l.db.NewSelect().Model((*dirRow)(nil)).Order("path_key")
	inherited := false
	if parent == 0 {
		q = q.Where("parent_id IS NULL")
	} else {
		var err error
		if inherited, err = isLibrary(ctx, l.db, int64(parent)); err != nil {
			return nil, err
		}
		q = q.Where("parent_id = ?", int64(parent))
	}
	var rows []dirRow
	if err := q.Scan(ctx, &rows); err != nil {
		return nil, err
	}
	return mapSlice(rows, func(r dirRow) c.Dir { return r.dir(inherited) }), nil
}

func (l *Library) SetLibrary(ctx context.Context, id c.DirID, on bool) error {
	return changed(l.db.NewUpdate().Model((*dirRow)(nil)).
		Set("own_library = ?", on).Where("id = ?", int64(id)).Exec(ctx))
}

func (l *Library) SetExcluded(ctx context.Context, id c.DirID, why string) error {
	return changed(l.db.NewUpdate().Model((*dirRow)(nil)).
		Set("excluded = ?", why).Where("id = ?", int64(id)).Exec(ctx))
}

func (l *Library) SetDirHidden(ctx context.Context, id c.DirID, hidden bool) error {
	return changed(l.db.NewUpdate().Model((*dirRow)(nil)).
		Set("hidden = ?", hidden).Where("id = ?", int64(id)).Exec(ctx))
}

func (l *Library) ExcludedDirs(ctx context.Context) ([]c.Dir, error) {
	var rows []dirRow
	err := l.db.NewSelect().Model(&rows).Where("excluded <> ''").Where("NOT missing").Order("path_key").Scan(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]c.Dir, 0, len(rows))
	for _, r := range rows {
		d, err := view(ctx, l.db, r)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

func (l *Library) SetDirOrder(ctx context.Context, id c.DirID, order []c.SortBy) error {
	text := ""
	if clean := c.CleanOrder(order); len(clean) > 0 {
		b, err := json.Marshal(clean)
		if err != nil {
			return err
		}
		text = string(b)
	}
	return changed(l.db.NewUpdate().Model((*dirRow)(nil)).
		Set("sort_order = ?", text).Where("id = ?", int64(id)).Exec(ctx))
}

func (l *Library) SetDirShows(ctx context.Context, id c.DirID, shows string) error {
	return changed(l.db.NewUpdate().Model((*dirRow)(nil)).
		Set("shows = ?", c.CleanShows(shows)).Where("id = ?", int64(id)).Exec(ctx))
}

func (l *Library) LibraryDirs(ctx context.Context) ([]c.Dir, error) {
	var rows []dirRow
	if err := l.db.NewSelect().Model(&rows).Where("own_library").Order("path_key").Scan(ctx); err != nil {
		return nil, err
	}
	return mapSlice(rows, func(r dirRow) c.Dir { return r.dir(true) }), nil
}

func (l *Library) MarkDirsMissing(ctx context.Context, ids []c.DirID) error {
	if len(ids) == 0 {
		return nil
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		gone := bun.List(raw(ids))
		if _, err := tx.NewUpdate().Model((*dirRow)(nil)).
			Set("missing = ?", true).Where("id IN "+inSubtree, gone, true).Exec(ctx); err != nil {
			return err
		}
		_, err := tx.NewUpdate().Model((*fileRow)(nil)).
			Set("missing = ?", true).Where("dir_id IN "+inSubtree, gone, true).Exec(ctx)
		return err
	})
}

func (l *Library) PruneVisited(ctx context.Context, before time.Time, open []string) ([]c.FileID, error) {
	keys := make([]string, 0, len(open))
	for _, p := range open {
		keys = append(keys, c.PathKey(p))
	}
	held := toJSON(keys)
	var files, dirs []int64
	err := l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		cutoff := nanos(before)
		if err := tx.NewRaw(keptDirs+` SELECT id FROM files WHERE dir_id NOT IN (SELECT id FROM keep) ORDER BY id`, held, cutoff).
			Scan(ctx, &files); err != nil {
			return err
		}
		if err := tx.NewRaw(keptDirs+` SELECT id FROM dirs WHERE id NOT IN (SELECT id FROM keep)`, held, cutoff).
			Scan(ctx, &dirs); err != nil {
			return err
		}
		return dropDirs(ctx, tx, dirs, files)
	})
	if err != nil {
		return nil, err
	}
	return typed[c.FileID](files), nil
}

// dropDirs deletes folders with their files. Everything stored for a file
// goes with it through the foreign keys, except its jobs, which have none.
func dropDirs(ctx context.Context, tx bun.Tx, dirs, files []int64) error {
	if len(files) > 0 {
		if _, err := tx.NewDelete().Model((*jobRow)(nil)).Where("file_id IN (?)", bun.List(files)).Exec(ctx); err != nil {
			return err
		}
	}
	if len(dirs) == 0 {
		return nil
	}
	_, err := tx.NewDelete().Model((*dirRow)(nil)).Where("id IN (?)", bun.List(dirs)).Exec(ctx)
	return err
}
