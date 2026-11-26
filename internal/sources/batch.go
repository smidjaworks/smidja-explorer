package sources

import (
	"cmp"
	"slices"
	"time"

	c "reflib/internal/contracts"
)

// Gap is the longest time between two files of one batch (ADR 0043).
const Gap = 10 * time.Minute

// Split groups files into batches. The items come in order of creation
// time. The files of each folder are grouped apart, so files of other
// folders saved in between never split a batch; within a folder a new
// batch starts after a gap of more than gap, or when the site changes from
// one known site to another. A file with no known site joins the batch it
// falls in. A file of a labelled batch stays where it is: it is in no group
// and ends the run around it, so a labelled batch is never split or merged.
// The groups come in order of their first file.
func Split(items []c.BatchItem, gap time.Duration) []c.BatchGroup {
	var groups []c.BatchGroup
	for _, run := range byFolder(items) {
		groups = append(groups, splitFolder(run, gap)...)
	}
	slices.SortStableFunc(groups, func(a, b c.BatchGroup) int {
		return cmp.Or(a.StartedAt.Compare(b.StartedAt), cmp.Compare(a.Files[0], b.Files[0]))
	})
	return groups
}

// byFolder parts the items by folder, keeping their order within each.
func byFolder(items []c.BatchItem) [][]c.BatchItem {
	index := map[c.DirID]int{}
	var out [][]c.BatchItem
	for _, it := range items {
		i, ok := index[it.Dir]
		if !ok {
			i = len(out)
			index[it.Dir] = i
			out = append(out, nil)
		}
		out[i] = append(out[i], it)
	}
	return out
}

// splitFolder groups the files of one folder, in order of creation time.
func splitFolder(items []c.BatchItem, gap time.Duration) []c.BatchGroup {
	var groups []c.BatchGroup
	var cur *c.BatchGroup
	for _, it := range items {
		if it.Labelled {
			cur = nil
			continue
		}
		if cur == nil || breaks(cur, it, gap) {
			groups = append(groups, c.BatchGroup{Dir: it.Dir, StartedAt: it.Created})
			cur = &groups[len(groups)-1]
		}
		cur.Files = append(cur.Files, it.File)
		cur.EndedAt = it.Created
		if cur.Site == "" {
			cur.Site = it.Site
		}
	}
	return groups
}

// breaks says whether it starts a new batch after the group cur of the
// same folder: after a gap, or at a change from one known site to another.
func breaks(cur *c.BatchGroup, it c.BatchItem, gap time.Duration) bool {
	return it.Created.Sub(cur.EndedAt) > gap || (it.Site != "" && cur.Site != "" && it.Site != cur.Site)
}

// Assign gives each group the batch most of its files were in before, so
// a batch keeps its ID when a grouping leaves it as it was or only adds to
// it. A batch goes to one group at most, the first that has the most of
// it; a tie goes to the lower ID. It returns the batches the items were
// in, which the groups replace.
func Assign(groups []c.BatchGroup, items []c.BatchItem) (scope []c.BatchID) {
	was := map[c.FileID]c.BatchID{}
	seen := map[c.BatchID]bool{}
	for _, it := range items {
		if it.Batch != 0 && !it.Labelled {
			was[it.File] = it.Batch
			if !seen[it.Batch] {
				seen[it.Batch] = true
				scope = append(scope, it.Batch)
			}
		}
	}
	taken := map[c.BatchID]bool{}
	for i := range groups {
		groups[i].ID = mostOf(groups[i].Files, was, taken)
		taken[groups[i].ID] = true
	}
	return scope
}

// mostOf is the batch not yet taken that most of the files were in, or 0.
func mostOf(files []c.FileID, was map[c.FileID]c.BatchID, taken map[c.BatchID]bool) c.BatchID {
	count := map[c.BatchID]int{}
	best := c.BatchID(0)
	for _, f := range files {
		b := was[f]
		if b == 0 || taken[b] {
			continue
		}
		count[b]++
		if count[b] > count[best] || (count[b] == count[best] && b < best) {
			best = b
		}
	}
	return best
}
