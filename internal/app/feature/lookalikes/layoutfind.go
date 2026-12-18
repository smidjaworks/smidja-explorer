package lookalikes

import (
	"context"
	"maps"
	"slices"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/conv"
	"reflib/internal/layout"

	c "reflib/internal/contracts"
)

// Find similar by layout (ADR 0077, board 221): the stored layouts, read
// from vectors.db for each search and compared in Go, and why a file was
// found; a look-alike member's layout likeness to the medoid. No model is
// needed.

// errLayoutNotRead refuses a find by layout from files none of whose
// layouts is read yet.
func errLayoutNotRead() error {
	return apierr.New(api.APIUnavailable, api.ReasonLayoutNotRead, "None of these files has its layout read yet", nil)
}

// FindSimilarByLayout scans every stored layout for the files most like
// the query's in layout, in its scope.
func (s *LookalikeService) FindSimilarByLayout(ctx context.Context, q api.SimilarQuery) (api.SimilarResult, error) {
	asked := conv.Typed[c.FileID](q.Files)
	keep, inScope, err := s.l.base.SimilarScope(ctx, q, asked)
	if err != nil {
		return api.SimilarResult{}, apierr.Store(err, apierr.FolderUnknown())
	}
	hits, read, err := s.l.LayoutHits(ctx, asked, base.ScopedLimit(q.ScopeQuery), keep)
	if err != nil {
		return api.SimilarResult{}, err
	}
	out, err := s.l.base.SimilarRows(ctx, hits)
	out.InScope, out.Read = inScope, read
	return out, err
}

// LayoutHits are the n files keep takes whose layouts are most like the
// asked files', most alike first, and how many layouts were read.
func (l *Lookalikes) LayoutHits(ctx context.Context, asked []c.FileID, n int, keep func(c.FileID) bool) ([]c.Hit, int, error) {
	query, err := l.layoutQuery(ctx, asked)
	if err != nil {
		return nil, 0, err
	}
	near := layout.NewNearest(query, n, keep)
	if err := l.base.Vectors.EachLayout(ctx, layout.Version, near.Offer); err != nil {
		return nil, 0, apierr.Store(err, errLayoutNotRead())
	}
	hits, read := near.Found()
	return hits, read, nil
}

// LayoutWhy is the layout of the files asked about beside the file's, the
// score and the cells that differ most.
func (s *LookalikeService) LayoutWhy(asked []int64, file int64) (api.LayoutWhy, error) {
	ctx := context.Background()
	query, err := s.l.layoutQuery(ctx, conv.Typed[c.FileID](asked))
	if err != nil {
		return api.LayoutWhy{}, err
	}
	found, err := s.l.layoutQuery(ctx, []c.FileID{c.FileID(file)})
	if err != nil {
		return api.LayoutWhy{}, err
	}
	return api.LayoutWhy{
		Score: layout.Score(query, found), Asked: query.Shares(), File: found.Shares(),
		Marked: layout.Differ(query, found, layout.Marked),
	}, nil
}

// layoutQuery is the mean of the asked files' layouts; layout_not_read
// when none that shows has one.
func (l *Lookalikes) layoutQuery(ctx context.Context, asked []c.FileID) (layout.Map, error) {
	shown, err := l.base.ShownFiles(ctx, asked)
	if err != nil {
		return layout.Map{}, apierr.Store(err, apierr.FileUnknown())
	}
	found, err := l.layoutsOf(ctx, shown)
	if err != nil {
		return layout.Map{}, err
	}
	query, ok := layout.Mean(slices.Collect(maps.Values(found)))
	if !ok {
		return layout.Map{}, errLayoutNotRead()
	}
	return query, nil
}

// layoutsOf is the stored layouts of the files, by file; a file without
// one is left out.
func (l *Lookalikes) layoutsOf(ctx context.Context, files []c.FileID) (map[c.FileID]layout.Map, error) {
	out := map[c.FileID]layout.Map{}
	if l.base.Vectors == nil {
		return out, nil
	}
	got, err := l.base.Vectors.Layouts(ctx, layout.Version, files)
	if err != nil {
		return nil, apierr.Store(err, errLayoutNotRead())
	}
	for f, cells := range got {
		if m, ok := layout.FromBytes(cells); ok {
			out[f] = m
		}
	}
	return out, nil
}

// layoutToMedoid is each member's layout likeness to the medoid, by file;
// a member without a layout, the medoid and all of them when the medoid
// has none, are left out.
func (l *Lookalikes) layoutToMedoid(ctx context.Context, g c.LookalikeGroup) (map[c.FileID]float64, error) {
	read, err := l.layoutsOf(ctx, g.Members)
	out := map[c.FileID]float64{}
	medoid, ok := read[g.Medoid]
	if err != nil || !ok {
		return out, err
	}
	for f, m := range read {
		if f != g.Medoid {
			out[f] = layout.Score(medoid, m)
		}
	}
	return out, nil
}
