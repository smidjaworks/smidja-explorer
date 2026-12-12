package base

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/conv"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// The reads by likeness more than three features use: the files most like
// a vector in a scope, the scope itself, and the model in use.

// How many files a search for files like some returns (api.ScopeQuery):
// find similar and like this palette.
const (
	ScopeLimit = 200
	ScopeMax   = 1000
)

// SimilarIn is the files most like the query vector in the query's
// scope, leaving out the files asked about, with their rows.
func (k *Base) SimilarIn(ctx context.Context, model string, query []float32, q api.SimilarQuery, asked []c.FileID) (api.SimilarResult, error) {
	keep, inScope, err := k.SimilarScope(ctx, q, asked)
	if err != nil {
		return api.SimilarResult{}, apierr.Store(err, apierr.FolderUnknown())
	}
	held, err := k.Held.Get(ctx, model)
	if err != nil {
		return api.SimilarResult{}, apierr.Store(err, apierr.NotBuilt())
	}
	hits, err := held.Similar(ctx, query, ScopedLimit(q.ScopeQuery), keep)
	if err != nil {
		return api.SimilarResult{}, err
	}
	out, err := k.SimilarRows(ctx, hits)
	out.InScope, out.Read = inScope, ReadIn(held, keep)
	return out, err
}

// ReadIn counts the files held that keep lets be found.
func ReadIn(held *vectors.Loaded, keep func(c.FileID) bool) int {
	n := 0
	for _, f := range held.FileIDs() {
		if keep(f) {
			n++
		}
	}
	return n
}

// EmbedderOrFail is the model in use, or the error that there is none.
func (k *Base) EmbedderOrFail(ctx context.Context) (string, error) {
	if k.Vectors == nil || k.Held == nil {
		return "", apierr.EmbedderNotInUse()
	}
	model, err := k.Embedder(ctx)
	if err != nil {
		return "", apierr.Store(err, apierr.EmbedderNotInUse())
	}
	if model == "" {
		return "", apierr.EmbedderNotInUse()
	}
	return model, nil
}

// SimilarQuery is the mean of the asked files' vectors, every view of
// each, made of length one.
func (k *Base) SimilarQuery(ctx context.Context, model string, asked []c.FileID) ([]float32, error) {
	got, err := k.Vectors.GetVectors(ctx, model, asked)
	if err != nil {
		return nil, apierr.Store(err, apierr.NotEmbedded())
	}
	var vecs [][]float32
	for _, views := range got {
		for _, v := range views {
			vecs = append(vecs, v.Vec)
		}
	}
	query, ok := vectors.Mean(vecs)
	if !ok {
		return nil, apierr.NotEmbedded()
	}
	return query, nil
}

// SimilarScope is which files may be found: those of the scope (the
// library, the folder, or it and below it, as search's scope), not hidden
// unless hidden files are shown, and not the files asked about; and how
// many they are.
func (k *Base) SimilarScope(ctx context.Context, q api.SimilarQuery, asked []c.FileID) (func(c.FileID) bool, int, error) {
	return k.KeepIn(ctx, k.ScopeQuery(q.ScopeQuery), asked)
}

// KeepIn is which files of a scope may be found, the files asked about
// left out, and how many they are.
func (k *Base) KeepIn(ctx context.Context, scope c.Query, asked []c.FileID) (func(c.FileID) bool, int, error) {
	in, err := k.Lib.QueryIDs(ctx, scope)
	if err != nil {
		return nil, 0, err
	}
	keep := make(map[c.FileID]bool, len(in))
	for _, f := range in {
		keep[f] = true
	}
	for _, f := range asked {
		delete(keep, f)
	}
	return func(f c.FileID) bool { return keep[f] }, len(keep), nil
}

// ScopeQuery is the files of a search by likeness's scope: the library,
// the folder q.Dir, or it and below it, as search's scope; hidden files,
// and those marked NSFW, only while they are shown.
func (k *Base) ScopeQuery(q api.ScopeQuery) c.Query {
	scope, dir := q.Scope, q.Dir
	query := c.Query{ShowHidden: k.ShowsHidden(), Nsfw: k.Nsfw(), WholeLibrary: true}
	if dir != 0 && (scope == api.ScopeFolder || scope == api.ScopeBelow) {
		query.WholeLibrary, query.Dirs = false, []c.DirID{c.DirID(dir)}
		query.Recursive, query.InLibrary = scope == api.ScopeBelow, scope == api.ScopeBelow
	}
	return query
}

// SimilarRows are the hits' rows, with their similarity beside them.
func (k *Base) SimilarRows(ctx context.Context, hits []c.Hit) (api.SimilarResult, error) {
	sims := make(map[c.FileID]float64, len(hits))
	for _, h := range hits {
		sims[h.File] = float64(h.Similarity)
	}
	rows, similarity, err := RowsWith(ctx, k, conv.Map(hits, func(h c.Hit) c.FileID { return h.File }), sims)
	if err != nil {
		return api.SimilarResult{}, err
	}
	return api.SimilarResult{Files: rows, Similarity: similarity}, nil
}

// ScopedLimit is how many files a search by likeness returns: 0 or less is
// ScopeLimit, ScopeMax at most.
func ScopedLimit(q api.ScopeQuery) int { return conv.Limit(q.Limit, ScopeLimit, ScopeMax) }
