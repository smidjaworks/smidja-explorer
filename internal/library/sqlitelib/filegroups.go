package sqlitelib

import (
	"cmp"
	"context"
	"maps"
	"slices"

	"github.com/uptrace/bun"

	"reflib/internal/conv"
	"reflib/internal/sqlitedb"

	c "reflib/internal/contracts"
)

// The file groups (ADR 0083): one row per part, in file_group_parts, and
// the parts the owner took out of a found group, in file_ungrouped.

type groupPartRow struct {
	bun.BaseModel `bun:"table:file_group_parts,alias:gp"`

	FileID  int64  `bun:"file_id,pk"`
	LeadID  int64  `bun:"lead_id"`
	Role    string `bun:"role"`
	Label   string `bun:"label"`
	FoundBy string `bun:"found_by"`
}

type ungroupedRow struct {
	bun.BaseModel `bun:"table:file_ungrouped,alias:gu"`

	LeadID int64 `bun:"lead_id,pk"`
	FileID int64 `bun:"file_id,pk"`
}

// standing joins a part gp to its file pf and its lead lf, both on disk in
// one folder. CROSS JOIN has SQLite start from the parts, which are few:
// left to choose, it reads every file to look for its part.
const standing = `file_group_parts AS gp CROSS JOIN files AS pf ON pf.id = gp.file_id CROSS JOIN files AS lf ON lf.id = gp.lead_id
	AND lf.dir_id = pf.dir_id AND lf.deleted_at = 0 AND NOT lf.missing AND pf.deleted_at = 0 AND NOT pf.missing`

// foldedParts are the parts left out of a query that folds the groups, its
// one argument whether hidden files show. It does not depend on the file
// tested, so SQLite reads it once for a statement.
const foldedParts = `(SELECT gp.file_id FROM ` + standing + ` WHERE (? OR pf.hidden OR NOT lf.hidden))`

// byGroups: the parts of the file groups folded into their leads.
func byGroups(sel *bun.SelectQuery, q c.Query) *bun.SelectQuery {
	if !q.Folds() {
		return sel
	}
	return sel.Where("f.id NOT IN "+foldedParts, q.ShowHidden)
}

func (l *Library) SetFoundGroups(ctx context.Context, dir c.DirID, found []c.FoundGroup) (err error) {
	var areas c.Area
	defer l.changes.ToldAs(&areas, &err)
	return l.inTx(ctx, func(ctx context.Context, tx bun.Tx) error {
		var now []groupPartRow
		err := tx.NewSelect().Model(&now).Join("JOIN files AS f ON f.id = gp.file_id").
			Where("f.dir_id = ?", int64(dir)).Where("gp.found_by <> ?", c.GroupedByOwner).Order("gp.file_id").Scan(ctx)
		if err != nil || len(now)+len(found) == 0 {
			return err
		}
		want, err := foundRows(ctx, tx, dir, found)
		if err != nil || slices.Equal(now, want) {
			return err
		}
		areas = c.AreaFiles
		if len(now) > 0 {
			_, err := tx.NewDelete().Model((*groupPartRow)(nil)).
				Where("file_id IN (?)", bun.List(conv.Map(now, func(r groupPartRow) int64 { return r.FileID }))).Exec(ctx)
			if err != nil {
				return err
			}
		}
		return insertParts(ctx, tx, want)
	})
}

func insertParts(ctx context.Context, tx bun.Tx, rows []groupPartRow) error {
	return sqlitedb.EachChunk(rows, func(part []groupPartRow) error {
		_, err := tx.NewInsert().Model(&part).Exec(ctx)
		return err
	})
}

// foundRows are the rows of the groups found in a folder, less what the
// owner grouped or took apart, by file.
func foundRows(ctx context.Context, tx bun.Tx, dir c.DirID, found []c.FoundGroup) ([]groupPartRow, error) {
	if len(found) == 0 {
		return nil, nil
	}
	ids, err := idsByName(ctx, tx, dir)
	if err != nil {
		return nil, err
	}
	own, err := ownGroups(ctx, tx, dir)
	if err != nil {
		return nil, err
	}
	rows := []groupPartRow{}
	for id, p := range c.PlaceParts(found, ids, own) {
		rows = append(rows, groupPartRow{FileID: int64(id), LeadID: int64(p.Lead), Role: string(p.Role), Label: p.Label, FoundBy: p.FoundBy})
	}
	slices.SortFunc(rows, byFile)
	return rows, nil
}

// byFile orders parts by their file.
func byFile(a, b groupPartRow) int { return cmp.Compare(a.FileID, b.FileID) }

// idsByName are the rows of a folder's files, by the key of their names.
func idsByName(ctx context.Context, db bun.IDB, dir c.DirID) (map[string]c.FileID, error) {
	var rows []fileRow
	if err := db.NewSelect().Model(&rows).Column("id", "name_key").Where("dir_id = ?", int64(dir)).Scan(ctx); err != nil {
		return nil, err
	}
	out := make(map[string]c.FileID, len(rows))
	for _, r := range rows {
		out[r.NameKey] = c.FileID(r.ID)
	}
	return out, nil
}

// ownGroups is what the owner said of the groups of a folder.
func ownGroups(ctx context.Context, tx bun.Tx, dir c.DirID) (c.OwnGroups, error) {
	o := c.OwnGroups{LeadOf: map[c.FileID]c.FileID{}, Held: map[c.FileID]bool{}, Apart: map[c.GroupLink]bool{}}
	var parts, here []groupPartRow
	err := tx.NewSelect().Model(&parts).Join("JOIN files AS pf ON pf.id = gp.file_id").Join("JOIN files AS lf ON lf.id = gp.lead_id").
		Where("gp.found_by = ?", c.GroupedByOwner).Where("pf.dir_id = ? OR lf.dir_id = ?", int64(dir), int64(dir)).Scan(ctx)
	if err != nil {
		return o, err
	}
	for _, p := range parts {
		o.Held[c.FileID(p.FileID)], o.Held[c.FileID(p.LeadID)] = true, true
	}
	if len(parts) > 0 {
		err := tx.NewRaw("SELECT gp.* FROM "+standing+" WHERE pf.dir_id = ? AND gp.found_by = ?", int64(dir), c.GroupedByOwner).Scan(ctx, &here)
		if err != nil {
			return o, err
		}
	}
	for _, p := range here {
		o.LeadOf[c.FileID(p.FileID)] = c.FileID(p.LeadID)
	}
	var apart []ungroupedRow
	if err := tx.NewSelect().Model(&apart).Join("JOIN files AS f ON f.id = gu.file_id").Where("f.dir_id = ?", int64(dir)).Scan(ctx); err != nil {
		return o, err
	}
	for _, a := range apart {
		o.Apart[c.GroupLink{Lead: c.FileID(a.LeadID), File: c.FileID(a.FileID)}] = true
	}
	return o, nil
}

// partsAround are the parts of every group the files are in, as lead or as
// part, with their names.
func partsAround(ctx context.Context, tx bun.Tx, files []c.FileID) ([]standingPart, error) {
	var rows []standingPart
	in := bun.List(conv.Plain(files))
	err := tx.NewRaw(`SELECT gp.*, f.name, f.size FROM file_group_parts AS gp JOIN files AS f ON f.id = gp.file_id
		WHERE gp.file_id IN (?) OR gp.lead_id IN (?)
		OR gp.lead_id IN (SELECT mine.lead_id FROM file_group_parts AS mine WHERE mine.file_id IN (?)) ORDER BY gp.file_id`, in, in, in).Scan(ctx, &rows)
	return rows, err
}

// namedParts are the rows as the rules both stores share take them.
func namedParts(rows []standingPart) []c.NamedPart {
	return conv.Map(rows, func(r standingPart) c.NamedPart {
		return c.NamedPart{GroupLink: c.GroupLink{Lead: c.FileID(r.LeadID), File: c.FileID(r.FileID)}, Name: r.Name}
	})
}

// dropParts takes the rows of the parts out.
func dropParts(ctx context.Context, tx bun.Tx, files []c.FileID) error {
	return sqlitedb.EachChunk(conv.Plain(files), func(ids []int64) error {
		_, err := tx.NewDelete().Model((*groupPartRow)(nil)).Where("file_id IN (?)", bun.List(ids)).Exec(ctx)
		return err
	})
}

func (l *Library) GroupFiles(ctx context.Context, step c.StepID, lead c.FileID, files []c.FileID) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	all := c.GroupOf(lead, files)
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := oneFolder(ctx, tx, all); err != nil {
			return err
		}
		around, err := partsAround(ctx, tx, all)
		if err != nil {
			return err
		}
		along := c.GoesAlong(conv.Set(all), namedParts(around))
		goes := conv.Set(along)
		rows := map[int64]groupPartRow{}
		for _, id := range all {
			rows[int64(id)] = groupPartRow{FileID: int64(id), LeadID: int64(lead), Role: string(c.PartOther), FoundBy: c.GroupedByOwner}
		}
		for _, r := range around {
			if goes[c.FileID(r.FileID)] {
				r.LeadID, r.FoundBy = int64(lead), c.GroupedByOwner
				rows[r.FileID] = r.groupPartRow // it keeps its role and its label
			}
		}
		delete(rows, int64(lead))
		if len(rows) >= c.MaxGroupFiles {
			return c.ErrBadGroup
		}
		if err := dropParts(ctx, tx, along); err != nil {
			return err
		}
		return insertParts(ctx, tx, slices.SortedFunc(maps.Values(rows), byFile))
	})
}

// oneFolder says the files are 2 to c.MaxGroupFiles, all known and all in
// one folder.
func oneFolder(ctx context.Context, tx bun.Tx, files []c.FileID) error {
	var dirs []int64
	if err := tx.NewSelect().Model((*fileRow)(nil)).Column("dir_id").Where("id IN (?)", bun.List(conv.Plain(files))).Scan(ctx, &dirs); err != nil {
		return err
	}
	if len(dirs) < len(files) {
		return c.ErrNoRow
	}
	slices.Sort(dirs)
	if len(files) < 2 || len(files) > c.MaxGroupFiles || dirs[0] != dirs[len(dirs)-1] {
		return c.ErrBadGroup
	}
	return nil
}

func (l *Library) Ungroup(ctx context.Context, step c.StepID, files []c.FileID) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		rows, err := partsAround(ctx, tx, files)
		if err != nil || len(rows) == 0 {
			return err
		}
		apart, follow := c.TakenOut(conv.Set(files), namedParts(rows))
		gone := conv.Set(conv.Map(append(slices.Clone(apart), follow...), func(l c.GroupLink) c.FileID { return l.File }))
		if err := dropParts(ctx, tx, slices.Sorted(maps.Keys(gone))); err != nil {
			return err
		}
		if err := insertParts(ctx, tx, following(rows, follow)); err != nil {
			return err
		}
		ended := conv.Map(apart, func(l c.GroupLink) ungroupedRow { return ungroupedRow{LeadID: int64(l.Lead), FileID: int64(l.File)} })
		return sqlitedb.EachChunk(ended, func(part []ungroupedRow) error {
			_, err := tx.NewInsert().Model(&part).On("CONFLICT DO NOTHING").Exec(ctx)
			return err
		})
	})
}

// following are the rows of the parts that go with a file taken out, under
// it.
func following(rows []standingPart, follow []c.GroupLink) []groupPartRow {
	leads := make(map[int64]int64, len(follow))
	for _, l := range follow {
		leads[int64(l.File)] = int64(l.Lead)
	}
	var out []groupPartRow
	for _, r := range rows {
		if lead, ok := leads[r.FileID]; ok {
			r.LeadID = lead
			out = append(out, r.groupPartRow)
		}
	}
	return out
}

// moveGroups gives into the place from has in the file groups (a file moved
// outside the app, found again): the group it was found in where it is now,
// unless into is in one by hand, and the parts it leads.
func moveGroups(ctx context.Context, tx bun.Tx, from, into int64) error {
	var rows []groupPartRow
	if err := tx.NewSelect().Model(&rows).Where("file_id IN (?, ?)", from, into).Scan(ctx); err != nil {
		return err
	}
	if err := takePart(ctx, tx, rows, from, into); err != nil {
		return err
	}
	_, err := tx.NewUpdate().Model((*groupPartRow)(nil)).Set("lead_id = ?", into).Where("lead_id = ? AND file_id <> ?", from, into).Exec(ctx)
	return err
}

// takePart gives into the row from has as a part; rows are the two's.
func takePart(ctx context.Context, tx bun.Tx, rows []groupPartRow, from, into int64) error {
	var now []groupPartRow
	for _, r := range rows {
		switch {
		case r.FileID == into && r.FoundBy == c.GroupedByOwner:
			return nil
		case r.FileID == from:
			r.FileID = into
			now = append(now, r)
		}
	}
	if len(now) == 0 {
		return nil
	}
	if err := dropParts(ctx, tx, []c.FileID{c.FileID(from), c.FileID(into)}); err != nil {
		return err
	}
	if now[0].LeadID == into {
		return nil
	}
	return insertParts(ctx, tx, now)
}

// standingPart is a part with what its file says.
type standingPart struct {
	groupPartRow `bun:",extend"`

	Name string `bun:"name"`
	Size int64  `bun:"size"`
}

func (l *Library) FileGroups(ctx context.Context, files []c.FileID) (map[c.FileID]c.FileGroup, error) {
	out := map[c.FileID]c.FileGroup{}
	err := sqlitedb.EachChunk(conv.Plain(files), func(ids []int64) error {
		var rows []standingPart
		in := bun.List(ids)
		err := l.db.NewRaw(`SELECT gp.*, pf.name, pf.size FROM `+standing+`
			WHERE gp.lead_id IN (?) OR gp.lead_id IN (SELECT mine.lead_id FROM file_group_parts AS mine WHERE mine.file_id IN (?))
			ORDER BY pf.name_key`, in, in).Scan(ctx, &rows)
		if err != nil {
			return err
		}
		groupsOf(out, ids, rows)
		return nil
	})
	return out, err
}

// groupsOf puts the groups the rows make in out, by each of the files asked
// for that is in one.
func groupsOf(out map[c.FileID]c.FileGroup, asked []int64, rows []standingPart) {
	groups, leadOf := map[int64]c.FileGroup{}, map[int64]int64{}
	for _, r := range rows {
		g := groups[r.LeadID]
		g.Lead = c.FileID(r.LeadID)
		g.Parts = append(g.Parts, c.GroupPart{File: c.FileID(r.FileID), Name: r.Name, Size: r.Size, Role: c.PartRole(r.Role), Label: r.Label, FoundBy: r.FoundBy})
		groups[r.LeadID] = g
		leadOf[r.FileID], leadOf[r.LeadID] = r.LeadID, r.LeadID
	}
	for _, id := range asked {
		if lead, ok := leadOf[id]; ok {
			out[c.FileID(id)] = groups[lead]
		}
	}
}
