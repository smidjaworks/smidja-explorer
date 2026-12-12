package sqlitelib

import (
	"context"
	"maps"
	"path/filepath"
	"slices"

	"github.com/uptrace/bun"

	"reflib/internal/conv"
	"reflib/internal/sqlitedb"

	c "reflib/internal/contracts"
)

// Files and folders marked NSFW (ADR 0079). The lists below are the one
// place that says what counts: the folders marked and those below them,
// and the files with the app's own tag confirmed. Neither depends on the
// file tested, so SQLite reads each once for a statement, from dirs_nsfw
// and file_tags_tag: with nothing marked both are empty.
const (
	nsfwDirs = `(
	WITH RECURSIVE marked (id) AS (
		SELECT id FROM dirs WHERE nsfw = 1
		UNION
		SELECT d.id FROM dirs AS d JOIN marked ON d.parent_id = marked.id
	)
	SELECT id FROM marked
)`
	nsfwTag    = `(SELECT id FROM tags WHERE builtin = 'nsfw' AND builtin <> '')`
	nsfwTagged = `(SELECT nt.file_id FROM file_tags AS nt WHERE nt.tag_id = ` + nsfwTag + ` AND nt.state = 'confirmed')`

	// nsfwHidden and nsfwAlone test a file, the files table named f.
	nsfwHidden = `(f.dir_id NOT IN ` + nsfwDirs + ` AND f.id NOT IN ` + nsfwTagged + `)`
	nsfwAlone  = `(f.dir_id IN ` + nsfwDirs + ` OR f.id IN ` + nsfwTagged + `)`
)

// nsfwTest is the test of a file f the choice takes; TRUE for every file.
func nsfwTest(n c.NsfwChoice) string {
	switch n {
	case c.NsfwHide:
		return nsfwHidden
	case c.NsfwOnly:
		return nsfwAlone
	}
	return "TRUE"
}

// byNsfw: the files that count as NSFW left out, or them alone.
func byNsfw(sel *bun.SelectQuery, q c.Query) *bun.SelectQuery { return takesNsfw(sel, q.Nsfw) }

// takesNsfw adds nsfwTest to a select of files f.
func takesNsfw(sel *bun.SelectQuery, n c.NsfwChoice) *bun.SelectQuery {
	if n == c.NsfwAll {
		return sel
	}
	return sel.Where(nsfwTest(n))
}

// takesNsfwDirs is takesNsfw for a select of folders, by the column of
// their ID.
func takesNsfwDirs(sel *bun.SelectQuery, n c.NsfwChoice, id string) *bun.SelectQuery {
	switch n {
	case c.NsfwHide:
		return sel.Where("? NOT IN "+nsfwDirs, bun.Ident(id))
	case c.NsfwOnly:
		return sel.Where("? IN "+nsfwDirs, bun.Ident(id))
	}
	return sel
}

func (l *Library) NsfwTag(ctx context.Context) (c.TagID, error) {
	var id int64
	err := l.db.NewRaw("SELECT id FROM tags WHERE builtin = ? AND builtin <> ''", c.TagNsfw).Scan(ctx, &id)
	return c.TagID(id), found(err)
}

func (l *Library) SetDirsNsfw(ctx context.Context, step c.StepID, ids []c.DirID, on bool) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		for _, id := range ids {
			if err := setColumn[dirRow](ctx, tx, "nsfw", on, int64(id)); err != nil {
				return err
			}
		}
		return nil
	})
}

func (l *Library) NsfwDirs(ctx context.Context) ([]c.Dir, error) {
	var rows []dirRow
	if err := l.db.NewSelect().Model(&rows).Where("nsfw = 1").Order("path_key").Scan(ctx); err != nil {
		return nil, err
	}
	return l.views(ctx, rows)
}

// nearestNsfw finds, for each of the folders (?), the nearest marked one at
// or above it; with no folder marked it reads none of them.
const nearestNsfw = `
	WITH RECURSIVE up (start, id, parent_id, nsfw) AS (
		SELECT id, id, parent_id, nsfw FROM dirs WHERE id IN (?) AND EXISTS (SELECT 1 FROM dirs WHERE nsfw = 1)
		UNION ALL
		SELECT up.start, d.id, d.parent_id, d.nsfw FROM up JOIN dirs AS d ON d.id = up.parent_id WHERE up.nsfw = 0
	)
	SELECT start, id FROM up WHERE nsfw = 1`

// markedAbove is nearestNsfw as a map; a folder in no marked one is left out.
func markedAbove(ctx context.Context, db bun.IDB, dirs []int64) (map[int64]int64, error) {
	out := map[int64]int64{}
	err := eachChunk(dirs, func(part []int64) error {
		var rows []struct {
			Start int64 `bun:"start"`
			ID    int64 `bun:"id"`
		}
		if err := db.NewRaw(nearestNsfw, bun.List(part)).Scan(ctx, &rows); err != nil {
			return err
		}
		for _, r := range rows {
			out[r.Start] = r.ID
		}
		return nil
	})
	return out, err
}

// nsfwFile is what NsfwOf reads of a file.
type nsfwFile struct {
	ID  int64 `bun:"id"`
	Dir int64 `bun:"dir_id"`
	Own bool  `bun:"own"`
}

// nsfwOwn reads whether each of the files (?) has the tag, by the key of
// file_tags.
const nsfwOwn = `SELECT f.id, f.dir_id, EXISTS (
		SELECT 1 FROM file_tags AS nt WHERE nt.file_id = f.id AND nt.tag_id = ` + nsfwTag + ` AND nt.state = 'confirmed'
	) AS own FROM files AS f WHERE f.id IN (?)`

func (l *Library) NsfwOf(ctx context.Context, files []c.FileID) (map[c.FileID]c.FileNsfw, error) {
	out := map[c.FileID]c.FileNsfw{}
	err := eachChunk(files, func(part []int64) error {
		var rows []nsfwFile
		if err := l.db.NewRaw(nsfwOwn, bun.List(part)).Scan(ctx, &rows); err != nil {
			return err
		}
		dirs := map[int64]bool{}
		for _, r := range rows {
			dirs[r.Dir] = true
		}
		by, err := markedAbove(ctx, l.db, slices.Collect(maps.Keys(dirs)))
		if err != nil {
			return err
		}
		for _, r := range rows {
			if n := (c.FileNsfw{Own: r.Own, By: c.DirID(by[r.Dir])}); n.Counts() {
				out[c.FileID(r.ID)] = n
			}
		}
		return nil
	})
	return out, err
}

// taggedIn are the files with the tag that have one of the names in one of
// the folders, whatever their state.
const taggedIn = `SELECT d.path_key AS dir_key, f.name_key FROM files AS f JOIN dirs AS d ON d.id = f.dir_id
	WHERE d.path_key IN (?) AND f.name_key IN (?) AND f.id IN ` + nsfwTagged

func (l *Library) NsfwAt(ctx context.Context, paths []string) (map[string]bool, error) {
	marked, err := l.NsfwDirs(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for part := range slices.Chunk(paths, sqlitedb.Chunk) {
		dirs := conv.Map(part, func(p string) string { return c.PathKey(filepath.Dir(p)) })
		names := conv.Map(part, func(p string) string { return c.NameKey(filepath.Base(p)) })
		var rows []struct {
			DirKey  string `bun:"dir_key"`
			NameKey string `bun:"name_key"`
		}
		if err := l.db.NewRaw(taggedIn, bun.List(dirs), bun.List(names)).Scan(ctx, &rows); err != nil {
			return nil, err
		}
		tagged := map[[2]string]bool{}
		for _, r := range rows {
			tagged[[2]string{r.DirKey, r.NameKey}] = true
		}
		for i, p := range part {
			if tagged[[2]string{dirs[i], names[i]}] || c.BelowAny(p, marked) {
				out[p] = true
			}
		}
	}
	return out, nil
}

// twinDirs counts, per folder that counts, the files with the key, size
// and modified time given; each folder's are found by their unique key.
const twinDirs = `SELECT f.dir_id FROM ` + nsfwDirs + ` AS m CROSS JOIN files AS f
	ON f.dir_id = m.id AND f.name_key = ? WHERE f.size = ? AND f.modified_at = ?`

func (l *Library) NsfwTwins(ctx context.Context, entries []c.ScanEntry) ([]c.NsfwTwin, error) {
	count := map[int64]int{}
	for _, e := range entries {
		var dirs []int64
		if err := l.db.NewRaw(twinDirs, c.NameKey(e.Name), e.Size, nanos(e.ModifiedAt)).Scan(ctx, &dirs); err != nil {
			return nil, err
		}
		for _, d := range dirs {
			count[d]++
		}
	}
	out := []c.NsfwTwin{}
	if len(count) == 0 {
		return out, nil
	}
	var rows []dirRow
	if err := l.db.NewSelect().Model(&rows).Where("id IN (?)", bun.List(slices.Collect(maps.Keys(count)))).Order("id").Scan(ctx); err != nil {
		return nil, err
	}
	dirs, err := l.views(ctx, rows)
	for _, d := range dirs {
		out = append(out, c.NsfwTwin{Dir: d, Files: count[int64(d.ID)]})
	}
	return out, err
}

// The marks a move outside the app would lose. goneNsfw is the size and the
// modified time of the missing files that count: by their own mark, or by a
// folder that is missing too (a file taken out of a marked folder that
// stands has left it, as in the app).
const (
	goneNsfw = `WITH gone (size, modified_at) AS MATERIALIZED (
		SELECT f.size, f.modified_at FROM file_tags AS nt CROSS JOIN files AS f ON f.id = nt.file_id
		WHERE nt.tag_id = ` + nsfwTag + ` AND nt.state = 'confirmed' AND f.missing = 1 AND f.deleted_at = 0 AND f.size > 0
		UNION
		SELECT f.size, f.modified_at FROM ` + nsfwDirs + ` AS m CROSS JOIN dirs AS d ON d.id = m.id AND d.missing = 1
		CROSS JOIN files AS f ON f.dir_id = d.id WHERE f.missing = 1 AND f.deleted_at = 0 AND f.size > 0
	)`
	giveNsfw = `
	INSERT INTO file_tags (file_id, tag_id, state, confidence, producers, updated_at)
	SELECT n.id, ` + nsfwTag + `, 'confirmed', 1, '["manual"]', ?`
	overSuggested = `
	ON CONFLICT (file_id, tag_id) DO UPDATE SET state = 'confirmed', confidence = 1, producers = EXCLUDED.producers, updated_at = EXCLUDED.updated_at
	WHERE file_tags.state = 'suggested'`

	// keepOnNew gives the tag to the new files of a folder (?) by their
	// keys (?); keepOnGone to every new file whose bytes are not read yet,
	// found by its size in files_unhashed.
	keepOnNew = goneNsfw + giveNsfw + ` FROM files AS n
	WHERE n.dir_id = ? AND n.name_key IN (?) AND n.dir_id NOT IN ` + nsfwDirs + `
	AND (n.size, n.modified_at) IN (SELECT gone.size, gone.modified_at FROM gone)` + overSuggested
	keepOnGone = goneNsfw + giveNsfw + ` FROM gone CROSS JOIN files AS n ON n.size = gone.size AND n.modified_at = gone.modified_at
	WHERE n.md5 = '' AND n.fresh = 1 AND n.missing = 0 AND n.deleted_at = 0 AND n.dir_id NOT IN ` + nsfwDirs + overSuggested
)

// keepNsfwOnNew marks the files new in a listing that were missing and
// counted as NSFW.
func (l *Library) keepNsfwOnNew(ctx context.Context, tx bun.Tx, dir int64, keys []string) error {
	if len(keys) == 0 {
		return nil
	}
	_, err := tx.NewRaw(keepOnNew, nanos(l.clock()), dir, bun.List(keys)).Exec(ctx)
	return err
}

// keepNsfwOnGone marks the new files not read yet that the missing ones
// may have become.
func (l *Library) keepNsfwOnGone(ctx context.Context, tx bun.Tx) error {
	_, err := tx.NewRaw(keepOnGone, nanos(l.clock())).Exec(ctx)
	return err
}

// keepNsfwOnAttach marks a file found again whose old folder is missing and
// counted, when its new one does not. Both rows still stand.
func (l *Library) keepNsfwOnAttach(ctx context.Context, tx bun.Tx, from, into fileRow) error {
	by, err := markedAbove(ctx, tx, []int64{from.DirID, into.DirID})
	if err != nil || by[into.DirID] == 0 || by[from.DirID] != 0 {
		return err
	}
	_, err = tx.NewRaw(giveNsfw+` FROM files AS n JOIN dirs AS d ON d.id = ? AND d.missing = 1 WHERE n.id = ?`+overSuggested,
		nanos(l.clock()), into.DirID, into.ID).Exec(ctx)
	return err
}

// nsfwArea is AreaFiles when one of the tags is the app's NSFW: a change of
// it on a file changes which files count.
func nsfwArea(ctx context.Context, db bun.IDB, tags ...int64) (c.Area, error) {
	if len(tags) == 0 {
		return 0, nil
	}
	on, err := db.NewSelect().Model((*tagRow)(nil)).Where("builtin = ?", c.TagNsfw).Where("id IN (?)", bun.List(tags)).Exists(ctx)
	if err != nil || !on {
		return 0, err
	}
	return c.AreaFiles, nil
}

// notBuiltin refuses a tag that comes with the app.
func notBuiltin(ctx context.Context, db bun.IDB, tag c.TagID) error {
	on, err := db.NewSelect().Model((*tagRow)(nil)).Where("builtin <> ''").Where("id = ?", int64(tag)).Exists(ctx)
	if err == nil && on {
		return c.ErrBuiltinTag
	}
	return err
}
