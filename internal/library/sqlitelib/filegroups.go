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
// one folder.
const standing = `file_group_parts AS gp JOIN files AS pf ON pf.id = gp.file_id JOIN files AS lf ON lf.id = gp.lead_id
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
	for _, g := range found {
		named := ids[c.NameKey(g.Lead)]
		if named == 0 {
			continue
		}
		lead := named
		if up, ok := own.leadOf[named]; ok {
			lead = up
		}
		for _, p := range g.Parts {
			id := ids[c.NameKey(p.Name)]
			if id == 0 || id == lead || own.holds(id) || own.apart[ungroupedRow{LeadID: lead, FileID: id}] || own.apart[ungroupedRow{LeadID: named, FileID: id}] {
				continue
			}
			rows = append(rows, groupPartRow{FileID: id, LeadID: lead, Role: string(p.Role), Label: p.Label, FoundBy: p.FoundBy})
		}
	}
	slices.SortFunc(rows, byFile)
	return rows, nil
}

// byFile orders parts by their file.
func byFile(a, b groupPartRow) int { return cmp.Compare(a.FileID, b.FileID) }

// idsByName are the rows of a folder's files, by the key of their names.
func idsByName(ctx context.Context, db bun.IDB, dir c.DirID) (map[string]int64, error) {
	var rows []fileRow
	if err := db.NewSelect().Model(&rows).Column("id", "name_key").Where("dir_id = ?", int64(dir)).Scan(ctx); err != nil {
		return nil, err
	}
	out := make(map[string]int64, len(rows))
	for _, r := range rows {
		out[r.NameKey] = r.ID
	}
	return out, nil
}

// owners is what the owner said of the groups of a folder.
type owners struct {
	leadOf map[int64]int64 // the parts grouped by hand, to their leads
	leads  map[int64]bool
	apart  map[ungroupedRow]bool
}

// holds says a file is in a group made by hand.
func (o owners) holds(id int64) bool {
	_, part := o.leadOf[id]
	return part || o.leads[id]
}

func ownGroups(ctx context.Context, tx bun.Tx, dir c.DirID) (owners, error) {
	o := owners{leadOf: map[int64]int64{}, leads: map[int64]bool{}, apart: map[ungroupedRow]bool{}}
	var parts []groupPartRow
	err := tx.NewSelect().Model(&parts).Join("JOIN files AS f ON f.id = gp.file_id").
		Where("f.dir_id = ?", int64(dir)).Where("gp.found_by = ?", c.GroupedByOwner).Scan(ctx)
	if err != nil {
		return o, err
	}
	for _, p := range parts {
		o.leadOf[p.FileID], o.leads[p.LeadID] = p.LeadID, true
	}
	var apart []ungroupedRow
	if err := tx.NewSelect().Model(&apart).Join("JOIN files AS f ON f.id = gu.file_id").Where("f.dir_id = ?", int64(dir)).Scan(ctx); err != nil {
		return o, err
	}
	for _, a := range apart {
		o.apart[a] = true
	}
	return o, nil
}

func (l *Library) GroupFiles(ctx context.Context, step c.StepID, lead c.FileID, files []c.FileID) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	all := c.GroupOf(lead, files)
	return l.inStep(ctx, step, func(ctx context.Context, tx bun.Tx) error {
		if err := oneFolder(ctx, tx, all); err != nil {
			return err
		}
		ids := bun.List(conv.Plain(all))
		var old []groupPartRow // the groups any of them is in, as lead or part
		err := tx.NewSelect().Model(&old).Where("file_id IN (?) OR lead_id IN (?)", ids, ids).Scan(ctx)
		if err != nil {
			return err
		}
		rows := map[int64]groupPartRow{}
		for _, id := range all {
			rows[int64(id)] = groupPartRow{FileID: int64(id), LeadID: int64(lead), Role: string(c.PartOther), FoundBy: c.GroupedByOwner}
		}
		for _, r := range old {
			r.LeadID, r.FoundBy = int64(lead), c.GroupedByOwner
			rows[r.FileID] = r // it keeps its role and its label
		}
		delete(rows, int64(lead))
		if len(rows) >= c.MaxGroupFiles {
			return c.ErrBadGroup
		}
		if _, err := tx.NewDelete().Model((*groupPartRow)(nil)).Where("file_id IN (?) OR lead_id IN (?)", ids, ids).Exec(ctx); err != nil {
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
		ids := bun.List(conv.Plain(files))
		var rows []groupPartRow
		if err := tx.NewSelect().Model(&rows).Where("file_id IN (?) OR lead_id IN (?)", ids, ids).Scan(ctx); err != nil || len(rows) == 0 {
			return err
		}
		if _, err := tx.NewDelete().Model((*groupPartRow)(nil)).Where("file_id IN (?) OR lead_id IN (?)", ids, ids).Exec(ctx); err != nil {
			return err
		}
		apart := conv.Map(rows, func(r groupPartRow) ungroupedRow { return ungroupedRow{LeadID: r.LeadID, FileID: r.FileID} })
		return sqlitedb.EachChunk(apart, func(part []ungroupedRow) error {
			_, err := tx.NewInsert().Model(&part).On("CONFLICT DO NOTHING").Exec(ctx)
			return err
		})
	})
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
