package app

import (
	"cmp"
	"context"
	"slices"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/lookalike"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// Find similar (ADR 0047 §5) and the look-alike groups (§7), as the UI
// calls them. The groups are made by Lookalikes, in lookalike.go.

// LookalikeService is find similar and the look-alike groups.
type LookalikeService struct{ core *Core }

var _ api.LookalikeAPI = (*LookalikeService)(nil)

func NewLookalikeService(core *Core) *LookalikeService { return &LookalikeService{core: core} }

// How many files a search for files like some returns (api.ScopeQuery):
// find similar and like this palette.
const (
	scopeLimit = 200
	scopeMax   = 1000
)

// The size of a page of look-alike groups.
const (
	lookalikePage    = 20
	lookalikePageMax = 100
)

func errEmbedderNotInUse() error {
	return fail(api.APIUnavailable, api.ReasonNoEmbedder, "No embedding model is in use", nil)
}

func errNotEmbedded() error {
	return fail(api.APIUnavailable, api.ReasonNotEmbedded, "None of these files has been looked at by the model yet", nil)
}

func errLookalikeGroup() error {
	return fail(api.APINotFound, api.ReasonLookalikeGroup, "This group is no longer there", nil)
}

// FindSimilar scans every vector of the model in use for the files most
// like the query's, in its scope.
func (s *LookalikeService) FindSimilar(ctx context.Context, q api.SimilarQuery) (api.SimilarResult, error) {
	model, err := s.core.embedderOrFail(ctx)
	if err != nil {
		return api.SimilarResult{}, err
	}
	asked := conv.Typed[c.FileID](q.Files)
	query, err := s.core.similarQuery(ctx, model, asked)
	if err != nil {
		return api.SimilarResult{}, err
	}
	return s.core.similarIn(ctx, model, query, q, asked)
}

// similarIn is the files most like the query vector in the query's
// scope, leaving out the files asked about, with their rows.
func (k *Core) similarIn(ctx context.Context, model string, query []float32, q api.SimilarQuery, asked []c.FileID) (api.SimilarResult, error) {
	keep, inScope, err := k.similarScope(ctx, q, asked)
	if err != nil {
		return api.SimilarResult{}, storeError(err, errFolderUnknown())
	}
	held, err := k.Held.Get(ctx, model)
	if err != nil {
		return api.SimilarResult{}, storeError(err, errNotBuilt())
	}
	hits, err := held.Similar(ctx, query, scopedLimit(q.ScopeQuery), keep)
	if err != nil {
		return api.SimilarResult{}, err
	}
	out, err := k.similarRows(ctx, hits)
	out.InScope, out.Read = inScope, readIn(held, keep)
	return out, err
}

// SimilarReady says whether find similar can start from the files: the
// model in use, and those of them it has read. No model in use is an
// answer, not a failure.
func (s *LookalikeService) SimilarReady(files []int64) (api.SimilarReady, error) {
	ctx := context.Background()
	off := api.SimilarReady{Read: []int64{}}
	if s.core.Vectors == nil || s.core.Held == nil {
		return off, nil
	}
	model, err := s.core.Embedder(ctx)
	if err != nil || model == "" {
		return off, err
	}
	has, err := s.core.Vectors.HasVectors(ctx, model, conv.Typed[c.FileID](files))
	if err != nil {
		return api.SimilarReady{}, storeError(err, errNotEmbedded())
	}
	read := []int64{}
	for _, f := range files {
		if has[c.FileID(f)] {
			read = append(read, f)
		}
	}
	return api.SimilarReady{InUse: true, Read: read}, nil
}

// SimilarFolder is the folder the file is in.
func (s *LookalikeService) SimilarFolder(file int64) (api.SimilarFolder, error) {
	ctx := context.Background()
	got, err := s.core.Lib.Files(ctx, []c.FileID{c.FileID(file)})
	if err != nil {
		return api.SimilarFolder{}, storeError(err, errFileUnknown())
	}
	if len(got) == 0 {
		return api.SimilarFolder{}, errFileUnknown()
	}
	d, err := s.core.Lib.Dir(ctx, got[0].Dir)
	if err != nil {
		return api.SimilarFolder{}, storeError(err, errFolderUnknown())
	}
	return api.SimilarFolder{Dir: int64(d.ID), Name: d.Name}, nil
}

// readIn counts the files held that keep lets be found.
func readIn(held *vectors.Loaded, keep func(c.FileID) bool) int {
	files, _ := held.PerFile()
	n := 0
	for _, f := range files {
		if keep(f) {
			n++
		}
	}
	return n
}

// embedderOrFail is the model in use, or the error that there is none.
func (k *Core) embedderOrFail(ctx context.Context) (string, error) {
	if k.Vectors == nil || k.Held == nil {
		return "", errEmbedderNotInUse()
	}
	model, err := k.Embedder(ctx)
	if err != nil {
		return "", storeError(err, errEmbedderNotInUse())
	}
	if model == "" {
		return "", errEmbedderNotInUse()
	}
	return model, nil
}

// similarQuery is the mean of the asked files' vectors, every view of
// each, made of length one.
func (k *Core) similarQuery(ctx context.Context, model string, asked []c.FileID) ([]float32, error) {
	got, err := k.Vectors.GetVectors(ctx, model, asked)
	if err != nil {
		return nil, storeError(err, errNotEmbedded())
	}
	var vecs [][]float32
	for _, views := range got {
		for _, v := range views {
			vecs = append(vecs, v.Vec)
		}
	}
	query, ok := vectors.Mean(vecs)
	if !ok {
		return nil, errNotEmbedded()
	}
	return query, nil
}

// similarScope is which files may be found: those of the scope (the
// library, the folder, or it and below it, as search's scope), not hidden
// unless hidden files are shown, and not the files asked about; and how
// many they are.
func (k *Core) similarScope(ctx context.Context, q api.SimilarQuery, asked []c.FileID) (func(c.FileID) bool, int, error) {
	return k.keepIn(ctx, k.scopeQuery(q.ScopeQuery), asked)
}

// keepIn is which files of a scope may be found, the files asked about
// left out, and how many they are.
func (k *Core) keepIn(ctx context.Context, scope c.Query, asked []c.FileID) (func(c.FileID) bool, int, error) {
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

// scopeQuery is the files of a search by likeness's scope: the library,
// the folder q.Dir, or it and below it, as search's scope; hidden files
// only while they are shown.
func (k *Core) scopeQuery(q api.ScopeQuery) c.Query {
	scope, dir := q.Scope, q.Dir
	query := c.Query{ShowHidden: k.ShowsHidden(), WholeLibrary: true}
	if dir != 0 && (scope == api.ScopeFolder || scope == api.ScopeBelow) {
		query.WholeLibrary, query.Dirs = false, []c.DirID{c.DirID(dir)}
		query.Recursive, query.InLibrary = scope == api.ScopeBelow, scope == api.ScopeBelow
	}
	return query
}

// scopedLimit is how many files a search by likeness returns: 0 or less is
// scopeLimit, scopeMax at most.
func scopedLimit(q api.ScopeQuery) int { return pageLimit(q.Limit, scopeLimit, scopeMax) }

// similarRows are the hits' rows, with their similarity beside them.
func (k *Core) similarRows(ctx context.Context, hits []vectors.Hit) (api.SimilarResult, error) {
	sims := make(map[c.FileID]float64, len(hits))
	for _, h := range hits {
		sims[h.File] = float64(h.Similarity)
	}
	rows, similarity, err := rowsWith(ctx, k, conv.Map(hits, func(h vectors.Hit) c.FileID { return h.File }), sims)
	if err != nil {
		return api.SimilarResult{}, err
	}
	return api.SimilarResult{Files: rows, Similarity: similarity}, nil
}

// LookalikeGroups lists a page of the groups, largest or most alike first.
func (s *LookalikeService) LookalikeGroups(ctx context.Context, order string, offset, limit int) (api.LookalikePage, error) {
	model, err := s.core.embedderOrFail(ctx)
	if err != nil {
		return api.LookalikePage{}, err
	}
	all, err := s.core.Vectors.Groups(ctx, model, 0, -1)
	if err != nil {
		return api.LookalikePage{}, storeError(err, errNotBuilt())
	}
	if order == api.LookalikesAlike {
		slices.SortStableFunc(all, func(a, b c.LookalikeGroup) int { return cmp.Compare(b.Alike, a.Alike) })
	}
	tau, err := s.tau(ctx)
	if err != nil {
		return api.LookalikePage{}, err
	}
	out := api.LookalikePage{Total: len(all), Tau: float64(tau)}
	for _, g := range all {
		out.Files += g.Size
	}
	if out.Groups, err = s.pageRows(ctx, model, conv.Window(all, offset, pageLimit(limit, lookalikePage, lookalikePageMax))); err != nil {
		return api.LookalikePage{}, err
	}
	made := madeWith{model: model, name: s.core.modelName(model), tau: tau}
	for i := range out.Groups {
		made.mark(&out.Groups[i])
	}
	return out, nil
}

// groupOthers is how many files of a group the list shows beside its
// medoid.
const groupOthers = 2

// pageRows are the groups of a page as the list shows them: each by its
// medoid's row and those of a few others of its files.
func (s *LookalikeService) pageRows(ctx context.Context, model string, page []c.LookalikeGroup) ([]api.LookalikeGroup, error) {
	others := make(map[c.FileID][]int64, len(page))
	want := []c.FileID{}
	for _, g := range page {
		full, ok, err := s.core.Vectors.GroupOf(ctx, model, g.Medoid)
		if err != nil {
			return nil, storeError(err, errNotBuilt())
		}
		for _, f := range full.Members {
			if ok && f != g.Medoid && len(others[g.Medoid]) < groupOthers {
				others[g.Medoid] = append(others[g.Medoid], int64(f))
			}
		}
		want = append(append(want, g.Medoid), conv.Typed[c.FileID](others[g.Medoid])...)
	}
	rows, err := s.core.Rows(ctx, want)
	if err != nil {
		return nil, err
	}
	shown := keyed(rows, func(r api.FileRow) int64 { return r.ID })
	out := make([]api.LookalikeGroup, 0, len(page))
	for _, g := range page {
		out = append(out, api.LookalikeGroup{
			ID: int64(g.Medoid), Size: g.Size, Show: shown[int64(g.Medoid)], Alike: float64(g.Alike), Tau: float64(g.Tau),
			Others: conv.Map(others[g.Medoid], func(f int64) api.FileRow { return shown[f] }),
		})
	}
	return out, nil
}

// tau is τ as it stands; DefaultTau before the job exists.
func (s *LookalikeService) tau(ctx context.Context) (float32, error) {
	if s.core.Lookalikes == nil {
		return lookalike.DefaultTau, nil
	}
	tau, err := s.core.Lookalikes.Tau(ctx)
	return tau, storeError(err, errNotBuilt())
}

// group is the group named by its medoid, with its members.
func (s *LookalikeService) group(ctx context.Context, id int64) (c.LookalikeGroup, error) {
	_, g, err := s.groupOf(ctx, id)
	return g, err
}

// groupOf is the model in use and its group named by the medoid id.
func (s *LookalikeService) groupOf(ctx context.Context, id int64) (string, c.LookalikeGroup, error) {
	model, err := s.core.embedderOrFail(ctx)
	if err != nil {
		return "", c.LookalikeGroup{}, err
	}
	g, ok, err := s.core.Vectors.GroupOf(ctx, model, c.FileID(id))
	if err != nil {
		return "", c.LookalikeGroup{}, storeError(err, errLookalikeGroup())
	}
	if !ok || g.Medoid != c.FileID(id) {
		return "", c.LookalikeGroup{}, errLookalikeGroup()
	}
	return model, g, nil
}

// LookalikesTighter moves τ up a step and makes the groups again.
func (s *LookalikeService) LookalikesTighter() (float64, error) { return s.moveTau(lookalike.Tighter) }

// LookalikesLooser moves τ down a step and makes the groups again.
func (s *LookalikeService) LookalikesLooser() (float64, error) { return s.moveTau(lookalike.Looser) }

func (s *LookalikeService) moveTau(move func(float32) float32) (float64, error) {
	if s.core.Lookalikes == nil {
		return 0, errNotBuilt()
	}
	tau, err := s.core.Lookalikes.MoveTau(context.Background(), move)
	return float64(tau), storeError(err, errNotBuilt())
}

// NotAlike keeps each of a group's files apart from its medoid.
func (s *LookalikeService) NotAlike(id int64) error {
	ctx := context.Background()
	g, err := s.group(ctx, id)
	if err != nil {
		return err
	}
	return s.dismiss(ctx, stepOf("lookalike.not_alike", g.Size), g.Medoid, g.Members)
}

// TakeOutOfGroup keeps files of a group apart from its medoid, all in one
// step of undo (board 112, D4); refused when one is the medoid or not in
// the group, or none is given.
func (s *LookalikeService) TakeOutOfGroup(id int64, files []int64) error {
	ctx := context.Background()
	g, err := s.group(ctx, id)
	if err != nil {
		return err
	}
	out := conv.Typed[c.FileID](files)
	if len(out) == 0 {
		return errLookalikeGroup()
	}
	for _, f := range out {
		if f == g.Medoid || !slices.Contains(g.Members, f) {
			return errLookalikeGroup()
		}
	}
	slices.Sort(out)
	out = slices.Compact(out)
	return s.dismiss(ctx, stepOf("lookalike.take_out", len(out)), g.Medoid, out)
}

// dismiss stores the answer as one step of undo and makes the groups
// again, so the next list heeds it.
func (s *LookalikeService) dismiss(ctx context.Context, info c.StepInfo, anchor c.FileID, files []c.FileID) error {
	err := s.core.InStep(ctx, info, func(step c.StepID) error {
		return storeError(s.core.Lib.DismissLookalikes(ctx, step, anchor, files), errFileUnknown())
	})
	if err != nil || s.core.Lookalikes == nil {
		return err
	}
	return storeError(s.core.Lookalikes.Regroup(ctx), errNotBuilt())
}
