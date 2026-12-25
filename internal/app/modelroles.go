package app

import (
	"context"
	"slices"
	"strings"
	"sync"

	"reflib/internal/api"
	"reflib/internal/app/feature/outside"
	"reflib/internal/classify"
	"reflib/internal/conv"
	"reflib/internal/merge"
	"reflib/internal/models"

	c "reflib/internal/contracts"
)

// The models in their roles (ADR 0047 §15): the registry, built from the
// installed models and model_roles, and built again when a role changes;
// the merge, the scheduler, the census and the clean-up follow it.

// ModelRoles holds the registry. The zero value is not usable; call
// NewModelRoles.
type ModelRoles struct {
	lib  c.ModelStore
	read models.Reader
	run  models.Runners
	// Promoted is called after a pending model became the active one: the
	// clean-up gives the old model's room back. nil calls nothing.
	Promoted func()
	// Announce tells the UI a switch ended: models.changed. nil tells no
	// one.
	Announce func()

	mu        sync.Mutex
	reg       *models.Registry
	listeners []func(*models.Registry)
	begun     int // the builds begun
	shown     int // the build whose registry is reg: an older one finishing later is dropped
}

// NewModelRoles reads the models' entries with read and runs them with
// run. Its registry is empty until Rebuild.
func NewModelRoles(lib c.ModelStore, read models.Reader, run models.Runners) *ModelRoles {
	return &ModelRoles{lib: lib, read: read, run: run, reg: &models.Registry{}}
}

// Registry is the registry now; never nil.
func (m *ModelRoles) Registry() *models.Registry {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.reg
}

// OnChange is told each registry built after it.
func (m *ModelRoles) OnChange(fn func(*models.Registry)) {
	m.mu.Lock()
	m.listeners = append(m.listeners, fn)
	m.mu.Unlock()
}

// Rebuild builds the registry again from the store: at start, and after a
// model or a role changed.
func (m *ModelRoles) Rebuild(ctx context.Context) error {
	m.mu.Lock()
	m.begun++
	build := m.begun
	m.mu.Unlock()
	reg, err := models.Build(ctx, m.lib, m.read, m.run)
	if err != nil {
		return err
	}
	m.mu.Lock()
	if build < m.shown { // a later build read the store after this one did
		m.mu.Unlock()
		return nil
	}
	m.reg, m.shown = reg, build
	listeners := slices.Clone(m.listeners)
	m.mu.Unlock()
	for _, fn := range listeners {
		fn(reg)
	}
	return nil
}

// Promote makes a role's pending model the active one (ADR 0014), builds
// the registry again, and has the clean-up give the old model's room back.
// Only a model the manager has as ready enters a role.
func (m *ModelRoles) Promote(ctx context.Context, role c.ModelRole) error {
	if err := m.pendingReady(ctx, role); err != nil {
		return err
	}
	if err := m.lib.PromotePending(ctx, role); err != nil {
		return err
	}
	if err := m.Rebuild(ctx); err != nil {
		return err
	}
	if m.Promoted != nil {
		m.Promoted()
	}
	if m.Announce != nil {
		m.Announce()
	}
	return nil
}

// endSwitch promotes a role whose pending model has described the library
// (the scheduler's SwitchDone).
func (m *ModelRoles) endSwitch(ctx context.Context, role c.ModelRole) {
	if err := m.Promote(ctx, role); err != nil {
		serversLog.Error("the switch of a role", "role", role, "err", err)
	}
}

// pendingReady refuses a role whose pending model is not ready: still
// downloading or checking, failed, or disabled.
func (m *ModelRoles) pendingReady(ctx context.Context, role c.ModelRole) error {
	slots, err := m.lib.Roles(ctx)
	if err != nil {
		return err
	}
	for _, s := range slots {
		if s.Role != role || s.Pending == "" {
			continue
		}
		row, err := m.lib.Model(ctx, s.Pending)
		if err != nil {
			return err
		}
		if row.State != c.ModelReady {
			return errModelNotReady(s.Pending, string(row.State))
		}
	}
	return nil
}

// keepsData says whether vectors.db keeps the data of a role's models:
// an embedder's vectors, a face recogniser's, and the faces a detector
// found (ADR 0065 §5).
func keepsData(role c.ModelRole) bool {
	return strings.HasPrefix(string(role), "embedder:") || role == c.RoleRecogniserFace || role == c.RoleDetectorFace
}

// KeepModels are the models whose data vectors.db keeps: those in an
// embedder's role or a face model's, active or pending, whatever their
// state.
func (m *ModelRoles) KeepModels(ctx context.Context) ([]string, error) {
	roles, err := m.lib.Roles(ctx)
	if err != nil {
		return nil, err
	}
	var out []string
	for _, r := range roles {
		if !keepsData(r.Role) {
			continue
		}
		for _, id := range []string{r.Active, r.Pending} {
			if id != "" {
				out = append(out, id)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

// MergeModels are the counted models with their trust (ADR 0047 §8): each
// model in a role at its catalogue entry's trust, and for each embedder in
// a role the classifier's rule kinds on it. A face recogniser is not an
// embedder of pictures: the rules on its vectors are the match by face's,
// counted at the recogniser's trust (ADR 0065 §7).
func MergeModels(reg *models.Registry) []merge.ModelTrust {
	var out []merge.ModelTrust
	for _, info := range reg.CountedModels() {
		out = append(out, merge.ModelTrust{Producer: info.Producer, Model: info.ID, Trust: info.Trust, Vocabulary: info.Vocabulary})
		if info.Producer != c.ProducerEmbedder || !info.Reads(c.ViewImage) {
			continue // the classifier's rules are on an image embedder only
		}
		out = append(out, classify.Trusts(info.ID)...)
	}
	if role, ok := reg.FaceRecogniser(); ok {
		out = append(out, classify.FaceTrusts(role.Info().ID, role.Info().Trust)...)
	}
	return out
}

// UseModels has the merge count the models in roles, the scheduler run
// them, held by the core's governor, and the clean-up keep their vectors,
// each following a change of roles; then builds the registry once. Call it
// after UseMerge and UseBacklog, with the scheduler made and the census,
// if any.
func (k *Core) UseModels(roles *ModelRoles, d *Describe, census *Census) {
	k.Models, k.Describe, k.Census = roles, d, census
	if d != nil {
		k.wireDescribe(d)
	}
	if census != nil {
		k.wireCensus(census)
	}
	k.followRoles(roles, d, census)
	roles.Promoted = func() { // the clean-up as it is then: made before or after
		if k.Cleanup != nil {
			k.Cleanup.RunNow()
		}
	}
	if err := roles.Rebuild(context.Background()); err != nil {
		serversLog.Error("the models in their roles", "err", err)
	}
}

// wireDescribe gives the scheduler its events, its hold, its lines of the
// Queue (one per model in a role), the stand-ins and the governor.
func (k *Core) wireDescribe(d *Describe) {
	d.Hides = k.hidesPath
	d.HasPicture = func(f c.File) bool { return k.Thumbs == nil || k.Thumbs.HasPicture(f) }
	d.Emit = k.Send
	d.embedded.Add(k.Embedded.Call)
	d.textsRead.Add(k.textsRead.Call)
	d.facesRead.Add(k.facesRead.Call)
	d.Described = func(files []c.FileID) { k.Described.Add(conv.Plain(files)...) }
	k.Runner.Add(d)
	d.Held = k.Runner.Hold(api.JobDescribe, false, d.Held) // the governor is read apart, for its reason
	d.Jobs = k.Jobs
	k.Jobs.Models = d.Lines
	d.loadDescribeAll(context.Background())
	d.Work = k.Work
	k.Work.Roles = d.filled
	if x, ok := d.extractor(); ok {
		x.standIns = k.HeldStandIns()
		d.extract = x
	}
	if k.Governor != nil {
		d.UseGovernor(k.Governor)
	}
}

// wireCensus gives the census its hold, its line and what it tells.
func (k *Core) wireCensus(census *Census) {
	k.Runner.Add(census)
	if census.Counted == nil {
		census.Counted = func() { k.Counts.SendReview(context.Background()) }
	}
	if census.NamesCounted == nil {
		census.NamesCounted = k.namesCounted
	}
}

// followRoles has the merge, the scheduler and the census follow a change
// of the models in their roles.
func (k *Core) followRoles(roles *ModelRoles, d *Describe, census *Census) {
	roles.OnChange(func(reg *models.Registry) {
		k.Jobs.Changed()
		if k.Merge != nil {
			k.Merge.SetModels(MergeModels(reg))
		}
		if d != nil {
			d.RolesChanged()
		}
		if census != nil {
			census.RolesChanged(reg)
		}
	})
	roles.OnChange(k.RolesChanged.Call) // after the core's own, as the jobs that follow it were
	if d != nil {
		d.SwitchDone = roles.endSwitch
	}
}

// claiming has the asks wait while a new file's claim settles
// (Describe.Claiming).
func (k *Core) claiming() func() {
	if k.Describe == nil {
		return func() {}
	}
	return k.Describe.Claiming()
}

// claimSettled gives a file whose new-file claim settled its describe jobs
// at once (ADR 0047 §17): found is the row it had until then, now the one
// it has, another when it took back that of a missing file.
func (k *Core) claimSettled(ctx context.Context, found, now c.FileID) {
	if k.Describe == nil {
		return
	}
	if found != now {
		k.Describe.movedInAsks(ctx, found, now)
	}
	if err := k.Describe.EnsureFiles(ctx, []c.FileID{now}); err != nil {
		describeLog.Error("the jobs of files just claimed", "err", err)
	}
}

// UseClassifier has the classifier run on the active embedder with its
// scale, held by the core's governor as heavy work besides its own hold, keep the condition scores of the roles' conditions, and score
// the files the scheduler embeds. Call it after UseModels.
func (k *Core) UseClassifier(cl *Classifier) {
	k.Classifier = cl
	k.Runner.Add(cl)
	roles := k.Models
	cl.Model = func() (ClassifierModel, bool) {
		reg := roles.Registry()
		e, ok := reg.Embedder(c.KindImage)
		if !ok {
			return ClassifierModel{}, false
		}
		return ClassifierModel{Embedder: e, Scale: outside.ScaleOf(reg, e.Info().ID), Ready: reg.ReadyRules(e.Info().ID), Trained: trainedRule(e.Info().ID)}, true
	}
	if conds := roles.Registry().Conditions(); len(conds) > 0 {
		cl.Watched = conv.Map(conds, func(w models.When) c.RoleCondition {
			return c.RoleCondition{TagType: w.TagType, TagName: w.TagName, Min: w.Min}
		})
	}
	k.RolesChanged.Add(func(*models.Registry) { cl.Kick() })
	k.useFaceMatch(cl)
	k.Embedded.Add(cl.Enqueue)
	cl.Conditioned = func(files []c.FileID) { // the scheduler as it is then
		if k.Describe != nil {
			k.Describe.ConditionsChanged(files)
		}
	}
}

// UseCaptionMatch has the tags matched against the descriptions while the
// text model holds its role, held as heavy work, the files matched as the
// text model reads their descriptions. Call it after UseModels.
func (k *Core) UseCaptionMatch(m *CaptionMatch) {
	k.CaptionMatch = m
	k.Runner.Add(m)
	roles := k.Models
	m.Model = func() (CaptionModel, bool) {
		reg := roles.Registry()
		role, ok := reg.TextEmbedder()
		if !ok || role.Embedder == nil {
			return CaptionModel{}, false
		}
		out := CaptionModel{Embedder: role.Embedder, Scale: outside.ScaleOf(reg, role.Info().ID)}
		if p, ok := role.Embedder.(c.QueryPrefixer); ok {
			out.Prefix = p.QueryPrefix()
		}
		return out, true
	}
	k.RolesChanged.Add(func(*models.Registry) { m.Kick() })
	k.textsRead.Add(m.Enqueue)
	none := m.Texts
	m.Texts = func(ctx context.Context, files []c.FileID) (map[c.FileID]string, error) {
		if k.Describe != nil { // the scheduler as it is then
			return k.Describe.ShownTexts(ctx, files)
		}
		return none(ctx, files)
	}
}

// Tagger is the tagger of an installed model outside the registry, for a
// comparison (ADR 0047 §3): only a ready tagger runs, whatever its role.
func (m *ModelRoles) Tagger(ctx context.Context, id string) (c.Tagger, error) {
	row, err := m.lib.Model(ctx, id)
	if err != nil {
		return nil, err
	}
	if row.State != c.ModelReady {
		return nil, errModelNotReady(id, string(row.State))
	}
	in, err := m.read(row)
	if err != nil {
		return nil, err
	}
	if in.Entry.Info.Producer != c.ProducerTagger || m.run.Tagger == nil {
		return nil, errCompareNotTagger(id)
	}
	if len(in.Entry.Info.Vocabulary.Labels) == 0 {
		in.Entry.Info.Vocabulary.Labels = row.Labels
	}
	return m.run.Tagger(in.Entry), nil
}

func errCompareNotTagger(id string) error {
	return fail(api.APIInvalid, api.ReasonCompareNotTagger, id+" is not a tagger", map[string]string{"id": id})
}
