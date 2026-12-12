package sequencing

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/conv"
	"reflib/internal/tagkey"

	c "reflib/internal/contracts"
)

// The Sequences tab (ADR 0061 §4, board 125): every suggested sequence of
// the library, the surest first, found, filtered and sorted as the
// duplicates' list (board 50), a page at a time.

// The size of a page of suggestions.
const (
	sequencePage    = 20
	sequencePageMax = 100
)

// listedSequence is a suggestion with what the list sorts and finds it by.
type listedSequence struct {
	seq    c.Sequence
	folder string // the path of its first step's folder
}

// Suggested lists a page of the suggested sequences the query keeps, in
// its order, with the folders that have one.
func (s *SequenceService) Suggested(ctx context.Context, q api.SequenceQuery, offset, limit int) (api.SuggestedPage, error) {
	all, err := s.core.listedSequences(ctx)
	if err != nil {
		return api.SuggestedPage{}, sequenceError(err)
	}
	kept := filterSequences(all, q)
	sortSequences(kept, q)
	page := conv.Window(kept, offset, conv.Limit(limit, sequencePage, sequencePageMax))
	out := api.SuggestedPage{
		Groups: make([]api.SuggestedSequence, 0, len(page)), Total: len(kept), All: len(all), Folders: foldersOf(all),
	}
	for _, l := range page {
		seq, err := s.core.sequenceOut(ctx, l.seq)
		if err != nil {
			return api.SuggestedPage{}, apierr.Store(err, apierr.FileUnknown())
		}
		out.Groups = append(out.Groups, api.SuggestedSequence{Sequence: seq, Folder: l.folder, Sure: sureOf(l.seq)})
	}
	return out, nil
}

// SuggestedCount is how many suggested sequences there are, as the list
// has them: the sidebar's count.
func (s *SequenceService) SuggestedCount() (int, error) {
	n, err := s.core.Lib.CountSequences(context.Background(), s.core.Nsfw())
	if err != nil {
		return 0, sequenceError(err)
	}
	return n.Suggested, nil
}

// listedSequences reads every suggestion, the surest first, with the path
// of its first step's folder; steps hidden now are left out.
func (k *Sequencing) listedSequences(ctx context.Context) ([]listedSequence, error) {
	seqs, err := k.Lib.SuggestedSequences(ctx)
	if err != nil {
		return nil, err
	}
	if seqs, err = k.ShownSequences(ctx, seqs); err != nil {
		return nil, err
	}
	files, err := k.Lib.Files(ctx, conv.Map(seqs, func(s c.Sequence) c.FileID { return s.Steps[0].File }))
	if err != nil {
		return nil, err
	}
	byID := conv.Keyed(files, func(f c.File) c.FileID { return f.ID })
	where := k.NewPlaces(ctx)
	return conv.Map(seqs, func(s c.Sequence) listedSequence {
		return listedSequence{seq: s, folder: k.PathOf(ctx, where, byID[s.Steps[0].File].Dir)}
	}), nil
}

// sureOf is how sure a suggestion is, in a word: a maybe of a look the
// owner asked for (board 126), else by its confidence.
func sureOf(s c.Sequence) string {
	switch {
	case s.Maybe:
		return api.SureMaybe
	case s.Confidence >= c.SequenceAlmostSureAt:
		return api.SureAlmost
	}
	return api.SureLikely
}

// filterSequences keeps those whose name or folder holds the find text
// and, with a folder, those of that folder.
func filterSequences(list []listedSequence, q api.SequenceQuery) []listedSequence {
	find := tagkey.Fold(strings.TrimSpace(q.Find))
	return slices.DeleteFunc(slices.Clone(list), func(l listedSequence) bool {
		if q.Folder != "" && !strings.EqualFold(l.folder, q.Folder) {
			return true
		}
		return find != "" && !strings.Contains(tagkey.Fold(l.seq.Name), find) && !strings.Contains(tagkey.Fold(l.folder), find)
	})
}

// sortSequences orders the list by the query's key, ties by the name;
// without a key it stays the surest first.
func sortSequences(list []listedSequence, q api.SequenceQuery) {
	by := func(a, b listedSequence) int {
		switch q.Sort {
		case api.SequenceSortName:
			return base.CompareNames(a.seq.Name, b.seq.Name)
		case api.SequenceSortFolder:
			return base.CompareNames(a.folder, b.folder)
		case api.SequenceSortSteps:
			return cmp.Compare(len(a.seq.Steps), len(b.seq.Steps))
		case api.SequenceSortSure:
			return cmp.Compare(a.seq.Confidence, b.seq.Confidence)
		}
		return 0
	}
	if q.Sort == "" {
		return
	}
	slices.SortStableFunc(list, func(a, b listedSequence) int {
		d := by(a, b)
		if q.Desc {
			d = -d
		}
		return cmp.Or(d, base.CompareNames(a.seq.Name, b.seq.Name))
	})
}

// foldersOf is every folder with a suggestion and how many, by path.
func foldersOf(list []listedSequence) []api.SequenceFolder {
	n := map[string]int{}
	for _, l := range list {
		n[l.folder]++
	}
	out := make([]api.SequenceFolder, 0, len(n))
	for path, count := range n {
		out = append(out, api.SequenceFolder{Path: path, Count: count})
	}
	slices.SortFunc(out, func(a, b api.SequenceFolder) int { return base.CompareNames(a.Path, b.Path) })
	return out
}
