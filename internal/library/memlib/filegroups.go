package memlib

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"strings"

	c "reflib/internal/contracts"
)

// The file groups (ADR 0083), as sqlitelib's filegroups.go keeps them.

// memPart is a part's row; its file is the key.
type memPart struct {
	Lead    c.FileID
	Role    c.PartRole
	Label   string
	FoundBy string
}

// groupKey is a part and its lead: one taken out, or a row of the undo log.
type groupKey struct{ lead, file c.FileID }

// groupTables holds them.
type groupTables struct {
	parts map[c.FileID]memPart
	apart map[groupKey]bool
}

func newGroupTables() groupTables {
	return groupTables{parts: map[c.FileID]memPart{}, apart: map[groupKey]bool{}}
}

// partRows are the parts by lead and file, for the undo log.
func partRows(l *Library) map[groupKey]memPart {
	out := make(map[groupKey]memPart, len(l.parts))
	for f, p := range l.parts {
		out[groupKey{p.Lead, f}] = p
	}
	return out
}

// setPart puts a row back, or takes it out while its lead is still the
// key's: the part may have its other lead by then, in any order of the rows.
func setPart(l *Library, k groupKey, v *memPart) {
	if v != nil {
		l.parts[k.file] = *v
	} else if l.parts[k.file].Lead == k.lead {
		delete(l.parts, k.file)
	}
}

// dropGroupFile drops what is kept of a file whose row goes.
func (l *Library) dropGroupFile(id c.FileID) {
	maps.DeleteFunc(l.parts, func(f c.FileID, p memPart) bool { return f == id || p.Lead == id })
	maps.DeleteFunc(l.apart, func(k groupKey, _ bool) bool { return k.file == id || k.lead == id })
}

// standing is the lead of a part when both are on disk in one folder; nil
// for any other file. The lock is held.
func (l *Library) standing(part c.FileID) *c.File {
	p, ok := l.parts[part]
	f, lead := l.files[part], l.files[p.Lead]
	if !ok || !onDisk(f) || !onDisk(lead) || f.Dir != lead.Dir {
		return nil
	}
	return lead
}

func onDisk(f *c.File) bool { return f != nil && !f.Missing && f.DeletedAt.IsZero() }

// folded says a file is left out of a query that folds the groups. The
// lock is held.
func (l *Library) folded(f *c.File, showHidden bool) bool {
	lead := l.standing(f.ID)
	return lead != nil && (showHidden || f.Hidden || !lead.Hidden)
}

// inPartName says a part of the lead has the text in its name. The lock is
// held.
func (l *Library) inPartName(lead c.FileID, text string) bool {
	for part, p := range l.parts {
		if p.Lead == lead && l.standing(part) != nil && strings.Contains(c.NameKey(l.files[part].Name), text) {
			return true
		}
	}
	return false
}

func (l *Library) SetFoundGroups(_ context.Context, dir c.DirID, found []c.FoundGroup) (err error) {
	var areas c.Area
	defer l.changes.ToldAs(&areas, &err)
	l.mu.Lock()
	defer l.mu.Unlock()
	was := map[c.FileID]memPart{}
	for f, p := range l.parts {
		if p.FoundBy != c.GroupedByOwner && l.files[f].Dir == dir {
			was[f] = p
		}
	}
	want := l.foundParts(dir, found)
	if maps.Equal(was, want) {
		return nil
	}
	areas = c.AreaFiles
	for f := range was {
		delete(l.parts, f)
	}
	maps.Copy(l.parts, want)
	return nil
}

// foundParts are the rows of the groups found in a folder, less what the
// owner grouped or took apart. The lock is held.
func (l *Library) foundParts(dir c.DirID, found []c.FoundGroup) map[c.FileID]memPart {
	own := map[c.FileID]bool{}
	for f, p := range l.parts {
		if p.FoundBy == c.GroupedByOwner {
			own[f], own[p.Lead] = true, true
		}
	}
	out := map[c.FileID]memPart{}
	for _, g := range found {
		named, ok := l.fileByKey[fileKey{dir, c.NameKey(g.Lead)}]
		if !ok {
			continue
		}
		lead := named
		if up := l.parts[named]; up.FoundBy == c.GroupedByOwner {
			lead = up.Lead
		}
		for _, p := range g.Parts {
			id, ok := l.fileByKey[fileKey{dir, c.NameKey(p.Name)}]
			if !ok || id == lead || own[id] || l.apart[groupKey{lead, id}] || l.apart[groupKey{named, id}] {
				continue
			}
			out[id] = memPart{Lead: lead, Role: p.Role, Label: p.Label, FoundBy: p.FoundBy}
		}
	}
	return out
}

func (l *Library) GroupFiles(_ context.Context, step c.StepID, lead c.FileID, files []c.FileID) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	return l.inStep(step, func() error {
		l.mu.Lock()
		defer l.mu.Unlock()
		all := c.GroupOf(lead, files)
		if err := l.oneFolder(all); err != nil {
			return err
		}
		rows := map[c.FileID]memPart{}
		for _, id := range all {
			rows[id] = memPart{Lead: lead, Role: c.PartOther, FoundBy: c.GroupedByOwner}
		}
		for f, p := range l.parts {
			if slices.Contains(all, f) || slices.Contains(all, p.Lead) {
				p.Lead, p.FoundBy = lead, c.GroupedByOwner
				rows[f] = p
			}
		}
		delete(rows, lead)
		if len(rows) >= c.MaxGroupFiles {
			return c.ErrBadGroup
		}
		delete(l.parts, lead)
		maps.Copy(l.parts, rows)
		return nil
	})
}

// oneFolder says the files are 2 to c.MaxGroupFiles, all known and all in
// one folder. The lock is held.
func (l *Library) oneFolder(files []c.FileID) error {
	for _, id := range files {
		if l.files[id] == nil {
			return c.ErrNoRow
		}
	}
	if len(files) < 2 || len(files) > c.MaxGroupFiles || slices.ContainsFunc(files, func(id c.FileID) bool { return l.files[id].Dir != l.files[files[0]].Dir }) {
		return c.ErrBadGroup
	}
	return nil
}

func (l *Library) Ungroup(_ context.Context, step c.StepID, files []c.FileID) (err error) {
	defer l.changes.Told(c.AreaFiles, &err)
	return l.inStep(step, func() error {
		l.mu.Lock()
		defer l.mu.Unlock()
		for f, p := range l.parts {
			if slices.Contains(files, f) || slices.Contains(files, p.Lead) {
				l.apart[groupKey{p.Lead, f}] = true
				delete(l.parts, f)
			}
		}
		return nil
	})
}

func (l *Library) FileGroups(_ context.Context, files []c.FileID) (map[c.FileID]c.FileGroup, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	groups := map[c.FileID]c.FileGroup{}
	leadOf := map[c.FileID]c.FileID{}
	for id, p := range l.parts {
		if l.standing(id) == nil {
			continue
		}
		f, g := l.files[id], groups[p.Lead]
		g.Lead = p.Lead
		g.Parts = append(g.Parts, c.GroupPart{File: id, Name: f.Name, Size: f.Size, Role: p.Role, Label: p.Label, FoundBy: p.FoundBy})
		groups[p.Lead] = g
		leadOf[id], leadOf[p.Lead] = p.Lead, p.Lead
	}
	out := map[c.FileID]c.FileGroup{}
	for _, id := range files {
		if lead, ok := leadOf[id]; ok {
			g := groups[lead]
			slices.SortFunc(g.Parts, func(a, b c.GroupPart) int { return cmp.Compare(c.NameKey(a.Name), c.NameKey(b.Name)) })
			out[id] = g
		}
	}
	return out, nil
}
