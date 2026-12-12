package memlib

import (
	"context"
	"maps"
	"path/filepath"
	"slices"
	"sort"

	"reflib/internal/tagkey"

	c "reflib/internal/contracts"
)

// Files and folders marked NSFW (ADR 0079), as sqlitelib's nsfw.go reads
// them.

// seedNsfw puts the tag NSFW in a new library, as the migration does.
func (l *Library) seedNsfw() {
	l.nextTag++
	l.tags[l.nextTag] = c.Tag{ID: l.nextTag, Type: c.TagMeta, Name: c.NsfwName, Media: c.TagForAny, Builtin: c.TagNsfw}
}

// nsfwTag is the tag NSFW. The lock is held.
func (l *Library) nsfwTag() c.TagID {
	for id, t := range l.tags {
		if t.Builtin == c.TagNsfw {
			return id
		}
	}
	return 0
}

// builtinNamed is the tag that comes with the app and has the name key.
// The lock is held.
func (l *Library) builtinNamed(key string) (c.TagID, bool) {
	for id, t := range l.tags {
		if t.Builtin != "" && tagkey.Fold(t.Name) == key {
			return id, true
		}
	}
	return 0, false
}

// nsfwBy is the nearest folder marked NSFW at or above the folder; 0 for
// none. The lock is held.
func (l *Library) nsfwBy(id c.DirID) c.DirID {
	for id != 0 {
		d := l.dirs[id]
		if d == nil {
			return 0
		}
		if d.Nsfw {
			return id
		}
		id = d.Parent
	}
	return 0
}

// nsfwOf says why a stored file counts as NSFW. The lock is held.
func (l *Library) nsfwOf(f *c.File) c.FileNsfw {
	a, ok := l.assigned[f.ID][l.nsfwTag()]
	return c.FileNsfw{Own: ok && a.State == c.TagConfirmed, By: l.nsfwBy(f.Dir)}
}

// choice says whether n takes a file or a folder that counts, or does not.
func choice(n c.NsfwChoice, counts bool) bool {
	switch n {
	case c.NsfwHide:
		return !counts
	case c.NsfwOnly:
		return counts
	}
	return true
}

// takes says whether n takes a stored file. The lock is held.
func (l *Library) takes(n c.NsfwChoice, f *c.File) bool {
	return n == c.NsfwAll || choice(n, l.nsfwOf(f).Counts())
}

// countedAs is counted for the files n takes. The lock is held.
func (l *Library) countedAs(id c.FileID, n c.NsfwChoice) bool {
	return l.counted(id) && l.takes(n, l.files[id])
}

func (l *Library) NsfwTag(context.Context) (c.TagID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if id := l.nsfwTag(); id != 0 {
		return id, nil
	}
	return 0, c.ErrNoRow
}

func (l *Library) setDirsNsfw(ids []c.DirID, on bool) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, id := range ids {
		if l.dirs[id] == nil {
			return c.ErrNoRow
		}
	}
	for _, id := range ids {
		l.dirs[id].Nsfw = on
	}
	return nil
}

func (l *Library) NsfwDirs(context.Context) ([]c.Dir, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.Dir{}
	for _, d := range l.dirs {
		if d.Nsfw {
			out = append(out, l.view(d))
		}
	}
	sort.Slice(out, func(i, j int) bool { return c.PathKey(out[i].Path) < c.PathKey(out[j].Path) })
	return out, nil
}

func (l *Library) NsfwOf(_ context.Context, files []c.FileID) (map[c.FileID]c.FileNsfw, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := map[c.FileID]c.FileNsfw{}
	for _, id := range files {
		f := l.files[id]
		if f == nil {
			continue
		}
		if n := l.nsfwOf(f); n.Counts() {
			out[id] = n
		}
	}
	return out, nil
}

func (l *Library) NsfwAt(ctx context.Context, paths []string) (map[string]bool, error) {
	marked, err := l.NsfwDirs(ctx)
	if err != nil {
		return nil, err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	tagged := map[string]bool{}
	for _, f := range l.files {
		if l.nsfwOf(f).Own {
			tagged[c.PathKey(filepath.Join(l.view(l.dirs[f.Dir]).Path, f.Name))] = true
		}
	}
	out := map[string]bool{}
	for _, p := range paths {
		if tagged[c.PathKey(p)] || c.BelowAny(p, marked) {
			out[p] = true
		}
	}
	return out, nil
}

func (l *Library) NsfwTwins(_ context.Context, entries []c.ScanEntry) ([]c.NsfwTwin, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	count := map[c.DirID]int{}
	for _, e := range entries {
		for _, f := range l.files {
			if c.NameKey(f.Name) == c.NameKey(e.Name) && f.Size == e.Size && f.ModifiedAt.Equal(e.ModifiedAt) && l.nsfwBy(f.Dir) != 0 {
				count[f.Dir]++
			}
		}
	}
	out := []c.NsfwTwin{}
	for _, id := range slices.Sorted(maps.Keys(count)) {
		out = append(out, c.NsfwTwin{Dir: l.view(l.dirs[id]), Files: count[id]})
	}
	return out, nil
}

// goneNsfw says whether a file is missing and counted: by its own mark, or
// by a folder that is missing too. The lock is held.
func (l *Library) goneNsfw(f *c.File) bool {
	if !f.Missing || !f.DeletedAt.IsZero() || f.Size == 0 {
		return false
	}
	n := l.nsfwOf(f)
	return n.Own || (n.By != 0 && l.dirs[f.Dir].Missing)
}

// keepNsfw marks the new files that the missing ones counted may have
// become: the same size and modified time, at a place that does not count.
// The lock is held.
func (l *Library) keepNsfw(added []c.FileID) {
	var gone []*c.File
	for _, f := range l.files {
		if l.goneNsfw(f) {
			gone = append(gone, f)
		}
	}
	for _, id := range added {
		f := l.files[id]
		if l.nsfwBy(f.Dir) != 0 {
			continue
		}
		if slices.ContainsFunc(gone, func(o *c.File) bool { return o.Size == f.Size && o.ModifiedAt.Equal(f.ModifiedAt) }) {
			l.giveNsfw(id)
		}
	}
}

// keepNsfwOnGone is keepNsfw for every new file not read yet. The lock is
// held.
func (l *Library) keepNsfwOnGone() {
	var added []c.FileID
	for id := range l.fresh {
		if f := l.files[id]; f != nil && f.MD5 == "" && !f.Missing && f.DeletedAt.IsZero() {
			added = append(added, id)
		}
	}
	l.keepNsfw(added)
}

// giveNsfw confirms the tag on a file that has it at most suggested. The
// lock is held.
func (l *Library) giveNsfw(id c.FileID) {
	tag := l.nsfwTag()
	if a, ok := l.assigned[id][tag]; ok && a.State != c.TagSuggested {
		return
	}
	if l.assigned[id] == nil {
		l.assigned[id] = map[c.TagID]c.TagAssignment{}
	}
	l.assigned[id][tag] = c.TagAssignment{
		File: id, Tag: tag, State: c.TagConfirmed, Confidence: 1, Producers: []string{c.ProducerManual}, UpdatedAt: l.Clock(),
	}
}

// nsfwArea is AreaFiles when one of the tags is the app's NSFW.
func (l *Library) nsfwArea(tags ...c.TagID) c.Area {
	l.mu.Lock()
	defer l.mu.Unlock()
	if slices.Contains(tags, l.nsfwTag()) {
		return c.AreaFiles
	}
	return 0
}
