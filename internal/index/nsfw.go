package index

import (
	"context"
	"path/filepath"
	"slices"
	"strings"

	c "reflib/internal/contracts"
)

// A folder marked NSFW that was renamed or moved outside the app (ADR
// 0079): the store knows folders by their path, so the folder comes as a
// new one without the mark, and its files would show. A folder listed for
// the first time is compared with the marked folders by a few of its files,
// and takes the mark of the one it was before its files are written. Only
// names, sizes and times are read, never a file's content, and nothing at
// all while no folder is marked.

// twinSample is how many files of a new folder are looked for among those
// of the marked folders.
const twinSample = 20

// carryMark gives a folder listed for the first time the mark of the marked
// folder it was, when that one is no longer on the disk.
func (s *Scanner) carryMark(ctx context.Context, dir c.Dir, files []c.ScanEntry) error {
	if !dir.ListedAt.IsZero() || dir.NsfwBy != 0 || len(files) == 0 {
		return nil
	}
	marked, err := s.Store.NsfwDirs(ctx)
	if err != nil || len(marked) == 0 {
		return err
	}
	was, err := s.wasIn(ctx, sampleOf(files))
	if err != nil || was.NsfwBy == 0 {
		return err
	}
	at := slices.IndexFunc(marked, func(d c.Dir) bool { return d.ID == was.NsfwBy })
	if at < 0 {
		return nil
	}
	now, err := s.Store.EnsureDir(ctx, markedAt(marked[at].Path, was.Path, dir.Path))
	if err != nil {
		return err
	}
	if err := s.Store.SetDirsNsfw(ctx, 0, []c.DirID{now.ID}, true); err != nil {
		return err
	}
	if s.Marked != nil {
		s.Marked()
	}
	return nil
}

// sampleOf are the files a folder is known by: the first that are not
// empty. An empty file says nothing of where it was.
func sampleOf(files []c.ScanEntry) []c.ScanEntry {
	out := make([]c.ScanEntry, 0, twinSample)
	for _, f := range files {
		if f.Size > 0 && len(out) < twinSample {
			out = append(out, f)
		}
	}
	return out
}

// wasIn is the folder that counted as NSFW and held at least half of the
// files, and is gone from the disk; the zero Dir when there is none. One
// that still stands was copied, not renamed.
func (s *Scanner) wasIn(ctx context.Context, sample []c.ScanEntry) (c.Dir, error) {
	if len(sample) == 0 {
		return c.Dir{}, nil
	}
	twins, err := s.Store.NsfwTwins(ctx, sample)
	if err != nil {
		return c.Dir{}, err
	}
	slices.SortStableFunc(twins, func(a, b c.NsfwTwin) int { return b.Files - a.Files })
	for _, t := range twins {
		if 2*t.Files >= len(sample) && !s.exists(ctx, t.Dir.Path) {
			return t.Dir, nil
		}
	}
	return c.Dir{}, nil
}

// markedAt is the folder that was marked, where it is now: the folder was
// was below it, and is now. The names below the marked folder that stayed
// are taken off the new path; when one of them changed too, the folder
// found takes the mark itself.
func markedAt(marked, was, now string) string {
	at := now
	for was = c.CleanDirPath(was); c.PathKey(was) != c.PathKey(marked); was = filepath.Dir(was) {
		if !strings.EqualFold(filepath.Base(was), filepath.Base(at)) || filepath.Dir(was) == was {
			return now
		}
		at = filepath.Dir(at)
	}
	return at
}

// carryToNew looks at once into the subfolders a listing found new, when
// one that is gone was marked or held a marked one: a folder renamed is
// hidden before its new name shows, not when it is first opened.
func (s *Scanner) carryToNew(ctx context.Context, dir c.Dir, rows []c.Dir, onDisk map[string]bool) error {
	if dir.NsfwBy != 0 || !slices.ContainsFunc(rows, isNew) {
		return nil
	}
	marked, err := s.Store.NsfwDirs(ctx)
	if err != nil || len(marked) == 0 {
		return err
	}
	gone, err := s.goneDirs(ctx, dir.ID, onDisk)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(marked, func(m c.Dir) bool { return c.BelowAny(m.Path, gone) }) {
		return nil
	}
	for _, d := range rows {
		if !isNew(d) {
			continue
		}
		listing, err := s.Files.List(ctx, d.Path)
		if err != nil {
			continue // it cannot be read now: its own listing looks again
		}
		files, _, _ := sortListing(listing)
		if err := s.carryMark(ctx, d, files); err != nil {
			return err
		}
	}
	return nil
}

// isNew says a folder was never listed.
func isNew(d c.Dir) bool { return d.ListedAt.IsZero() }
