package memlib

import (
	"cmp"
	"context"
	"encoding/json"
	"maps"
	"math"
	"slices"
	"time"

	"reflib/internal/tags/tagkey"

	c "reflib/internal/contracts"
)

// What library.db keeps for phase 4 (ADR 0047 §10), in memory: the models
// and their roles, the backlog's reads, the folders' rules for a role and
// the condition scores. The classifier's tables, the census and the
// look-alike answers are in classifier.go.

// roleKey is a folder's rule for a role.
type roleKey struct {
	dir  c.DirID
	role c.ModelRole
}

// scoreKey is a file's condition score for a tag under a model.
type scoreKey struct {
	file  c.FileID
	tag   c.TagID
	model string
}

// ruleKey is a tag's classifier rule for a model.
type ruleKey struct {
	tag   c.TagID
	model string
}

// phase4 is the state of the tables phase 4 adds.
type phase4 struct {
	models     map[string]c.InstalledModel
	roles      map[c.ModelRole]c.RoleSlot
	roleRules  map[roleKey]c.RoleMode
	scores     map[scoreKey]float32
	rules      map[ruleKey]c.ClassifierRule
	census     map[string]int
	lookalikes map[c.LookalikePair]bool
	classDue   classDue
	autoRules  map[c.TagID]c.AutoRule
	autoTagged map[fileTag]time.Time // the run that tagged the file
	// staleVectors are the files whose stored vectors are of older content.
	staleVectors map[c.FileID]bool
}

func newPhase4() phase4 {
	return phase4{
		models: map[string]c.InstalledModel{}, roles: map[c.ModelRole]c.RoleSlot{},
		roleRules: map[roleKey]c.RoleMode{}, scores: map[scoreKey]float32{},
		rules: map[ruleKey]c.ClassifierRule{}, census: map[string]int{},
		lookalikes: map[c.LookalikePair]bool{}, classDue: newClassDue(),
		autoRules: map[c.TagID]c.AutoRule{}, autoTagged: map[fileTag]time.Time{},
		staleVectors: map[c.FileID]bool{},
	}
}

// seededMedia are the medium tags a new library has, as sqlitelib's
// baseline migration seeds them (ADR 0047 §8).
var seededMedia = [][2]string{
	{"photo", "a photograph"},
	{"illustration", "a digital illustration or painting"},
	{"sketch", "a rough pencil or ink sketch"},
	{"3D render", "a 3D rendered image"},
	{"screenshot", "a screenshot of a computer screen, an app or a game"},
	{"pixel art", "pixel art"},
	{"AI-generated", "an AI-generated image"},
}

// seedMedia puts the medium tags in a new library.
func (l *Library) seedMedia() {
	for _, m := range seededMedia {
		l.nextTag++
		l.tags[l.nextTag] = c.Tag{ID: l.nextTag, Type: c.TagMedium, Name: m[0], Description: m[1], Media: c.TagForAny}
	}
}

// dropPhase4File does what the foreign keys do when a file goes. The lock
// is held.
func (l *Library) dropPhase4File(id c.FileID) {
	maps.DeleteFunc(l.scores, func(k scoreKey, _ float32) bool { return k.file == id })
	maps.DeleteFunc(l.lookalikes, func(p c.LookalikePair, _ bool) bool { return p.File == id || p.Anchor == id })
	maps.DeleteFunc(l.autoTagged, func(k fileTag, _ time.Time) bool { return k.file == id })
	delete(l.staleVectors, id)
}

// dropPhase4Tag does what the foreign keys do when a tag goes. The lock is
// held.
func (l *Library) dropPhase4Tag(tag c.TagID) {
	maps.DeleteFunc(l.scores, func(k scoreKey, _ float32) bool { return k.tag == tag })
	maps.DeleteFunc(l.rules, func(k ruleKey, _ c.ClassifierRule) bool { return k.tag == tag })
	l.classDue.forget(tag)
	delete(l.autoRules, tag)
	maps.DeleteFunc(l.autoTagged, func(k fileTag, _ time.Time) bool { return k.tag == tag })
}

// dropRoleRules does what the foreign keys do when a folder goes. The lock
// is held.
func (l *Library) dropRoleRules(dir c.DirID) {
	maps.DeleteFunc(l.roleRules, func(k roleKey, _ c.RoleMode) bool { return k.dir == dir })
}

// ---- models ----

// copyModel is a model as stored or read: its own copy of the lists.
func copyModel(m c.InstalledModel) c.InstalledModel {
	m.Manifest = slices.Clone(m.Manifest)
	if len(m.Manifest) == 0 {
		m.Manifest = json.RawMessage("{}")
	}
	labels := make([]c.Label, len(m.Labels))
	for i, lb := range m.Labels {
		lb.Series = slices.Clone(lb.Series)
		if lb.Series == nil {
			lb.Series = []string{}
		}
		labels[i] = lb
	}
	m.Labels = labels
	return m
}

func (l *Library) PutModel(_ context.Context, m c.InstalledModel) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if m.InstalledAt.IsZero() {
		m.InstalledAt = l.Clock()
	}
	if m.State == "" {
		m.State = c.ModelDownloading
	}
	l.models[m.ID] = copyModel(m)
	return nil
}

func (l *Library) Models(context.Context) ([]c.InstalledModel, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]c.InstalledModel, 0, len(l.models))
	for _, id := range slices.Sorted(maps.Keys(l.models)) {
		out = append(out, copyModel(l.models[id]))
	}
	return out, nil
}

func (l *Library) Model(_ context.Context, id string) (c.InstalledModel, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	m, ok := l.models[id]
	if !ok {
		return c.InstalledModel{}, c.ErrNoRow
	}
	return copyModel(m), nil
}

func (l *Library) SetModelState(_ context.Context, id string, state c.ModelState, detail string) error {
	return editValue(l, l.models, id, func(m *c.InstalledModel) {
		if m.State == c.ModelDisabled && state != c.ModelDisabled {
			m.Crashes = 0
		}
		m.State, m.StateDetail = state, detail
	})
}

func (l *Library) QueueModel(_ context.Context, id string, at int64) error {
	return editValue(l, l.models, id, func(m *c.InstalledModel) {
		if m.State == c.ModelDisabled {
			m.Crashes = 0
		}
		m.State, m.StateDetail, m.QueuedAt = c.ModelQueued, "", at
	})
}

func (l *Library) SetDownload(_ context.Context, id string, done, total int64) error {
	return editValue(l, l.models, id, func(m *c.InstalledModel) { m.BytesDone, m.BytesTotal = done, total })
}

func (l *Library) AcceptLicence(_ context.Context, id, sha256 string, at time.Time) error {
	return editValue(l, l.models, id, func(m *c.InstalledModel) { m.LicenceSHA256, m.LicenceAccepted = sha256, at })
}

func (l *Library) DeleteModel(_ context.Context, id string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.models[id]; !ok {
		return c.ErrNoRow
	}
	var touched []c.FileID
	l.evidence = slices.DeleteFunc(l.evidence, func(e c.Evidence) bool {
		if e.Model == id {
			touched = append(touched, e.File)
		}
		return e.Model == id
	})
	l.markDue(false, touched...)
	maps.DeleteFunc(l.jobs, func(_ c.JobID, j *c.Job) bool { return j.Model == id })
	delete(l.models, id)
	for role, slot := range l.roles {
		if slot.Active == id {
			slot.Active = ""
		}
		if slot.Pending == id {
			slot.Pending = ""
		}
		l.roles[role] = slot
	}
	return nil
}

func (l *Library) Roles(context.Context) ([]c.RoleSlot, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]c.RoleSlot, 0, len(l.roles))
	for _, role := range slices.Sorted(maps.Keys(l.roles)) {
		out = append(out, l.roles[role])
	}
	return out, nil
}

func (l *Library) SetActive(_ context.Context, role c.ModelRole, id string) error {
	return l.changeRole(role, id, func(s *c.RoleSlot) error {
		s.Active = id
		return nil
	})
}

func (l *Library) SetPending(_ context.Context, role c.ModelRole, id string) error {
	return l.changeRole(role, id, func(s *c.RoleSlot) error {
		s.Pending = id
		return nil
	})
}

func (l *Library) PromotePending(_ context.Context, role c.ModelRole) error {
	return l.changeRole(role, "", func(s *c.RoleSlot) error {
		if s.Pending == "" {
			return c.ErrNoRow
		}
		s.Active, s.Pending = s.Pending, ""
		return nil
	})
}

// changeRole changes a role's slot; the pending describe jobs of a model
// that left every role go.
func (l *Library) changeRole(role c.ModelRole, id string, change func(s *c.RoleSlot) error) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.models[id]; id != "" && !ok {
		return c.ErrNoRow
	}
	slot := l.roles[role]
	slot.Role = role
	before := []string{slot.Active, slot.Pending}
	if err := change(&slot); err != nil {
		return err
	}
	l.roles[role] = slot
	for _, left := range before {
		if left != "" && !l.holdsRole(left) {
			maps.DeleteFunc(l.jobs, func(_ c.JobID, j *c.Job) bool {
				return j.Kind == c.JobDescribe && j.Model == left && j.State == c.JobPending
			})
		}
	}
	return nil
}

// holdsRole says whether a model is active or pending in a role. The lock
// is held.
func (l *Library) holdsRole(id string) bool {
	for _, s := range l.roles {
		if s.Active == id || s.Pending == id {
			return true
		}
	}
	return false
}

// ---- the backlog ----

// settled says whether a file's new-file claim has settled (ADR 0043). The
// lock is held.
func (l *Library) settled(id c.FileID) bool {
	return !l.fresh[id] && len(l.choices[id]) == 0
}

// meetsNeed says a row is what a scan needs: the producer's, or the
// owner's own description where the captioner's is needed.
func meetsNeed(e c.Evidence, needs string) bool {
	return e.Producer == needs ||
		(needs == c.ProducerCaptioner && e.Producer == c.ProducerManual && e.Kind == c.EvidenceOwnCaption)
}

func (l *Library) Unsettled(_ context.Context, files []c.FileID) ([]c.FileID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := []c.FileID{}
	for _, id := range files {
		if l.files[id] != nil && !l.settled(id) {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

func (l *Library) DescribeDue(_ context.Context, s c.DescribeScan) ([]c.FileID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	described, needed := map[c.FileID]bool{}, map[c.FileID]bool{}
	for _, e := range l.evidence {
		if s.Producer != "" && e.Producer == s.Producer && e.Model == s.Model {
			described[e.File] = true
		}
		if meetsNeed(e, s.Needs) {
			needed[e.File] = true
		}
	}
	named := l.withNewNames()
	out := []c.FileID{}
	for _, id := range l.sortedFiles() {
		if len(out) >= s.Limit {
			break
		}
		if l.scanned(s, id) && !described[id] && (s.Needs == "" || needed[id]) && (!s.NewNames || named[id]) {
			out = append(out, id)
		}
	}
	return out, nil
}

func (l *Library) CountDescribeLeft(ctx context.Context, q c.DescribeLeft) (int, error) {
	s := q.Scan
	s.After, s.Limit = 0, math.MaxInt
	due, err := l.DescribeDue(ctx, s)
	if err != nil {
		return 0, err
	}
	match := map[c.FileID]c.Matching{}
	if q.Cond != nil {
		if match, err = l.FilesMatching(ctx, due, q.Role, *q.Cond); err != nil {
			return 0, err
		}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, id := range due {
		wanted := q.Cond == nil || match[id] == c.MatchYes || l.confirmedAny(id, q.Examples)
		if wanted && l.hasNeeded(id, s.Needs, q.NeedsModel) && !l.failedFor(id, s.Producer, s.Model) {
			n++
		}
	}
	return n, nil
}

// confirmedAny says whether one of the tags is confirmed on the file.
// l.mu is held.
func (l *Library) confirmedAny(id c.FileID, tags []c.TagID) bool {
	return slices.ContainsFunc(tags, func(t c.TagID) bool { return l.assigned[id][t].State == c.TagConfirmed })
}

// hasNeeded says whether the file has the producer's evidence of the
// model; true when no model is asked for. l.mu is held.
func (l *Library) hasNeeded(id c.FileID, producer, model string) bool {
	if producer == "" || model == "" {
		return true
	}
	return slices.ContainsFunc(l.evidence, func(e c.Evidence) bool {
		return e.File == id && e.Producer == producer && e.Model == model
	})
}

// failedFor says whether the file's describe job of the producer and
// model failed for good. l.mu is held.
func (l *Library) failedFor(id c.FileID, producer, model string) bool {
	for _, j := range l.jobs {
		if j.File == id && j.Kind == c.JobDescribe && j.State == c.JobFailed && j.Producer == producer && j.Model == model {
			return true
		}
	}
	return false
}

// scanned says whether a file is one a describe scan reads: after its
// cursor, merged now, of its kinds and extensions, its claim settled.
// l.mu is held.
func (l *Library) scanned(s c.DescribeScan, id c.FileID) bool {
	f := l.files[id]
	return id > s.After && l.counted(id) && slices.Contains(s.Kinds, f.Kind) && slices.Contains(s.Exts, c.FileExt(f.Name)) && l.settled(id)
}

// withNewNames are the files with a new name waiting. l.mu is held.
func (l *Library) withNewNames() map[c.FileID]bool {
	out := map[c.FileID]bool{}
	for _, it := range l.reviews {
		if it.Kind == c.ReviewUnresolved {
			out[it.File] = true
		}
	}
	return out
}

func (l *Library) CountModelJobs(_ context.Context, producer, model string) (c.JobCounts, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	var out c.JobCounts
	for _, j := range l.jobs {
		if j.Kind != c.JobDescribe || j.Producer != producer || j.Model != model {
			continue
		}
		switch j.State {
		case c.JobPending:
			out.Pending++
		case c.JobRunning:
			out.Running++
		case c.JobFailed:
			out.Failed++
		}
	}
	return out, nil
}

// ---- which files a conditional role runs on ----

func (l *Library) SetRoleRule(_ context.Context, step c.StepID, dir c.DirID, role c.ModelRole, mode c.RoleMode) error {
	return l.inStep(step, func() error {
		l.mu.Lock()
		defer l.mu.Unlock()
		if l.dirs[dir] == nil {
			return c.ErrNoRow
		}
		if mode == "" {
			delete(l.roleRules, roleKey{dir, role})
		} else {
			l.roleRules[roleKey{dir, role}] = mode
		}
		return nil
	})
}

func (l *Library) RoleRules(context.Context) ([]c.RoleRule, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]c.RoleRule, 0, len(l.roleRules))
	for k, mode := range l.roleRules {
		out = append(out, c.RoleRule{Dir: k.dir, Path: l.dirs[k.dir].Path, Role: k.role, Mode: mode})
	}
	slices.SortFunc(out, func(a, b c.RoleRule) int {
		if ka, kb := c.PathKey(a.Path), c.PathKey(b.Path); ka != kb {
			return cmp.Compare(ka, kb)
		}
		return cmp.Compare(a.Role, b.Role)
	})
	return out, nil
}

func (l *Library) FilesMatching(_ context.Context, files []c.FileID, role c.ModelRole, cond c.RoleCondition) (map[c.FileID]c.Matching, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	tag, ok := l.tagNamed(cond.TagType, cond.TagName)
	out := map[c.FileID]c.Matching{}
	for _, id := range files {
		f := l.files[id]
		if f == nil {
			continue
		}
		state := c.TagState("")
		if ok {
			state = l.assigned[id][tag].State
		}
		switch rule := l.nearestRule(f.Dir, role); {
		case state == c.TagConfirmed:
			out[id] = c.MatchYes
		case state == c.TagRejected:
			out[id] = c.MatchNo
		case rule == c.RoleAlways:
			out[id] = c.MatchYes
		case rule == c.RoleNever:
			out[id] = c.MatchNo
		default:
			out[id] = l.conditionOf(id, tag, ok, cond)
		}
	}
	return out, nil
}

// tagNamed finds the tag of a kind with the name. The lock is held.
func (l *Library) tagNamed(t c.TagType, name string) (c.TagID, bool) {
	key := tagkey.Fold(name)
	for id, tag := range l.tags {
		if tag.Type == t && tagkey.Fold(tag.Name) == key {
			return id, true
		}
	}
	return 0, false
}

// nearestRule is the rule of the nearest folder for the role, from the
// folder up; "" when none has one. The lock is held.
func (l *Library) nearestRule(dir c.DirID, role c.ModelRole) c.RoleMode {
	for dir != 0 {
		if mode, ok := l.roleRules[roleKey{dir, role}]; ok {
			return mode
		}
		d := l.dirs[dir]
		if d == nil {
			break
		}
		dir = d.Parent
	}
	return ""
}

// conditionOf answers the condition from the condition score, the owner's
// state of the tag and the folders' rules having said nothing. The lock is
// held.
func (l *Library) conditionOf(id c.FileID, tag c.TagID, known bool, cond c.RoleCondition) c.Matching {
	if !known {
		return c.MatchNo
	}
	score, ok := l.scores[scoreKey{id, tag, cond.Model}]
	switch {
	case !ok:
		return c.MatchUndecided
	case float64(score) >= cond.Min:
		return c.MatchYes
	}
	return c.MatchNo
}

func (l *Library) PutConditionScores(_ context.Context, tag c.TagID, model string, scores map[c.FileID]float32) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.tags[tag]; !ok {
		return c.ErrNoRow
	}
	for f, s := range scores {
		if l.files[f] != nil {
			l.scores[scoreKey{f, tag, model}] = s
		}
	}
	return nil
}

func (l *Library) ConditionScores(_ context.Context, tag c.TagID, model string, files []c.FileID) (map[c.FileID]float32, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := map[c.FileID]float32{}
	for _, f := range files {
		if s, ok := l.scores[scoreKey{f, tag, model}]; ok {
			out[f] = s
		}
	}
	return out, nil
}
