package app

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strconv"

	"reflib/internal/api"
	"reflib/internal/classify"
	"reflib/internal/conv"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// "Suggest tags" and the check of "Find images for this tag" (ADR 0036,
// board 27): step 1 is the classifier's rules, a description's phrase
// rule among them, scored over the files' stored vectors at once; step 2
// is the description model's check, a match job per image, of the
// described tags step 1 found plausible (the rules' hits above their
// floors, the best MaxMatchTags) or of one tag, leaving out the tags the
// owner decided on the file and those it checked against the same
// description. Before a run the UI is told the count, the checks and the
// time.

// UseSuggest has the describe lane's match jobs ask about the described
// tags step 1 finds. Call it after UseModels and UseClassifier.
func (k *Core) UseSuggest() {
	if k.Describe != nil {
		k.Describe.Checks = k.tagChecks
		k.Describe.Planned = k.withChecks
		if err := k.Describe.loadLibrary(context.Background()); err != nil {
			logger.Error("suggest: the whole-library switch", "err", err)
		}
	}
	if k.Merge != nil && k.Describe != nil {
		k.Merge.Leftovers = k.Describe.LeftoversChanged
	}
}

// tagChecks are the tags each match job asks about: its Arg's tag, or
// step 1's shortlist of its file. Only the files with a described tag
// among their candidates are read for what was decided and checked.
func (k *Core) tagChecks(ctx context.Context, jobs []c.Job) (map[c.JobID][]c.TagCheck, error) {
	all, err := k.Lib.Tags(ctx, "")
	if err != nil {
		return nil, err
	}
	tags := keyed(all, func(t c.Tag) c.TagID { return t.ID })
	hits, err := k.shortlists(ctx, jobs, sortedFiles(jobs))
	if err != nil {
		return nil, err
	}
	cands := make(map[c.JobID][]c.TagID, len(jobs))
	var asked []c.Job
	for _, j := range jobs {
		if cs := describedOnly(candidateTags(j.Arg, hits[j.File]), tags); len(cs) > 0 {
			cands[j.ID], asked = cs, append(asked, j)
		}
	}
	inputs, err := k.Lib.MergeInputs(ctx, sortedFiles(asked))
	if err != nil {
		return nil, err
	}
	byFile := keyed(inputs, func(in c.MergeInput) c.FileID { return in.File })
	out := make(map[c.JobID][]c.TagCheck, len(jobs))
	for _, j := range jobs {
		out[j.ID] = shortlist(cands[j.ID], tags, byFile[j.File])
	}
	return out, nil
}

// withChecks are the files among these with a described tag to check:
// whose step 1 finds one the description model did not check against the
// same description.
func (k *Core) withChecks(ctx context.Context, files []c.FileID) ([]c.FileID, error) {
	jobs := make([]c.Job, len(files))
	for i, f := range files {
		jobs[i] = c.Job{ID: c.JobID(i + 1), File: f}
	}
	checks, err := k.tagChecks(ctx, jobs)
	if err != nil {
		return nil, err
	}
	var out []c.FileID
	for _, j := range jobs {
		if len(checks[j.ID]) > 0 {
			out = append(out, j.File)
		}
	}
	return out, nil
}

// sortedFiles are the jobs' files, each once, by ID.
func sortedFiles(jobs []c.Job) []c.FileID {
	return slices.Compact(slices.Sorted(slices.Values(conv.Map(jobs, func(j c.Job) c.FileID { return j.File }))))
}

// describedOnly are the candidates that are tags with a description.
func describedOnly(cands []c.TagID, tags map[c.TagID]c.Tag) []c.TagID {
	return slices.DeleteFunc(cands, func(id c.TagID) bool { return tags[id].Description == "" })
}

// shortlists are step 1's hits of the files, when a job asks for them:
// none without an image similarity model.
func (k *Core) shortlists(ctx context.Context, jobs []c.Job, files []c.FileID) (map[c.FileID][]classify.Hit, error) {
	if k.Classifier == nil || !slices.ContainsFunc(jobs, func(j c.Job) bool { return j.Arg == "" }) {
		return nil, nil
	}
	hits, err := k.Classifier.Shortlist(ctx, files)
	if errors.Is(err, errNoEmbedder) {
		return nil, nil
	}
	return hits, err
}

// candidateTags are the tags a job may ask about, the likeliest first:
// its Arg's one tag, else its file's hits.
func candidateTags(arg string, hits []classify.Hit) []c.TagID {
	if arg != "" {
		id, err := strconv.ParseInt(arg, 10, 64)
		if err != nil {
			return nil
		}
		return []c.TagID{c.TagID(id)}
	}
	sorted := slices.Clone(hits)
	slices.SortFunc(sorted, func(a, b classify.Hit) int { return cmp.Or(cmp.Compare(b.P, a.P), cmp.Compare(a.Tag, b.Tag)) })
	return conv.Map(sorted, func(h classify.Hit) c.TagID { return h.Tag })
}

// shortlist is what a file's check asks about: of the candidates, the
// described tags the owner did not decide on it and it did not check
// against the same description, at most c.MaxMatchTags.
func shortlist(cands []c.TagID, tags map[c.TagID]c.Tag, in c.MergeInput) []c.TagCheck {
	decided := map[c.TagID]bool{}
	for _, a := range in.Decided {
		decided[a.Tag] = true
	}
	done := map[c.TagID]uint32{}
	for _, e := range in.Evidence {
		if e.Producer == c.ProducerMatcher {
			for tag, s := range checkedScores([]c.Evidence{e}, e.Model) {
				done[tag] = s.desc
			}
		}
	}
	out := []c.TagCheck{}
	for _, id := range cands {
		t, ok := tags[id]
		if !ok || t.Description == "" || decided[id] || len(out) == c.MaxMatchTags {
			continue
		}
		if was, checked := done[id]; checked && was == c.DescriptionHash(t.Description) {
			continue
		}
		out = append(out, c.TagCheck{Tag: id, Name: t.Name, Description: t.Description})
	}
	return out
}

// Shortlist is step 1 for the files (ADR 0036): each file's hits under the
// rules of the embedding model in use, each rule's above its floor, from
// the stored vectors, at once. A file without vectors has none.
func (k *Classifier) Shortlist(ctx context.Context, files []c.FileID) (map[c.FileID][]classify.Hit, error) {
	m, ok := k.Model()
	if !ok {
		return nil, errNoEmbedder
	}
	model := m.Embedder.Info().ID
	tags, err := k.tagIndex(ctx)
	if err != nil {
		return nil, err
	}
	rules, err := k.rules(ctx, model, tags)
	if err != nil || len(rules) == 0 {
		return nil, err
	}
	vecs, err := k.vecs.GetVectors(ctx, model, files)
	if err != nil {
		return nil, err
	}
	res, err := classify.Scan(ctx, classify.Given(vecs), classify.NewSet(rules, mediumOf(tags)), nil)
	return res.Hits, err
}

// SuggestService is api.SuggestAPI.
type SuggestService struct{ core *Core }

var _ api.SuggestAPI = (*SuggestService)(nil)

func NewSuggestService(core *Core) *SuggestService { return &SuggestService{core: core} }

// Plan says what Run would do for the files.
func (s *SuggestService) Plan(files []int64) (api.SuggestPlan, error) {
	ctx := context.Background()
	ids, err := s.core.suggestable(ctx, conv.Typed[c.FileID](files))
	if err != nil {
		return api.SuggestPlan{}, err
	}
	return s.core.plan(ctx, ids, "")
}

// Run scores the files at once and puts their checks first.
func (s *SuggestService) Run(files []int64) (api.SuggestRun, error) {
	ctx := context.Background()
	k := s.core
	ids, err := k.suggestable(ctx, conv.Typed[c.FileID](files))
	if err != nil {
		return api.SuggestRun{}, err
	}
	k.Classifier.Enqueue(ids)
	out := api.SuggestRun{Scored: len(ids)}
	role, ok := k.matcherRole()
	if !ok || len(ids) == 0 {
		return out, nil
	}
	out.Queued = len(ids)
	now := api.JobNow{Code: api.NowPicked, Count: len(ids)}
	return out, storeError(k.queueChecks(ctx, role, ids, "", now), errNotBuilt())
}

// PlanForTag says what RunForTag would do.
func (s *SuggestService) PlanForTag(tag int64) (api.SuggestPlan, error) {
	ctx := context.Background()
	ids, err := s.core.tagFiles(ctx, c.TagID(tag))
	if err != nil {
		return api.SuggestPlan{}, err
	}
	return s.core.plan(ctx, ids, strconv.FormatInt(tag, 10))
}

// RunForTag puts the tag's check on its best matches first.
func (s *SuggestService) RunForTag(tag int64) (api.SuggestRun, error) {
	ctx := context.Background()
	k := s.core
	ids, err := k.tagFiles(ctx, c.TagID(tag))
	if err != nil {
		return api.SuggestRun{}, err
	}
	role, _ := k.matcherRole() // tagFiles refused the tag without one
	now := api.JobNow{Code: api.NowTag, Path: k.tagNameOf(ctx, c.TagID(tag)), Count: len(ids)}
	err = k.queueChecks(ctx, role, ids, strconv.FormatInt(tag, 10), now)
	return api.SuggestRun{Queued: len(ids)}, storeError(err, errNotBuilt())
}

// Status is how far the checks are.
func (s *SuggestService) Status() (api.SuggestProgress, error) {
	if s.core.Describe == nil {
		return api.SuggestProgress{State: api.JobIdle}, nil
	}
	st, err := s.core.Describe.Checking(context.Background())
	return st, storeError(err, errNotBuilt())
}

// queueChecks puts the files' checks first, a new count once none waits;
// the Queue's line names what asked (now).
func (k *Core) queueChecks(ctx context.Context, role models.Role, files []c.FileID, arg string, now api.JobNow) error {
	if err := k.Describe.startChecks(ctx); err != nil {
		return err
	}
	k.Describe.asked(now)
	if err := k.Describe.ensureTask(ctx, role, c.JobMatch, files, c.PrioritySelection, arg); err != nil {
		return err
	}
	k.Describe.suggestProgress(ctx)
	return nil
}

// plan is a run's plan over the files, each checked for the tag of arg,
// or step 1's shortlist for "".
func (k *Core) plan(ctx context.Context, files []c.FileID, arg string) (api.SuggestPlan, error) {
	out := api.SuggestPlan{Files: len(files), Ask: len(files) > api.SuggestAskOver}
	role, ok := k.matcherRole()
	if !ok {
		out.Reason = api.ReasonNoDescriptionModel
		out.Seconds = min(1, len(files))
		return out, nil
	}
	jobs := make([]c.Job, len(files))
	for i, f := range files {
		jobs[i] = c.Job{ID: c.JobID(i + 1), File: f, Arg: arg}
	}
	checks, err := k.tagChecks(ctx, jobs)
	if err != nil {
		return api.SuggestPlan{}, storeError(err, errNotBuilt())
	}
	for _, tags := range checks {
		if len(tags) > 0 {
			out.Checks++
		}
	}
	out.Model = true
	out.Seconds = max(min(1, len(files)), k.Describe.estimate(role, out.Checks))
	return out, nil
}

// matcherRole is the description model's role while it checks tags.
func (k *Core) matcherRole() (models.Role, bool) {
	if k.Describe == nil || k.Models == nil {
		return models.Role{}, false
	}
	role, ok := k.Models.Registry().Captioner()
	return role, ok && role.Matcher != nil
}

// suggestable are the files "Suggest tags" covers: the library's images
// among them that the worker decodes. Without an image similarity model
// it is not offered.
func (k *Core) suggestable(ctx context.Context, files []c.FileID) ([]c.FileID, error) {
	if k.Classifier == nil {
		return nil, errEmbedderNotInUse()
	}
	if _, ok := k.Classifier.Model(); !ok {
		return nil, errEmbedderNotInUse()
	}
	if len(files) == 0 {
		return []c.FileID{}, nil
	}
	ids, err := k.Lib.QueryIDs(ctx, c.Query{WholeLibrary: true, Only: files, Kinds: []c.MediaKind{c.KindImage}, ShowHidden: true, Nsfw: k.Nsfw()})
	if err != nil {
		return nil, storeError(err, errNotBuilt())
	}
	if k.Describe != nil {
		ids, err = k.Describe.decodable(ctx, ids)
	}
	return ids, storeError(err, errNotBuilt())
}

// tagFiles are the files a tag's check covers: its best matches as Find
// images for this tag ranks them (rankTag), not answered, at most api.SuggestTagFiles. The tag
// needs a description, and the description model.
func (k *Core) tagFiles(ctx context.Context, tag c.TagID) ([]c.FileID, error) {
	if k.Classifier == nil {
		return nil, errEmbedderNotInUse()
	}
	all, err := k.Lib.Tags(ctx, "")
	if err != nil {
		return nil, storeError(err, errNotBuilt())
	}
	i := slices.IndexFunc(all, func(t c.Tag) bool { return t.ID == tag })
	switch {
	case i < 0:
		return nil, errTagUnknown()
	case all[i].Description == "":
		return nil, errTagNotDescribed(tag)
	}
	if _, ok := k.matcherRole(); !ok {
		return nil, errNoDescriptionModel()
	}
	answered, err := k.answeredFiles(ctx, tag)
	if err != nil {
		return nil, storeError(err, errTagUnknown())
	}
	ranked, err := k.Classifier.rankTag(ctx, tag, api.SuggestTagFiles+len(answered))
	if err != nil {
		return nil, tagMatchError(err, tag)
	}
	out := []c.FileID{}
	for _, m := range ranked.matches {
		if !answered[m.File] && len(out) < api.SuggestTagFiles {
			out = append(out, m.File)
		}
	}
	return out, nil
}

// tagNameOf is a tag's name, "" for one not known.
func (k *Core) tagNameOf(ctx context.Context, tag c.TagID) string {
	all, err := k.Lib.Tags(ctx, "")
	if err != nil {
		return ""
	}
	i := slices.IndexFunc(all, func(t c.Tag) bool { return t.ID == tag })
	if i < 0 {
		return ""
	}
	return all[i].Name
}

// PlanLibrary is the whole-library switch, and what the library's checks
// would take: every settled library image walked in chunks.
func (s *SuggestService) PlanLibrary() (api.SuggestLibrary, error) {
	ctx := context.Background()
	k := s.core
	if k.Describe == nil {
		return api.SuggestLibrary{Reason: api.ReasonNoDescriptionModel}, nil
	}
	out := api.SuggestLibrary{On: k.Describe.library.Load()}
	role, ok := k.matcherRole()
	if out.Reason = libraryRefusal(k, ok); out.Reason != "" {
		return out, nil
	}
	described, err := k.Describe.describedTags(ctx)
	if err != nil || described == 0 {
		out.Reason = api.ReasonNoDescribedTag
		return out, storeError(err, errNotBuilt())
	}
	out.Checks, err = k.libraryChecks(ctx)
	out.Seconds = k.Describe.estimate(role, out.Checks)
	return out, storeError(err, errNotBuilt())
}

// libraryRefusal is why the library cannot be checked: no description
// model, or no image similarity model for step 1; "" when it can.
func libraryRefusal(k *Core, model bool) string {
	switch {
	case !model:
		return api.ReasonNoDescriptionModel
	case k.Classifier == nil:
		return api.ReasonNoEmbedder
	}
	if _, ok := k.Classifier.Model(); !ok {
		return api.ReasonNoEmbedder
	}
	return ""
}

// libraryChecks counts the library's images with a described tag to
// check, a chunk at a time.
func (k *Core) libraryChecks(ctx context.Context) (int, error) {
	n := 0
	for after := c.FileID(0); ; {
		files, next, err := k.Describe.libraryChunk(ctx, after)
		if err != nil {
			return 0, err
		}
		due, err := k.withChecks(ctx, files)
		if err != nil {
			return 0, err
		}
		n += len(due)
		if next == 0 {
			return n, nil
		}
		after = next
	}
}

// SetLibrary switches the whole-library check on or off.
func (s *SuggestService) SetLibrary(on bool) error {
	if s.core.Describe == nil {
		return errNoDescriptionModel()
	}
	return storeError(s.core.Describe.SetLibrary(context.Background(), on), errNotBuilt())
}
