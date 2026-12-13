package lookalikes

import (
	"cmp"
	"context"
	"slices"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/conv"
	"reflib/internal/lookalike"

	c "reflib/internal/contracts"
)

// Find similar (ADR 0047 §5) and the look-alike groups (§7), as the UI
// calls them. The groups are made by Lookalikes, in lookalike.go.

// LookalikeService is find similar and the look-alike groups.
type LookalikeService struct{ l *Lookalikes }

var _ api.LookalikeAPI = (*LookalikeService)(nil)

// NewLookalikeService is find similar and the groups over l.
func NewLookalikeService(l *Lookalikes) *LookalikeService { return &LookalikeService{l: l} }

// The size of a page of look-alike groups.
const (
	lookalikePage    = 20
	lookalikePageMax = 100
)

func errLookalikeGroup() error {
	return apierr.New(api.APINotFound, api.ReasonLookalikeGroup, "This group is no longer there", nil)
}

// FindSimilar scans every vector of the model in use for the files most
// like the query's, in its scope.
func (s *LookalikeService) FindSimilar(ctx context.Context, q api.SimilarQuery) (api.SimilarResult, error) {
	model, err := s.l.base.EmbedderOrFail(ctx)
	if err != nil {
		return api.SimilarResult{}, err
	}
	asked, err := s.l.base.ShownFiles(ctx, conv.Typed[c.FileID](q.Files))
	if err != nil {
		return api.SimilarResult{}, apierr.Store(err, apierr.FileUnknown())
	}
	query, err := s.l.base.SimilarQuery(ctx, model, asked)
	if err != nil {
		return api.SimilarResult{}, err
	}
	return s.l.base.SimilarIn(ctx, model, query, q, asked)
}

// FindSimilarFace finds the pictures with a face most like one face of a
// file, in the query's scope, each with its face that matched (ADR 0065):
// the match by face's, which the assembly hands (SimilarFace).
func (s *LookalikeService) FindSimilarFace(ctx context.Context, q api.FaceQuery) (api.FaceMatches, error) {
	if s.l.SimilarFace == nil {
		return api.FaceMatches{}, apierr.NoFaceModels()
	}
	return s.l.SimilarFace(ctx, q)
}

// SimilarReady says whether find similar can start from the files: the
// model in use, and those of them it has read. No model in use is an
// answer, not a failure.
func (s *LookalikeService) SimilarReady(files []int64) (api.SimilarReady, error) {
	ctx := context.Background()
	off := api.SimilarReady{Read: []int64{}}
	if s.l.base.Vectors == nil || s.l.base.Held == nil {
		return off, nil
	}
	model, err := s.l.base.Embedder(ctx)
	if err != nil || model == "" {
		return off, err
	}
	shown, err := s.l.base.ShownFiles(ctx, conv.Typed[c.FileID](files))
	if err != nil {
		return off, apierr.Store(err, apierr.FileUnknown())
	}
	has, err := s.l.base.Vectors.HasVectors(ctx, model, shown)
	if err != nil {
		return api.SimilarReady{}, apierr.Store(err, apierr.NotEmbedded())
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
	f, err := s.l.base.File(ctx, c.FileID(file))
	if err != nil {
		return api.SimilarFolder{}, err
	}
	d, err := s.l.base.Lib.Dir(ctx, f.Dir)
	if err != nil {
		return api.SimilarFolder{}, apierr.Store(err, apierr.FolderUnknown())
	}
	return api.SimilarFolder{Dir: int64(d.ID), Name: d.Name}, nil
}

// LookalikeGroups lists a page of the groups, largest or most alike first.
func (s *LookalikeService) LookalikeGroups(ctx context.Context, order string, offset, limit int) (api.LookalikePage, error) {
	return s.l.Page(ctx, order, offset, limit)
}

// Page is a page of the groups as the list shows them, largest or most
// alike first (api.LookalikesLargest, api.LookalikesAlike), with how many
// groups and files there are and τ.
func (l *Lookalikes) Page(ctx context.Context, order string, offset, limit int) (api.LookalikePage, error) {
	model, err := l.ModelOrFail(ctx)
	if err != nil {
		return api.LookalikePage{}, err
	}
	all, err := l.shownGroups(ctx, model)
	if err != nil {
		return api.LookalikePage{}, apierr.Store(err, apierr.NotBuilt())
	}
	if order == api.LookalikesAlike {
		slices.SortStableFunc(all, func(a, b c.LookalikeGroup) int { return cmp.Compare(b.Alike, a.Alike) })
	}
	tau, err := l.tauOrFail(ctx)
	if err != nil {
		return api.LookalikePage{}, err
	}
	out := api.LookalikePage{
		Total: len(all), Tau: float64(tau),
		MinTau: float64(lookalike.MinTau), MaxTau: float64(lookalike.MaxTau),
	}
	for _, g := range all {
		out.Files += g.Size
	}
	if out.Groups, err = l.pageRows(ctx, model, conv.Window(all, offset, conv.Limit(limit, lookalikePage, lookalikePageMax))); err != nil {
		return api.LookalikePage{}, err
	}
	made := madeWith{model: model, name: l.modelName(model), tau: tau}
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
func (l *Lookalikes) pageRows(ctx context.Context, model string, page []c.LookalikeGroup) ([]api.LookalikeGroup, error) {
	others := make(map[c.FileID][]int64, len(page))
	want := []c.FileID{}
	for _, g := range page {
		full, ok, err := l.shownGroupOf(ctx, model, g.Medoid)
		if err != nil {
			return nil, apierr.Store(err, apierr.NotBuilt())
		}
		for _, f := range full.Members {
			if ok && f != g.Medoid && len(others[g.Medoid]) < groupOthers {
				others[g.Medoid] = append(others[g.Medoid], int64(f))
			}
		}
		want = append(append(want, g.Medoid), conv.Typed[c.FileID](others[g.Medoid])...)
	}
	rows, err := l.base.Rows(ctx, want)
	if err != nil {
		return nil, err
	}
	shown := conv.Keyed(rows, func(r api.FileRow) int64 { return r.ID })
	out := make([]api.LookalikeGroup, 0, len(page))
	for _, g := range page {
		out = append(out, api.LookalikeGroup{
			ID: int64(g.Medoid), Size: g.Size, Show: shown[int64(g.Medoid)], Alike: float64(g.Alike), Tau: float64(g.Tau),
			Others: conv.Map(others[g.Medoid], func(f int64) api.FileRow { return shown[f] }),
		})
	}
	return out, nil
}

// tau is τ as it stands.
func (s *LookalikeService) tau(ctx context.Context) (float32, error) { return s.l.tauOrFail(ctx) }

// tauOrFail is τ as it stands, a failure to read it as the UI's error.
func (l *Lookalikes) tauOrFail(ctx context.Context) (float32, error) {
	tau, err := l.Tau(ctx)
	return tau, apierr.Store(err, apierr.NotBuilt())
}

// group is the group named by its medoid, with its members.
func (s *LookalikeService) group(ctx context.Context, id int64) (c.LookalikeGroup, error) {
	_, g, err := s.groupOf(ctx, id)
	return g, err
}

// groupOf is the model in use and its group named by the medoid id.
func (s *LookalikeService) groupOf(ctx context.Context, id int64) (string, c.LookalikeGroup, error) {
	model, err := s.l.ModelOrFail(ctx)
	if err != nil {
		return "", c.LookalikeGroup{}, err
	}
	g, ok, err := s.l.shownGroupOf(ctx, model, c.FileID(id))
	if err != nil {
		return "", c.LookalikeGroup{}, apierr.Store(err, errLookalikeGroup())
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
	return s.l.Move(move)
}

// Move moves τ by move (lookalike.Tighter or Looser), makes the groups
// again, and answers the new τ, a failure as the UI's error.
func (l *Lookalikes) Move(move func(float32) float32) (float64, error) {
	tau, err := l.MoveTau(context.Background(), move)
	return float64(tau), apierr.Store(err, apierr.NotBuilt())
}

// NotAlike keeps each of a group's files apart from its medoid.
func (s *LookalikeService) NotAlike(id int64) error {
	ctx := context.Background()
	g, err := s.group(ctx, id)
	if err != nil {
		return err
	}
	return s.dismiss(ctx, base.StepOf("lookalike.not_alike", g.Size), g.Medoid, g.Members)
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
	return s.dismiss(ctx, base.StepOf("lookalike.take_out", len(out)), g.Medoid, out)
}

// dismiss stores the answer as one step of undo and makes the groups
// again, so the next list heeds it.
func (s *LookalikeService) dismiss(ctx context.Context, info c.StepInfo, anchor c.FileID, files []c.FileID) error {
	err := s.l.base.InStep(ctx, info, func(step c.StepID) error {
		return apierr.Store(s.l.base.Lib.DismissLookalikes(ctx, step, anchor, files), apierr.FileUnknown())
	})
	if err != nil {
		return err
	}
	return apierr.Store(s.l.Regroup(ctx), apierr.NotBuilt())
}
