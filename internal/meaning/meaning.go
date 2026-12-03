// Package meaning is search by meaning (ADR 0059 §4): sources that each
// rank the files for a sentence, joined by reciprocal rank fusion into one
// ranking with one score per file. A file missing from one source still
// counts through the others. Phase 4d has the image-space source; phase 5
// adds the descriptions'. Pure but for the sources' own calls.
package meaning

import (
	"cmp"
	"context"
	"slices"

	c "reflib/internal/contracts"
)

// Scope says which files may be found: the other terms of the search and
// its scope. nil lets every file be found.
type Scope func(c.FileID) bool

// Scored is a file a source found, with the source's own estimate that the
// sentence describes it, 0 to 1.
type Scored struct {
	File  c.FileID
	Score float64
}

// Source ranks the files for a sentence: at most limit of them, best
// first, only those the scope lets be found.
type Source interface {
	// Name says which source it is, for logs and tests.
	Name() string
	Rank(ctx context.Context, sentence string, scope Scope, limit int) ([]Scored, error)
}

// FusionK is reciprocal rank fusion's constant: a file at rank r (from 1)
// adds 1 / (FusionK + r).
const FusionK = 60

// Fused is a file of the joined ranking: its fused score, its best
// estimate among the sources, which the badge shows, and each ranking that
// found it with that source's own estimate, in the order of the rankings
// (board 86's source chips).
type Fused struct {
	File     c.FileID
	Fused    float64
	Estimate float64
	By       []Ranked
}

// Ranked is one ranking's estimate of a file: the ranking by its index
// among those joined, and its score.
type Ranked struct {
	Ranking int
	Score   float64
}

// Join joins rankings, each best first, into one by reciprocal rank
// fusion: at most limit files, the highest fused score first, ties by the
// higher estimate, then by file. A file counts in every ranking it is in.
func Join(rankings [][]Scored, limit int) []Fused {
	by := map[c.FileID]*Fused{}
	for r, ranking := range rankings {
		for i, s := range ranking {
			f, ok := by[s.File]
			if !ok {
				f = &Fused{File: s.File}
				by[s.File] = f
			}
			f.Fused += 1 / float64(FusionK+i+1)
			f.Estimate = max(f.Estimate, s.Score)
			f.By = append(f.By, Ranked{Ranking: r, Score: s.Score})
		}
	}
	out := make([]Fused, 0, len(by))
	for _, f := range by {
		out = append(out, *f)
	}
	slices.SortFunc(out, func(a, b Fused) int {
		return cmp.Or(cmp.Compare(b.Fused, a.Fused), cmp.Compare(b.Estimate, a.Estimate), cmp.Compare(a.File, b.File))
	})
	return out[:min(max(limit, 0), len(out))]
}

// Search asks every source for its best limit files in the scope and joins
// their rankings. The first source that fails fails the search.
func Search(ctx context.Context, sources []Source, sentence string, scope Scope, limit int) ([]Fused, error) {
	rankings := make([][]Scored, 0, len(sources))
	for _, s := range sources {
		ranked, err := s.Rank(ctx, sentence, scope, limit)
		if err != nil {
			return nil, err
		}
		rankings = append(rankings, ranked)
	}
	return Join(rankings, limit), nil
}
