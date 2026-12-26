package sqlitelib

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"
	"time"

	"github.com/uptrace/bun"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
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
// it is marked, and no excluded folder comes first on the way up; and which
// folder marked NSFW is the nearest, itself or above it (ADR 0079), 0 for
// none. Its one argument is the folder's ID.
const libraryAt = `
	WITH RECURSIVE up (id, parent_id, own, excl, nsfw, depth) AS (
		SELECT id, parent_id, own_library, excluded <> '', nsfw, 0 FROM dirs WHERE id = ?
		UNION ALL
		SELECT d.id, d.parent_id, d.own_library, d.excluded <> '', d.nsfw, up.depth + 1 FROM dirs AS d JOIN up ON d.id = up.parent_id
	)
	SELECT COALESCE((SELECT MIN(depth) FROM up WHERE own) <= COALESCE((SELECT MIN(depth) FROM up WHERE excl AND NOT own), 1 << 30), 0) AS library,
	COALESCE((SELECT id FROM up WHERE nsfw = 1 ORDER BY depth LIMIT 1), 0) AS nsfw`

// answeredDirs is the part of keptDirs that finds what else the owner
// answered: a sequence they confirmed (not a step only offered for it), its
// labelled pairs and what is not one (ADR 0061), a group made or taken apart
// by hand (ADR 0083), an answer about duplicates (ADR 0043), a look-alike
// dismissed, a batch they labelled, and a folder's rule for a model. What a
// finder or a model only suggested keeps nothing.
const answeredDirs = `SELECT f.dir_id FROM sequences AS sq CROSS JOIN sequence_steps AS ss ON ss.sequence_id = sq.id CROSS JOIN files AS f ON f.id = ss.file_id
			WHERE sq.state = 'confirmed' AND ss.offered = 0
		UNION
		SELECT f.dir_id FROM sequence_labels AS sl CROSS JOIN files AS f ON f.id IN (sl.file_a, sl.file_b)
		UNION
		SELECT f.dir_id FROM sequence_not AS sn CROSS JOIN files AS f ON f.id IN (sn.file_a, sn.file_b)
		UNION
		SELECT f.dir_id FROM file_group_parts AS gp CROSS JOIN files AS f ON f.id IN (gp.file_id, gp.lead_id) WHERE gp.found_by = 'owner'
		UNION
		SELECT f.dir_id FROM file_ungrouped AS gu CROSS JOIN files AS f ON f.id IN (gu.file_id, gu.lead_id)
		UNION
		SELECT f.dir_id FROM duplicate_answers AS da CROSS JOIN files AS f ON f.id IN (da.file_a, da.file_b)
		UNION
		SELECT f.dir_id FROM lookalike_dismissed AS ld CROSS JOIN files AS f ON f.id IN (ld.file_id, ld.anchor_id)
		UNION
		SELECT f.dir_id FROM batches AS b CROSS JOIN batch_files AS bf ON bf.batch_id = b.id CROSS JOIN files AS f ON f.id = bf.file_id
			WHERE b.label <> ''
		UNION
		SELECT dir_id FROM role_rules`

// keptDirs is the head of a query: the folders PruneVisited leaves alone.
// A folder stays if it is a library folder or below one (excluded or not),
// is open in the app or below one that is (its first argument, a JSON list
// of path keys), was visited since the cutoff (its second argument), holds
// a file with something that cannot be made again, has a pin or holds a
// pinned file (ADR 0041), a file of a collection (ADR 0046), the file a
// tag's picture was cut from (ADR 0078), one with an answer of the owner's
// about a face (ADR 0065) or with their own description, is marked NSFW
// (ADR 0079), holds a file with one of the owner's other answers or has a
// model rule of its own (answeredDirs), or has such a folder below it. Each
// part chunk runs it again, so the files with something to keep are found
// from the rows that make them so (the partial indexes of notes and turns,
// the sources, the owner's tags, the pins, the answers), never by reading
// every file; CROSS JOIN keeps SQLite from turning those joins round.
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
		SELECT f.dir_id FROM files AS f WHERE f.note <> ''
		UNION
		SELECT f.dir_id FROM files AS f WHERE f.turn <> 0
		UNION
		SELECT f.dir_id FROM file_sources AS s CROSS JOIN files AS f ON f.id = s.file_id
		UNION
		SELECT f.dir_id FROM file_tags AS a CROSS JOIN files AS f ON f.id = a.file_id WHERE a.state <> 'suggested'
		UNION
		SELECT dir_id FROM pins WHERE dir_id IS NOT NULL
		UNION
		SELECT id FROM dirs WHERE nsfw = 1
		UNION
		SELECT f.dir_id FROM pins AS p CROSS JOIN files AS f ON f.id = p.file_id
		UNION
		SELECT f.dir_id FROM collection_files AS n CROSS JOIN files AS f ON f.id = n.file_id
		UNION
		SELECT f.dir_id FROM tag_pictures AS tp CROSS JOIN files AS f ON f.id = tp.file_id
		UNION
		SELECT f.dir_id FROM tag_faces AS tf CROSS JOIN files AS f ON f.id = tf.file_id
		UNION
		SELECT f.dir_id FROM face_apart AS fa CROSS JOIN files AS f ON f.id = fa.file_a
		UNION
		SELECT f.dir_id FROM face_apart AS fa CROSS JOIN files AS f ON f.id = fa.file_b
		UNION
		SELECT f.dir_id FROM face_hidden AS fh CROSS JOIN files AS f ON f.id = fh.file_id
		UNION
		SELECT f.dir_id FROM face_marks AS fm CROSS JOIN files AS f ON f.id = fm.file_id
		UNION
		SELECT f.dir_id FROM evidence AS oc CROSS JOIN files AS f ON f.id = oc.file_id WHERE oc.kind = 'owner_caption' AND oc.producer = 'manual'
		UNION
		` + answeredDirs + `
		UNION
		SELECT d.parent_id FROM dirs AS d JOIN keep ON d.id = keep.id WHERE d.parent_id IS NOT NULL
	)`

// ensureDir returns the row of a folder, creating it and any missing parents.
// A row it creates is visited at now, so a new folder is not pruned at once.
func ensureDir(ctx context.Context, db bun.IDB, path string, now int64) (dirRow, error) {
	path = c.CleanDirPath(path)
	var row dirRow
	err := db.NewSelect().Model(&row).Where("path_key = ?", c.NameKey(path)).Scan(ctx)
	if err == nil || !errors.Is(err, sql.ErrNoRows) {
		return row, err
	}
	row = dirRow{Name: path, Path: path, PathKey: c.NameKey(path), VisitedAt: now} // a drive root has no last element worth showing
	if up := filepath.Dir(path); up != path {
		parent, err := ensureDir(ctx, db, up, now)
		if err != nil {
			return row, err
		}
		row.ParentID, row.Name = parent.ID, filepath.Base(path)
	}
	_, err = db.NewInsert().Model(&row).Exec(ctx)
	return row, err
}

// inherited is what a folder has from itself and those above it, as
// libraryAt reads it: whether it is in a library, and the nearest folder
// marked NSFW.
type inherited struct {
	Library bool  `bun:"library"`
	Nsfw    int64 `bun:"nsfw"`
}

// inheritedAt reads what a folder has.
func inheritedAt(ctx context.Context, db bun.IDB, id int64) (inherited, error) {
	var out inherited
	err := db.NewRaw(libraryAt, id).Scan(ctx, &out)
	return out, err
}

// view is a folder as the contracts describe it, with what it inherits.
func view(ctx context.Context, db bun.IDB, row dirRow) (c.Dir, error) {
	has, err := inheritedAt(ctx, db, row.ID)
	return row.dir(has), err
}

// views is view of each row.
func (l *Library) views(ctx context.Context, rows []dirRow) ([]c.Dir, error) {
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

// EnsureDir writes only a row it creates and a missing mark it clears: it
// is called for every folder a listing passes.
func (l *Library) EnsureDir(ctx context.Context, path string) (c.Dir, error) {
	var out c.Dir
	err := l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		row, err := ensureFound(ctx, tx, path, nanos(l.clock()))
		if err != nil {
			return err
		}
		out, err = view(ctx, tx, row)
		return err
	})
	return out, err
}

// EnsureDirs is EnsureDir for many folders in one transaction. Whether a
// folder above is a library folder, or marked NSFW, is worked out once for
// each parent.
func (l *Library) EnsureDirs(ctx context.Context, paths []string) ([]c.Dir, error) {
	var out []c.Dir
	err := l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		out = make([]c.Dir, 0, len(paths))
		now := nanos(l.clock())
		above := map[int64]inherited{} // by parent
		for _, path := range paths {
			row, err := ensureFound(ctx, tx, path, now)
			if err != nil {
				return err
			}
			has, err := parentHas(ctx, tx, row.ParentID, above)
			if err != nil {
				return err
			}
			out = append(out, row.dir(has))
		}
		return nil
	})
	return out, err
}

// ensureFound is ensureDir that also clears the missing mark of the folder.
func ensureFound(ctx context.Context, db bun.IDB, path string, now int64) (dirRow, error) {
	row, err := ensureDir(ctx, db, path, now)
	if err != nil || !row.Missing {
		return row, err
	}
	row.Missing = false
	_, err = db.NewUpdate().Model(&row).Column("missing").WherePK().Exec(ctx)
	return row, err
}

// parentHas is inheritedAt of a parent, remembered in known; a drive root
// has none.
func parentHas(ctx context.Context, db bun.IDB, parent int64, known map[int64]inherited) (inherited, error) {
	if parent == 0 {
		return inherited{}, nil
	}
	if has, ok := known[parent]; ok {
		return has, nil
	}
	has, err := inheritedAt(ctx, db, parent)
	known[parent] = has
	return has, err
}

func (l *Library) VisitDir(ctx context.Context, id c.DirID, below bool) error {
	q := l.db.NewUpdate().Model((*dirRow)(nil)).Set("visited_at = ?", nanos(l.clock()))
	if below {
		q = q.Where("id IN "+inSubtree, bun.List([]int64{int64(id)}), true)
	} else {
		q = q.Where("id = ?", int64(id))
	}
	return changed(q.Exec(ctx))
}

// HasChildren finds the folders with a shown subfolder in one grouped read.
func (l *Library) HasChildren(ctx context.Context, ids []c.DirID, showHidden bool, nsfw c.NsfwChoice) (map[c.DirID]bool, error) {
	out := map[c.DirID]bool{}
	if len(ids) == 0 {
		return out, nil
	}
	q := l.db.NewSelect().Model((*dirRow)(nil)).ColumnExpr("DISTINCT d.parent_id").
		Where("d.parent_id IN (?)", bun.List(conv.Plain(ids))).Where("NOT d.missing")
	if !showHidden {
		q = q.Where("NOT d.hidden")
	}
	q = takesNsfwDirs(q, nsfw, "d.id")
	var parents []int64
	if err := q.Scan(ctx, &parents); err != nil {
		return nil, err
	}
	for _, p := range parents {
		out[c.DirID(p)] = true
	}
	return out, nil
}

func (l *Library) Dir(ctx context.Context, id c.DirID) (c.Dir, error) {
	var row dirRow
	if err := l.db.NewSelect().Model(&row).Where("id = ?", int64(id)).Scan(ctx); err != nil {
		return c.Dir{}, found(err)
	}
	return view(ctx, l.db, row)
}

func (l *Library) DirByPath(ctx context.Context, path string) (c.Dir, error) {
	var row dirRow
	if err := l.db.NewSelect().Model(&row).Where("path_key = ?", c.PathKey(path)).Scan(ctx); err != nil {
		return c.Dir{}, found(err)
	}
	return view(ctx, l.db, row)
}

// FileCounts counts the files directly in each folder with one grouped read.
func (l *Library) FileCounts(ctx context.Context, dirs []c.DirID, showHidden, fold bool, nsfw c.NsfwChoice) (map[c.DirID]int, error) {
	out := map[c.DirID]int{}
	if len(dirs) == 0 {
		return out, nil
	}
	var rows []struct {
		DirID int64 `bun:"dir_id"`
		N     int   `bun:"n"`
	}
	q := l.db.NewSelect().Model((*fileRow)(nil)).ColumnExpr("f.dir_id, count(*) AS n").
		Where("f.dir_id IN (?)", bun.List(conv.Plain(dirs))).Where("NOT f.missing").Where("f.deleted_at = 0").
		Group("f.dir_id")
	if !showHidden {
		q = q.Where("NOT f.hidden")
	}
	q = takesNsfw(byGroups(q, c.Query{FoldGroups: fold, ShowHidden: showHidden}), nsfw)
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
	has := inherited{}
	if parent == 0 {
		q = q.Where("parent_id IS NULL")
	} else {
		var err error
		if has, err = inheritedAt(ctx, l.db, int64(parent)); err != nil {
			return nil, err
		}
		q = q.Where("parent_id = ?", int64(parent))
	}
	var rows []dirRow
	if err := q.Scan(ctx, &rows); err != nil {
		return nil, err
	}
	return conv.Map(rows, func(r dirRow) c.Dir { return r.dir(has) }), nil
}

func (l *Library) FileNames(ctx context.Context, dir c.DirID) ([]c.FileName, error) {
	var rows []fileNameRow
	if err := fileNamesQuery(l.db.NewSelect().Model(&rows), dir).Scan(ctx); err != nil {
		return nil, err
	}
	return conv.Map(rows, func(r fileNameRow) c.FileName { return c.FileName{ID: c.FileID(r.ID), Name: r.Name} }), nil
}

func (l *Library) ScanState(ctx context.Context, dir c.DirID) ([]c.ScanKnown, error) {
	var rows []scanStateRow
	err := l.db.NewSelect().Model(&rows).Column("f.id", "f.name", "f.size", "f.modified_at", "f.missing", "f.deleted_at").
		Where("f.dir_id = ?", int64(dir)).Where("instr(f.name_key, ?) = 0", asideMark).Order("f.id").Scan(ctx)
	if err != nil {
		return nil, err
	}
	return conv.Map(rows, func(r scanStateRow) c.ScanKnown {
		return c.ScanKnown{
			ID: c.FileID(r.ID), Name: r.Name, Size: r.Size, ModifiedAt: fromNanos(r.ModifiedAt),
			Missing: r.Missing, Deleted: r.DeletedAt != 0,
		}
	}), nil
}

// scanStateRow is the columns ScanState reads of a file.
type scanStateRow struct {
	bun.BaseModel `bun:"table:files,alias:f"`
	ID            int64  `bun:"id"`
	Name          string `bun:"name"`
	Size          int64  `bun:"size"`
	ModifiedAt    int64  `bun:"modified_at"`
	Missing       bool   `bun:"missing"`
	DeletedAt     int64  `bun:"deleted_at"`
}

// fileNameRow is the two columns FileNames reads of a file.
type fileNameRow struct {
	bun.BaseModel `bun:"table:files,alias:f"`
	ID            int64  `bun:"id"`
	Name          string `bun:"name"`
}

// fileNamesQuery reads the ID and name of the files of one folder on
// disk, by the index that begins with dir_id.
func fileNamesQuery(sel *bun.SelectQuery, dir c.DirID) *bun.SelectQuery {
	return sel.Column("f.id", "f.name").Where("f.dir_id = ?", int64(dir)).
		Where("NOT f.missing").Where("f.deleted_at = 0").Order("f.id")
}

func (l *Library) SetLibrary(ctx context.Context, id c.DirID, on bool) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	return l.setLibraryColumn(ctx, "own_library", on, id)
}

func (l *Library) SetExcluded(ctx context.Context, id c.DirID, why string) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	return l.setLibraryColumn(ctx, "excluded", why, id)
}

func (l *Library) SetDirHidden(ctx context.Context, id c.DirID, hidden bool) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	return setColumn[dirRow](ctx, l.db, "hidden", hidden, int64(id))
}

func (l *Library) SetDirsModified(ctx context.Context, times map[c.DirID]time.Time) error {
	if len(times) == 0 {
		return nil
	}
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		for id, at := range times {
			if _, err := tx.NewUpdate().Model((*dirRow)(nil)).Set("modified_at = ?", nanos(at)).
				Where("id = ?", int64(id)).Exec(ctx); err != nil {
				return err
			}
		}
		return nil
	})
}

func (l *Library) ExcludedDirs(ctx context.Context) ([]c.Dir, error) {
	var rows []dirRow
	err := l.db.NewSelect().Model(&rows).Where("excluded <> ''").Where("NOT missing").Order("path_key").Scan(ctx)
	if err != nil {
		return nil, err
	}
	return l.views(ctx, rows)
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
	return setColumn[dirRow](ctx, l.db, "sort_order", text, int64(id))
}

func (l *Library) SetDirShows(ctx context.Context, id c.DirID, shows string) error {
	return setColumn[dirRow](ctx, l.db, "shows", c.CleanShows(shows), int64(id))
}

func (l *Library) LibraryDirs(ctx context.Context) ([]c.Dir, error) {
	var rows []dirRow
	if err := l.db.NewSelect().Model(&rows).Where("own_library = 1").Order("path_key").Scan(ctx); err != nil {
		return nil, err
	}
	return l.views(ctx, rows)
}

func (l *Library) MarkDirsMissing(ctx context.Context, ids []c.DirID) error {
	return l.MarkGone(ctx, ids, nil)
}

// markDirsGone marks the folders and everything below them missing; the
// files not missing yet went missing at.
func markDirsGone(ctx context.Context, tx bun.Tx, ids []c.DirID, at int64) error {
	if len(ids) == 0 {
		return nil
	}
	gone := bun.List(conv.Plain(ids))
	if _, err := tx.NewUpdate().Model((*dirRow)(nil)).
		Set("missing = ?", true).Where("id IN "+inSubtree, gone, true).Exec(ctx); err != nil {
		return err
	}
	_, err := tx.NewUpdate().Model((*fileRow)(nil)).Set("missing = ?", true).Set("missing_at = ?", at).
		Where("dir_id IN "+inSubtree, gone, true).Where("NOT missing").Exec(ctx)
	return err
}

// pruneChunk is how many folders one transaction of PruneVisited deletes.
const pruneChunk = 200

func (l *Library) PruneVisited(ctx context.Context, before time.Time, open []string) ([]c.FileID, error) {
	keys := make([]string, 0, len(open))
	for _, p := range open {
		keys = append(keys, c.PathKey(p))
	}
	held, cutoff := toJSON(keys), nanos(before)
	var removed []int64
	for {
		if err := ctx.Err(); err != nil {
			return sortedIDs(removed), err
		}
		files, dirs, err := l.pruneChunk(ctx, held, cutoff)
		removed = append(removed, files...)
		if err != nil || dirs == 0 {
			return sortedIDs(removed), err
		}
	}
}

// pruneChunk deletes up to pruneChunk folders PruneVisited does not keep,
// deepest first, so a folder goes no sooner than those below it, in one
// short transaction. It returns the files that went and how many folders.
func (l *Library) pruneChunk(ctx context.Context, held string, cutoff int64) (files []int64, dirs int, err error) {
	err = l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		var ids []int64
		if err := tx.NewRaw(keptDirs+` SELECT id FROM dirs WHERE id NOT IN (SELECT id FROM keep)
			ORDER BY length(path_key) DESC, id LIMIT ?`, held, cutoff, pruneChunk).Scan(ctx, &ids); err != nil || len(ids) == 0 {
			return err
		}
		if err := tx.NewSelect().Model((*fileRow)(nil)).Column("f.id").
			Where("f.dir_id IN (?)", bun.List(ids)).Scan(ctx, &files); err != nil {
			return err
		}
		dirs = len(ids)
		return dropDirs(ctx, tx, ids, files)
	})
	if err != nil {
		return nil, 0, err
	}
	if len(files) > 0 {
		l.changes.Tell(c.AreaFiles) // each part is told when it commits
	}
	return files, dirs, nil
}

// sortedIDs is the IDs in order, as their type.
func sortedIDs(ids []int64) []c.FileID {
	slices.Sort(ids)
	return conv.Typed[c.FileID](ids)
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
