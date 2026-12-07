package app

import (
	"context"
	"log"
	"slices"

	"reflib/internal/api"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// What the merge tells its line of the Queue beyond the files due (board
// 61): what a chunk updates, and how many suggestions a pass adds. Both
// take reads of their own, made only when the merge has a line.

// save stores a chunk's merges and returns the files whose suggestions or
// items changed. With a line, it counts there the suggestions they added:
// the tags suggested on a file after that were not before.
func (m *Merge) save(ctx context.Context, files []c.FileID, out []c.MergeOutput) ([]c.FileID, error) {
	if m.Line == nil {
		return m.lib.SaveMerges(ctx, out)
	}
	before, err := m.lib.SuggestedTagsOf(ctx, files)
	if err != nil {
		return nil, err
	}
	changed, err := m.lib.SaveMerges(ctx, out)
	if err != nil || len(changed) == 0 {
		return changed, err
	}
	after, err := m.lib.SuggestedTagsOf(ctx, changed)
	if err != nil {
		log.Printf("merge: the new suggestions: %v", err) // stored all the same; only the count is lost
		return changed, nil
	}
	m.Line.Made(addedTags(before, after))
	return changed, nil
}

// addedTags counts the tags of after that before did not have, file by
// file.
func addedTags(before, after map[c.FileID][]c.TagID) int {
	n := 0
	for f, tags := range after {
		for _, t := range tags {
			if !slices.Contains(before[f], t) {
				n++
			}
		}
	}
	return n
}

// updating says on the line what a chunk updates: the suggestions in the
// folder most of its files are in, from the new tags of a model when a
// tagger's evidence is the newest the chunk has. A folder that cannot be
// read leaves the line as it is.
func (m *Merge) updating(ctx context.Context, inputs []c.MergeInput) {
	if m.Line == nil || len(inputs) == 0 {
		return
	}
	path, err := mostIn(ctx, m.lib, conv.Map(inputs, func(in c.MergeInput) c.FileID { return in.File }))
	if err != nil || path == "" {
		return
	}
	now := api.JobNow{Code: api.NowFolder, Path: path}
	if model := newestTagger(inputs); model != "" {
		now.Code, now.Model = api.NowFromModel, model
	}
	m.Line.Set(func(st *api.JobStatus) { st.Now = now })
}

// mostIn is the path of the folder most of the files are in, the first
// one's on a tie; "" for none.
func mostIn(ctx context.Context, lib c.FileLookup, files []c.FileID) (string, error) {
	rows, err := lib.Files(ctx, files)
	if err != nil {
		return "", err
	}
	count := map[c.DirID]int{}
	var best c.DirID
	for _, f := range rows {
		count[f.Dir]++
		if count[f.Dir] > count[best] {
			best = f.Dir
		}
	}
	if best == 0 {
		return "", nil
	}
	d, err := lib.Dir(ctx, best)
	return d.Path, err
}

// newestTagger is the model of the newest piece of evidence of the
// inputs when a tagger wrote it: the new tags that made them due; ""
// otherwise.
func newestTagger(inputs []c.MergeInput) string {
	var newest c.Evidence
	for _, in := range inputs {
		for _, e := range in.Evidence {
			if e.CreatedAt.After(newest.CreatedAt) {
				newest = e
			}
		}
	}
	if newest.Producer != c.ProducerTagger {
		return ""
	}
	return newest.Model
}
