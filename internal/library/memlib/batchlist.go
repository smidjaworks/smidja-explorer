package memlib

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"reflib/internal/tagkey"

	c "reflib/internal/contracts"
)

// ---- the list of batches (design board 52) ----

func (l *Library) BatchList(_ context.Context, q c.BatchQuery) ([]c.Batch, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	all := l.pickedBatches(q)
	slices.SortFunc(all, func(a, b c.Batch) int { return l.compareBatches(a, b, q) })
	start := min(max(q.Offset, 0), len(all))
	end := len(all)
	if q.Limit > 0 {
		end = min(start+q.Limit, len(all))
	}
	return all[start:end], nil
}

func (l *Library) BatchBriefs(_ context.Context, q c.BatchQuery) ([]c.BatchBrief, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.BatchBrief{}
	for _, b := range l.pickedBatches(q) {
		out = append(out, c.BatchBrief{Site: b.Site, StartedAt: b.StartedAt})
	}
	return out, nil
}

// pickedBatches are the batches with files on disk in a library folder
// that q picks, in no order. The caller holds mu.
func (l *Library) pickedBatches(q c.BatchQuery) []c.Batch {
	out := []c.Batch{}
	for id := range l.batches {
		if b := l.libraryBatch(id); b.FileCount > 0 && l.picks(q, b) {
			out = append(out, b)
		}
	}
	return out
}

// picks says whether q picks a batch. The caller holds mu.
func (l *Library) picks(q c.BatchQuery, b c.Batch) bool {
	switch {
	case q.Find != "" && !l.found(q, b):
		return false
	case q.Site == c.SiteUnknown && b.Site != "":
		return false
	case q.Site != "" && q.Site != c.SiteUnknown && b.Site != q.Site:
		return false
	case !q.From.IsZero() && b.StartedAt.Before(q.From):
		return false
	default:
		return q.To.IsZero() || b.StartedAt.Before(q.To)
	}
}

// found says whether the find of q is in a batch's label, its folder's
// path when it has no label, or its site. The caller holds mu.
func (l *Library) found(q c.BatchQuery, b c.Batch) bool {
	if strings.Contains(tagkey.Fold(b.Label), q.Find) || slices.Contains(q.FindSites, b.Site) {
		return true
	}
	return b.Label == "" && strings.Contains(tagkey.Fold(l.dirPath(b.Dir)), q.Find)
}

// dirPath is a folder's path; empty when it is gone. The caller holds mu.
func (l *Library) dirPath(id c.DirID) string {
	if d, ok := l.dirs[id]; ok {
		return d.Path
	}
	return ""
}

// compareBatches orders two batches as q sorts them: its key, then the
// start and the ID the same way round. The caller holds mu.
func (l *Library) compareBatches(a, b c.Batch, q c.BatchQuery) int {
	by := 0
	switch q.Order {
	case c.BatchBySite:
		if none := cmp.Compare(boolInt(a.Site == ""), boolInt(b.Site == "")); none != 0 {
			return none
		}
		by = cmp.Compare(a.Site, b.Site)
	case c.BatchByFiles:
		by = cmp.Compare(a.FileCount, b.FileCount)
	case c.BatchByName:
		by = cmp.Compare(l.batchName(a), l.batchName(b))
	}
	if by == 0 {
		by = a.StartedAt.Compare(b.StartedAt)
	}
	if by == 0 {
		by = cmp.Compare(a.ID, b.ID)
	}
	if !q.Ascending {
		return -by
	}
	return by
}

// batchName is what a list sorted by name sorts on: the label, else the
// folder's path, folded. The caller holds mu.
func (l *Library) batchName(b c.Batch) string {
	if b.Label != "" {
		return tagkey.Fold(b.Label)
	}
	return tagkey.Fold(l.dirPath(b.Dir))
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func (l *Library) BatchPictures(_ context.Context, ids []c.BatchID, per int) (map[c.BatchID][]c.FileID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	wanted := map[c.BatchID]bool{}
	for _, id := range ids {
		wanted[id] = true
	}
	found := map[c.BatchID][]*c.File{}
	for f, b := range l.inBatch {
		fl := l.files[f]
		if wanted[b] && fl.Kind == c.KindImage && l.inLibrary(f) && !fl.Missing && fl.DeletedAt.IsZero() {
			found[b] = append(found[b], fl)
		}
	}
	out := map[c.BatchID][]c.FileID{}
	for b, files := range found {
		slices.SortFunc(files, func(x, y *c.File) int {
			return cmp.Or(x.CreatedAt.Compare(y.CreatedAt), cmp.Compare(x.ID, y.ID))
		})
		for _, f := range files[:min(per, len(files))] {
			out[b] = append(out[b], f.ID)
		}
	}
	return out, nil
}
