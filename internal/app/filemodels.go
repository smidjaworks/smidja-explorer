package app

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/models"
	"reflib/internal/tagkey"

	c "reflib/internal/contracts"
)

// Which models read a file, and why a conditional one did not: the
// viewer's "Taggers on this file" (board 48).

// photoWhen is the photo tagger's condition while no model holds the role:
// the one its catalogue entries give.
var photoWhen = models.When{TagType: c.TagMedium, TagName: "photo", Min: 0.5}

// FileModels lists each role with a model, and the conditional roles, with
// what their model did with the file, in fileModelOrder.
func (s *RoleService) FileModels(file int64) ([]api.ModelOnFile, error) {
	ctx := context.Background()
	f := fileFacts{id: c.FileID(file)}
	if err := s.core.readFileFacts(ctx, &f); err != nil {
		return nil, err
	}
	running := s.core.activeRoles()
	out := []api.ModelOnFile{}
	for _, name := range fileModelOrder {
		role, ok := running[name]
		switch {
		case ok:
			m, err := s.core.modelOnFile(ctx, f, role)
			if err != nil {
				return nil, err
			}
			out = append(out, m)
		case slices.Contains(conditionalRoles, name):
			m := api.ModelOnFile{Role: string(name), State: api.ModelNoneActive}
			if err := s.core.explainCondition(ctx, f, name, photoWhen, &m); err != nil {
				return nil, err
			}
			out = append(out, m)
		}
	}
	return out, nil
}

// fileFacts is what the panel's models are told from: the file's
// evidence, its folder and the models whose job of it failed for good.
type fileFacts struct {
	id       c.FileID
	evidence []c.Evidence
	dir      string
	failed   map[string]bool // by model
}

// readFileFacts reads a file's facts; an unknown file is refused.
func (k *Core) readFileFacts(ctx context.Context, f *fileFacts) error {
	path, err := k.Lib.Path(ctx, f.id)
	if err != nil {
		return storeError(err, errFileUnknown())
	}
	f.dir = filepath.Dir(path)
	if f.evidence, err = k.Lib.EvidenceFor(ctx, f.id); err != nil {
		return storeError(err, errFileUnknown())
	}
	jobs, err := k.Lib.FailedJobs(ctx, c.JobDescribe, -1)
	if err != nil {
		return storeError(err, errNotBuilt())
	}
	f.failed = map[string]bool{}
	for _, j := range jobs {
		if j.File == f.id {
			f.failed[j.Model] = true
		}
	}
	return nil
}

// activeRoles are the roles with their active model, by name.
func (k *Core) activeRoles() map[c.ModelRole]models.Role {
	out := map[c.ModelRole]models.Role{}
	if k.Models == nil {
		return out
	}
	for _, r := range k.Models.Registry().Running(c.KindImage) {
		if !r.Pending {
			out[r.Name] = r
		}
	}
	return out
}

// modelOnFile is what a role's model did with the file.
func (k *Core) modelOnFile(ctx context.Context, f fileFacts, role models.Role) (api.ModelOnFile, error) {
	info := role.Info()
	m := api.ModelOnFile{Role: string(role.Name), Model: info.ID}
	if role.When != nil {
		if err := k.explainCondition(ctx, f, role.Name, *role.When, &m); err != nil {
			return m, err
		}
	}
	read, tags, ok := evidenceRead(f.evidence, info.Producer, info.ID)
	switch {
	case ok:
		m.State, m.ReadMs, m.Tags = api.ModelRead, ms(read.CreatedAt), tags
	case m.Why == api.WhyNotScored:
		m.State = api.ModelUndecided
	case matchesNot(m.Why, m.Score, m.Min):
		m.State = api.ModelNotForFile
	case f.failed[info.ID]:
		m.State = api.ModelFailed
	default:
		m.State, m.Held = api.ModelWaiting, k.heavyHeld()
	}
	return m, nil
}

// matchesNot says whether a condition's answer is no.
func matchesNot(why string, score, least float64) bool {
	switch why {
	case api.WhyRejected, api.WhyFolderNever:
		return true
	case api.WhyScore:
		return score < least
	}
	return false
}

// heavyHeld is why heavy work is held now, or empty.
func (k *Core) heavyHeld() string {
	if k.Governor == nil {
		return ""
	}
	_, reason := k.Governor.Allow(c.WorkHeavy)
	return reason
}

// evidenceRead is the latest row of a model's evidence on the file, and
// how many names its rows give.
func evidenceRead(rows []c.Evidence, producer, model string) (c.Evidence, int, bool) {
	var last c.Evidence
	found, tags := false, 0
	for _, e := range rows {
		if e.Producer != producer || e.Model != model {
			continue
		}
		if !found || e.CreatedAt.After(last.CreatedAt) {
			last = e
		}
		found = true
		tags += namesIn(e)
	}
	return last, tags, found
}

// namesIn is how many names a row of a tagger's evidence gives.
func namesIn(e c.Evidence) int {
	switch e.Kind {
	case c.EvidenceLabelScores:
		var ls c.LabelScores
		if json.Unmarshal(e.Payload, &ls) == nil {
			return len(ls.Labels)
		}
	case c.EvidenceRawTags:
		var raw []c.RawTag
		if json.Unmarshal(e.Payload, &raw) == nil {
			return len(raw)
		}
	}
	return 0
}

// explainCondition says why a conditional role reads the file or not, in
// the order FilesMatching decides: the owner's answer, the nearest
// folder's rule, the score.
func (k *Core) explainCondition(ctx context.Context, f fileFacts, role c.ModelRole, w models.When, m *api.ModelOnFile) error {
	m.Min = w.Min
	tag, err := k.conditionTag(ctx, w)
	if err != nil {
		return err
	}
	if state, err := k.tagStateOn(ctx, f.id, tag); err != nil || state != "" {
		m.Why = map[c.TagState]string{c.TagConfirmed: api.WhyConfirmed, c.TagRejected: api.WhyRejected}[state]
		return err
	}
	if rule, err := k.nearestRule(ctx, f.dir, role); err != nil || rule.Mode != "" {
		m.Why, m.Folder = folderWhy(rule.Mode), rule.Path
		return err
	}
	return k.explainScore(ctx, f.id, tag, m)
}

// folderWhy is the reason a folder's rule of the mode gives.
func folderWhy(mode c.RoleMode) string {
	if mode == c.RoleAlways {
		return api.WhyFolderAlways
	}
	return api.WhyFolderNever
}

// conditionTag is the tag a condition names, 0 when there is none.
func (k *Core) conditionTag(ctx context.Context, w models.When) (c.TagID, error) {
	tags, err := k.Lib.Tags(ctx, w.TagType)
	if err != nil {
		return 0, storeError(err, errTagUnknown())
	}
	for _, t := range tags {
		if tagkey.Fold(t.Name) == tagkey.Fold(w.TagName) {
			return t.ID, nil
		}
	}
	return 0, nil
}

// tagStateOn is the owner's answer of the tag on the file: confirmed,
// rejected, or empty.
func (k *Core) tagStateOn(ctx context.Context, file c.FileID, tag c.TagID) (c.TagState, error) {
	if tag == 0 {
		return "", nil
	}
	as, err := k.Lib.Assignments(ctx, file)
	if err != nil {
		return "", storeError(err, errFileUnknown())
	}
	for _, a := range as {
		if a.Tag == tag && (a.State == c.TagConfirmed || a.State == c.TagRejected) {
			return a.State, nil
		}
	}
	return "", nil
}

// nearestRule is the rule of the role on the folder or the nearest folder
// above it; a zero rule when none has one.
func (k *Core) nearestRule(ctx context.Context, dir string, role c.ModelRole) (c.RoleRule, error) {
	rules, err := k.Lib.RoleRules(ctx)
	if err != nil {
		return c.RoleRule{}, storeError(err, errNotBuilt())
	}
	var best c.RoleRule
	for _, r := range rules {
		if r.Role == role && under(dir, r.Path) && len(r.Path) > len(best.Path) {
			best = r
		}
	}
	return best, nil
}

// under says whether path is folder or inside it, without regard to case.
func under(path, folder string) bool {
	p, f := strings.ToLower(filepath.Clean(path)), strings.ToLower(filepath.Clean(folder))
	return p == f || strings.HasPrefix(p, strings.TrimSuffix(f, string(filepath.Separator))+string(filepath.Separator))
}

// explainScore says the condition's score on the file, or that it has none.
func (k *Core) explainScore(ctx context.Context, file c.FileID, tag c.TagID, m *api.ModelOnFile) error {
	model, err := k.embedder(ctx)
	if err != nil {
		return storeError(err, errNotBuilt())
	}
	m.Why = api.WhyNotScored
	switch {
	case tag == 0: // a condition on no tag never matches
		m.Why = api.WhyScore
		return nil
	case model == "":
		return nil
	}
	scores, err := k.Lib.ConditionScores(ctx, tag, model, []c.FileID{file})
	if err != nil {
		return storeError(err, errNotBuilt())
	}
	if score, ok := scores[file]; ok {
		m.Why, m.Score = api.WhyScore, share(float64(score))
	}
	return nil
}
