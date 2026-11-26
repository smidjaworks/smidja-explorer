package sources

import (
	"time"

	c "reflib/internal/contracts"
)

// Gap is the longest time between two files of one batch (ADR 0043).
const Gap = 10 * time.Minute

// Split groups files into batches. The items come in order of creation
// time; a new batch starts after a gap of more than gap, when the site
// changes from one known site to another, or when the folder changes. A
// file with no known site joins the batch it falls in. A file of a
// labelled batch stays where it is: it is in no group and ends the run
// around it, so a labelled batch is never split or merged.
func Split(items []c.BatchItem, gap time.Duration) []c.BatchGroup {
	var groups []c.BatchGroup
	var cur *c.BatchGroup
	var last time.Time
	for _, it := range items {
		if it.Labelled {
			cur = nil
			continue
		}
		if cur == nil || breaks(cur, it, last, gap) {
			groups = append(groups, c.BatchGroup{Dir: it.Dir, StartedAt: it.Created})
			cur = &groups[len(groups)-1]
		}
		cur.Files = append(cur.Files, it.File)
		cur.EndedAt = it.Created
		if cur.Site == "" {
			cur.Site = it.Site
		}
		last = it.Created
	}
	return groups
}

// breaks says whether it starts a new batch after the group cur, whose
// last file was created at last.
func breaks(cur *c.BatchGroup, it c.BatchItem, last time.Time, gap time.Duration) bool {
	return it.Created.Sub(last) > gap || it.Dir != cur.Dir ||
		(it.Site != "" && cur.Site != "" && it.Site != cur.Site)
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
