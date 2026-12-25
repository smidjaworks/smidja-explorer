package memlib

import (
	"context"
	"slices"
	"time"

	c "reflib/internal/contracts"
)

// standInJobs are the kinds of job a stand-in feeds (ADR 0056).
var standInJobs = []c.JobKind{c.JobThumbnail, c.JobDescribe}

// ofExts says whether a file's extension is one of exts.
func (l *Library) ofExts(id c.FileID, exts []string) bool {
	f := l.files[id]
	return f != nil && slices.Contains(exts, c.FileExt(f.Name))
}

func (l *Library) RetryFailedByExtension(_ context.Context, exts []string) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, j := range l.jobs {
		if j.State == c.JobFailed && slices.Contains(standInJobs, j.Kind) && l.ofExts(j.File, exts) {
			j.State, j.Attempts, j.LastError = c.JobPending, 0, ""
			j.NotBefore, j.Suspect, j.Aside = time.Time{}, false, false
			n++
		}
	}
	for id, f := range l.files {
		if l.ofExts(id, exts) {
			f.Probed = false
		}
	}
	return n, nil
}

func (l *Library) SetKindByExtension(_ context.Context, exts []string, kind c.MediaKind) (n int, err error) {
	if len(exts) == 0 {
		return 0, nil
	}
	defer l.changes.Told(c.AreaFiles, &err)
	l.mu.Lock()
	defer l.mu.Unlock()
	for id, f := range l.files {
		if f.Kind != kind && l.ofExts(id, exts) {
			f.Kind = kind
			n++
		}
	}
	return n, nil
}

func (l *Library) DropDescribedByExtension(_ context.Context, exts []string) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	dropped := map[c.FileID]bool{}
	l.evidence = slices.DeleteFunc(l.evidence, func(e c.Evidence) bool {
		drop := slices.Contains(c.DescribedProducers, e.Producer) && l.ofExts(e.File, exts)
		if drop {
			dropped[e.File] = true
		}
		return drop
	})
	files := make([]c.FileID, 0, len(dropped))
	for f := range dropped {
		files = append(files, f)
		l.staleVectors[f] = true
	}
	slices.Sort(files)
	l.markDue(false, files...)
	return len(files), nil
}
