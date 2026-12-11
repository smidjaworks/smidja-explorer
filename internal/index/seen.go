package index

import (
	"context"
	"path/filepath"

	c "reflib/internal/contracts"
)

// The changes a listing of a library folder finds that the app did not
// make (ADR 0050 §12). The listing compares the disk with what the store
// had listed: the difference is what another program did since. The file
// log leaves out what the app did itself.

// tellSeen tells Seen what one folder's listing found changed, seen as
// seenIn gives it, for a library folder; for a folder outside every
// library only the files it forgot (forget). A folder never listed before has nothing to
// compare with: a walk's first listing of it tells nothing, but a
// watch's tells every file as appeared, since the watch saw the folder
// come.
func (s *Scanner) tellSeen(ctx context.Context, dir c.Dir, seen, forgotten []c.Seen) {
	if s.Seen == nil {
		return
	}
	if !dir.Library {
		if len(forgotten) > 0 {
			s.Seen(ctx, forgotten)
		}
		return
	}
	if dir.ListedAt.IsZero() && c.SeenHow(ctx) != c.SeenByWatch {
		return
	}
	if len(seen) > 0 {
		s.Seen(ctx, seen)
	}
}

// seenIn is what differs between a folder's files as the store listed
// them and as the disk lists them now, in the order: on disk, then gone,
// then the subfolders gone, each one entry.
func seenIn(path string, state []c.ScanKnown, files []c.ScanEntry, goneDirs []c.Dir) []c.Seen {
	was := make(map[string]c.ScanKnown, len(state))
	for _, k := range state {
		was[c.NameKey(k.Name)] = k
	}
	var out []c.Seen
	onDisk := make(map[string]bool, len(files))
	for _, e := range files {
		key := c.NameKey(e.Name)
		onDisk[key] = true
		if seen, ok := seenOf(was[key], e); ok {
			seen.Path = filepath.Join(path, e.Name)
			out = append(out, seen)
		}
	}
	for _, k := range state {
		if !k.Missing && !k.Deleted && !onDisk[c.NameKey(k.Name)] {
			out = append(out, c.Seen{Op: c.SeenGone, Path: filepath.Join(path, k.Name)})
		}
	}
	for _, d := range goneDirs {
		out = append(out, c.Seen{Op: c.SeenGone, Path: d.Path})
	}
	return out
}

// seenOf is the change of one file on disk against its row, the zero
// value for none; false when nothing changed.
func seenOf(k c.ScanKnown, e c.ScanEntry) (c.Seen, bool) {
	switch {
	case k.ID == 0:
		return c.Seen{Op: c.SeenAppeared, Size: e.Size}, true
	case k.Missing || k.Deleted:
		return c.Seen{Op: c.SeenBack, Size: e.Size}, true
	case k.Size != e.Size || !k.ModifiedAt.Equal(e.ModifiedAt):
		return c.Seen{Op: c.SeenChanged, Size: e.Size, Was: k.Size}, true
	}
	return c.Seen{}, false
}

// onDiskOf is the names of the files the store lists on disk, as
// FileNames gives them: not missing, not deleted.
func onDiskOf(state []c.ScanKnown) []c.FileName {
	out := make([]c.FileName, 0, len(state))
	for _, k := range state {
		if !k.Missing && !k.Deleted {
			out = append(out, c.FileName{ID: k.ID, Name: k.Name})
		}
	}
	return out
}
