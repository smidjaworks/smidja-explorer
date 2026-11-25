package main

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	c "reflib/internal/contracts"
)

// tally is what became of each image after the backlog.
type tally struct {
	thumbs, failed, none, missing int
	reasons                       map[string]int
	lost                          []string // names of images with neither, the first few
}

// verify checks that no job was lost: every image the backlog was given
// has its thumbnail of the current version or a recorded failure, and the
// queue holds nothing more.
func (m *measurer) verify(ctx context.Context) error {
	t := tally{reasons: map[string]int{}}
	for start := 0; start < len(m.files); start += 1000 {
		if err := m.check(ctx, m.files[start:min(start+1000, len(m.files))], &t); err != nil {
			return err
		}
	}
	counts, err := m.h.lib.CountJobs(ctx, c.JobThumbnail)
	if err != nil {
		return err
	}
	m.rep.keep("verify", map[string]any{
		"jobsBefore": m.jobs, "thumbnails": t.thumbs, "failed": t.failed, "noThumbnailFormat": t.none,
		"lost": t.missing, "reasons": t.reasons, "pending": counts.Pending, "running": counts.Running, "failedJobs": counts.Failed,
	})
	ok := t.missing == 0 && counts.Pending+counts.Running == 0 && counts.Failed == t.failed &&
		t.thumbs+t.failed+t.none == len(m.files) && len(m.rep.Kills) == m.o.kills
	verdict := Pass
	if !ok {
		verdict = Fail
	}
	m.rep.add(Row{
		Measure: fmt.Sprintf("Killing the worker mid-backlog (%d times)", len(m.rep.Kills)), Target: "no job lost",
		Measured: fmt.Sprintf("%d jobs before; after: %d thumbnails + %d failures (%s), %d without either, %d pending",
			m.jobs, t.thumbs, t.failed, reasons(t.reasons), t.missing, counts.Pending+counts.Running),
		Verdict: verdict, Note: lostNote(t),
	})
	return nil
}

// check sorts a chunk of images into the tally.
func (m *measurer) check(ctx context.Context, files []c.File, t *tally) error {
	failed, err := m.h.lib.FailedOf(ctx, c.JobThumbnail, idsOf(files))
	if err != nil {
		return err
	}
	for _, f := range files {
		version := m.h.core.Thumbs.Version(f)
		if version == "" {
			t.none++
			continue
		}
		stored, ok, err := m.h.thumbs.StoredVersion(ctx, f.ID, c.ThumbNormal)
		switch {
		case err != nil:
			return err
		case ok && stored == version:
			t.thumbs++
		case failed[f.ID] != "":
			t.failed++
			t.reasons[failed[f.ID]]++
		default:
			t.missing++
			if len(t.lost) < 10 {
				t.lost = append(t.lost, f.Name)
			}
		}
	}
	return nil
}

func idsOf(files []c.File) []c.FileID {
	ids := make([]c.FileID, len(files))
	for i, f := range files {
		ids[i] = f.ID
	}
	return ids
}

// reasons writes the failures by reason.
func reasons(by map[string]int) string {
	if len(by) == 0 {
		return "none"
	}
	parts := []string{}
	for _, r := range slices.Sorted(maps.Keys(by)) {
		parts = append(parts, fmt.Sprintf("%d %s", by[r], r))
	}
	return strings.Join(parts, ", ")
}

func lostNote(t tally) string {
	if len(t.lost) == 0 {
		return "every image has its thumbnail or a recorded failure; the synthetic library breaks one file in a thousand on purpose"
	}
	return "images with neither: " + strings.Join(t.lost, ", ")
}
