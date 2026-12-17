package memlib

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"strings"

	"reflib/internal/conv"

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
type groupKey = c.GroupLink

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
		out[groupKey{Lead: p.Lead, File: f}] = p
	}
	return out
}

// setPart puts a row back, or takes it out while its lead is still the
// key's: the part may have its other lead by then, in any order of the rows.
func setPart(l *Library, k groupKey, v *memPart) {
	if v != nil {
		l.parts[k.File] = *v
	} else if l.parts[k.File].Lead == k.Lead {
		delete(l.parts, k.File)
	}
}

// dropGroupFile drops what is kept of a file whose row goes.
func (l *Library) dropGroupFile(id c.FileID) {
	maps.DeleteFunc(l.parts, func(f c.FileID, p memPart) bool { return f == id || p.Lead == id })
	maps.DeleteFunc(l.apart, func(k groupKey, _ bool) bool { return k.File == id || k.Lead == id })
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
	own := c.OwnGroups{LeadOf: map[c.FileID]c.FileID{}, Held: map[c.FileID]bool{}, Apart: l.apart}
	for f, p := range l.parts {
		if p.FoundBy != c.GroupedByOwner {
			continue
		}
		own.Held[f], own.Held[p.Lead] = true, true
		if l.standing(f) != nil {
			own.LeadOf[f] = p.Lead
		}
	}
	ids := map[string]c.FileID{}
	for k, id := range l.fileByKey {
		if k.dir == dir {
			ids[k.name] = id
		}
	}
	out := map[c.FileID]memPart{}
	for id, p := range c.PlaceParts(found, ids, own) {
		out[id] = memPart{Lead: p.Lead, Role: p.Role, Label: p.Label, FoundBy: p.FoundBy}
	}
	return out
}

// namedParts are the parts with their names, as the rules both stores
// share take them. The lock is held.
func (l *Library) namedParts() []c.NamedPart {
	out := make([]c.NamedPart, 0, len(l.parts))
	for f, p := range l.parts {
		out = append(out, c.NamedPart{GroupLink: groupKey{Lead: p.Lead, File: f}, Name: l.files[f].Name})
	}
	return out
}

// moveGroups gives into the place from has in the file groups, as
// sqlitelib's moveGroups. The lock is held.
func (l *Library) moveGroups(from, into c.FileID) {
	if p, ok := l.parts[from]; ok && l.parts[into].FoundBy != c.GroupedByOwner {
		delete(l.parts, from)
		delete(l.parts, into)
		if p.Lead != into {
			l.parts[into] = p
		}
	}
	for f, p := range l.parts {
		if p.Lead == from && f != into {
			p.Lead = into
			l.parts[f] = p
		}
	}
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
		for _, f := range c.GoesAlong(conv.Set(all), l.namedParts()) {
			p := l.parts[f]
			p.Lead, p.FoundBy = lead, c.GroupedByOwner
			rows[f] = p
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
		apart, follow := c.TakenOut(conv.Set(files), l.namedParts())
		for _, k := range apart {
			l.apart[k] = true
			delete(l.parts, k.File)
		}
		for _, k := range follow {
			p := l.parts[k.File]
			p.Lead = k.Lead
			l.parts[k.File] = p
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
