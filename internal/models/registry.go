package models

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	c "reflib/internal/contracts"
)

// The registry (ADR 0047 §15): which tagger and embedder holds each role,
// built from the installed models' entries and model_roles, and built
// again when a role changes. It is a plain struct, read by the scheduler,
// the merge and the clean-up; nothing in it names a model or a file kind.

// When is a role's condition on a file (ADR 0047 §3): the tag named by its
// kind and name, and the least score that matches. The scheduler asks the
// library which files match; no tagger knows it has one.
type When struct {
	TagType c.TagType `json:"tag_type"`
	TagName string    `json:"tag_name"`
	Min     float64   `json:"min"`
}

// Role is a role the registry fills: its name, the model in it (a
// tagger, an embedder or a captioner), its condition, and whether it is
// the pending model of a switch rather than the active one.
type Role struct {
	Name      c.ModelRole
	Tagger    c.Tagger    // set for a tagger
	Embedder  c.Embedder  // set for an embedder
	Captioner c.Captioner // set for a captioner (ADR 0059)
	// Resolver and Matcher are the description model's other tasks on its
	// server (ADR 0012 step 3, 0036); set with a captioner on a server.
	Resolver c.LeftoverResolver
	Matcher  c.Matcher
	// Detector and Recogniser are set for a face model (ADR 0065 §2); a
	// role with either is one of the registry's face roles, apart from
	// Roles and Running.
	Detector   c.FaceDetector
	Recogniser c.FaceRecogniser
	When       *When
	Pending    bool
	// Server is the server the model runs on, for a model llama-server
	// runs (ADR 0059 §2); nil for a model the worker runs.
	Server c.ModelServer
	// Rank orders a file's jobs: the image embedders 0, the taggers from 1
	// in role order, then the captioners, then the text embedders, which
	// read what the captioners wrote (ADR 0047 §17, 0059).
	Rank int
}

// Info is the model's info, whichever kind it is.
func (r Role) Info() c.ModelInfo {
	switch {
	case r.Tagger != nil:
		return r.Tagger.Info()
	case r.Captioner != nil:
		return r.Captioner.Info()
	case r.Detector != nil:
		return r.Detector.Info()
	case r.Recogniser != nil:
		return r.Recogniser.Info()
	}
	return r.Embedder.Info()
}

// ReadsImages says the role's model reads the image itself: every model
// but a text embedder, which reads the descriptions (ADR 0059 §4).
func (r Role) ReadsImages() bool { return r.Info().Reads(c.ViewImage) }

// ReadsDescriptions says the role's model reads the files' descriptions,
// not their images: the text embedder (role embedder:text).
func (r Role) ReadsDescriptions() bool {
	info := r.Info()
	return r.Embedder != nil && !info.Reads(c.ViewImage) && info.Reads(c.ViewText)
}

// Installed is what the registry needs of an installed model: its entry
// and the condition its role takes by default (nil for none).
type Installed struct {
	Entry Entry
	// Server is set for a model llama-server runs: its entry and folder,
	// for its runner and its server (ADR 0059 §2).
	Server *ServerModel
	When   *When
	// Scale is an embedder's calibration of a cosine to a text: its
	// logit scale (already exponentiated) and bias; zero for none.
	Scale Scale
	// Ready are an embedder's ready-made rules (ADR 0085); nil for none.
	Ready []ReadyRule
	// GroupCut is a recogniser's cosine for the groups of unnamed faces
	// (ADR 0070); zero for none, and then its faces are not grouped.
	GroupCut float32
	// Centres is a recogniser's split of a person's example faces into
	// centres (ADR 0074 §2); the zero value for one centre.
	Centres FaceCentres
}

// Scale is an embedder's logit scale and bias (ADR 0047 §1). A face
// recogniser's also says how many example faces it was measured with
// (FaceMatch.Examples); zero for an embedder.
type Scale struct {
	Logit    float64
	Bias     float64
	Examples int
}

// Reader turns an installed model's row into its entry: the catalogue's
// business. The app's is Manager.Reader, over the manifests as
// installed and the models folder as it is now.
type Reader func(m c.InstalledModel) (Installed, error)

// Runners make the tagger or embedder of an entry: the worker runners in
// the app, fakes in tests; and the captioner or text embedder of a model a
// server runs, with its server (ADR 0059 §2). A nil runner runs none.
type Runners struct {
	Tagger   func(Entry) c.Tagger
	Embedder func(Entry) c.Embedder
	Server   func(ServerModel) (Served, error)
	// The face models' (ADR 0065 §2).
	FaceDetector   func(Entry) c.FaceDetector
	FaceRecogniser func(Entry) c.FaceRecogniser
}

// ServerModel is what a server runner and its server need of a model
// llama-server runs: its entry as installed and its folder.
type ServerModel struct {
	Entry CatalogueEntry
	Dir   string
}

// Served is a model on a server: its captioner or its text embedder, and
// the server it runs on.
type Served struct {
	Captioner c.Captioner
	Embedder  c.Embedder
	Server    c.ModelServer
	// Resolver and Matcher are a captioner's other tasks on the server.
	Resolver c.LeftoverResolver
	Matcher  c.Matcher
}

// RoleReader is what Build reads: the installed models and the roles.
type RoleReader interface {
	Models(ctx context.Context) ([]c.InstalledModel, error)
	Roles(ctx context.Context) ([]c.RoleSlot, error)
}

// Registry holds the roles and the installed models' info. The zero value
// has none; build one with Build or NewRegistry. It is not changed once
// built, so it is read without a lock.
type Registry struct {
	infos  map[string]c.ModelInfo // every installed model whose entry reads
	scales map[string]Scale
	ready  map[string][]ReadyRule
	cuts   map[string]float32     // the recognisers' cuts for the groups of unnamed faces
	splits map[string]FaceCentres // the recognisers' centres of a person's faces
	roles  []Role                 // the ready models in roles: active, then pending, in role order
	faces  []Role                 // the same of the face models' roles (ADR 0065 §2)
	held   map[string]bool        // every model in a role, active or pending, ready or not
}

// Build reads the models and the roles from the store and makes the
// registry.
func Build(ctx context.Context, store RoleReader, read Reader, run Runners) (*Registry, error) {
	models, err := store.Models(ctx)
	if err != nil {
		return nil, err
	}
	roles, err := store.Roles(ctx)
	if err != nil {
		return nil, err
	}
	return NewRegistry(models, roles, read, run), nil
}

// NewRegistry makes the registry of the installed models and the roles. A
// model whose entry cannot be read is left out and logged; a role is
// filled only by a model that is ready.
func NewRegistry(models []c.InstalledModel, roles []c.RoleSlot, read Reader, run Runners) *Registry {
	r := &Registry{
		infos: map[string]c.ModelInfo{}, scales: map[string]Scale{}, ready: map[string][]ReadyRule{}, cuts: map[string]float32{},
		splits: map[string]FaceCentres{}, held: map[string]bool{},
	}
	entries := r.readEntries(models, read)
	r.fillRoles(roles, entries, run)
	r.rank()
	return r
}

// readEntries reads the installed models' entries into the infos and the
// scales, and returns those of the ready models.
func (r *Registry) readEntries(models []c.InstalledModel, read Reader) map[string]Installed {
	entries := map[string]Installed{}
	for _, m := range models {
		if c.IsRuntime(m.Role) {
			continue
		}
		in, err := read(m)
		if err != nil {
			logger.Error("read the entry", "model", m.ID, "err", err)
			continue
		}
		if len(in.Entry.Info.Vocabulary.Labels) == 0 {
			in.Entry.Info.Vocabulary.Labels = m.Labels
		}
		r.infos[m.ID] = in.Entry.Info
		r.scales[m.ID] = in.Scale
		r.ready[m.ID] = in.Ready
		r.cuts[m.ID] = in.GroupCut
		r.splits[m.ID] = in.Centres
		if m.State == c.ModelReady {
			entries[m.ID] = in
		}
	}
	return entries
}

// fillRoles notes every model in a role, then fills the roles in role
// order, the active models before the pending ones.
func (r *Registry) fillRoles(roles []c.RoleSlot, entries map[string]Installed, run Runners) {
	roles = slices.SortedFunc(slices.Values(roles), func(a, b c.RoleSlot) int { return cmp.Compare(a.Role, b.Role) })
	for _, slot := range roles {
		r.held[slot.Active], r.held[slot.Pending] = true, true
	}
	delete(r.held, "")
	for _, pending := range []bool{false, true} {
		for _, slot := range roles {
			role, ok := fill(slot, pending, entries, run)
			switch {
			case ok && role.ofFaces():
				r.faces = append(r.faces, role)
			case ok:
				r.roles = append(r.roles, role)
			}
		}
	}
}

// fill is a role with its active or pending model, when one is ready and
// a runner can run it.
func fill(slot c.RoleSlot, pending bool, entries map[string]Installed, run Runners) (Role, bool) {
	id := slot.Active
	if pending {
		id = slot.Pending
	}
	in, ok := entries[id]
	if id == "" || !ok {
		return Role{}, false
	}
	role := Role{Name: slot.Role, When: in.When, Pending: pending}
	switch {
	case in.Server != nil:
		return serverRole(role, *in.Server, run)
	case in.Entry.Info.Producer == c.ProducerTagger && run.Tagger != nil:
		role.Tagger = run.Tagger(in.Entry)
	case in.Entry.Info.Producer == c.ProducerEmbedder && run.Embedder != nil:
		role.Embedder = run.Embedder(in.Entry)
	case in.Entry.Info.Producer == c.ProducerFaceDetector && run.FaceDetector != nil:
		role.Detector = run.FaceDetector(in.Entry)
	case in.Entry.Info.Producer == c.ProducerFaceRecogniser && run.FaceRecogniser != nil:
		role.Recogniser = run.FaceRecogniser(in.Entry)
	default:
		return Role{}, false
	}
	return role, true
}

// ofFaces says the role's model is a face model: found or recognised
// faces are not a file's description, so the scheduler of the describing
// models never sees the role.
func (r Role) ofFaces() bool { return r.Detector != nil || r.Recogniser != nil }

// serverRole is a role with its model on a server, when a runner can run
// it; one that cannot is left out and logged.
func serverRole(role Role, m ServerModel, run Runners) (Role, bool) {
	if run.Server == nil {
		return Role{}, false
	}
	served, err := run.Server(m)
	if err != nil {
		logger.Error("the server", "model", m.Entry.ID, "err", err)
		return Role{}, false
	}
	role.Captioner, role.Embedder, role.Server = served.Captioner, served.Embedder, served.Server
	role.Resolver, role.Matcher = served.Resolver, served.Matcher
	return role, role.Captioner != nil || role.Embedder != nil
}

// rank numbers the taggers in role order, the active before the pending,
// then the captioners and the text embedders after them.
func (r *Registry) rank() {
	n := 0
	for i := range r.roles {
		if r.roles[i].Tagger != nil {
			n++
			r.roles[i].Rank = n
		}
	}
	for i := range r.roles {
		switch {
		case r.roles[i].Captioner != nil:
			r.roles[i].Rank = n + 1
		case r.roles[i].ReadsDescriptions():
			r.roles[i].Rank = n + 2
		}
	}
}

// Taggers are the active tagger roles that accept files of kind k, in
// role order, each with its tagger and its condition.
func (r *Registry) Taggers(k c.MediaKind) []Role {
	var out []Role
	for _, role := range r.roles {
		if role.Tagger != nil && !role.Pending && role.Info().Accepts(k) {
			out = append(out, role)
		}
	}
	return out
}

// Embedder is the active embedder of the images of files of kind k: not
// the text embedder, which reads their descriptions.
func (r *Registry) Embedder(k c.MediaKind) (c.Embedder, bool) {
	for _, role := range r.roles {
		if role.Embedder != nil && !role.Pending && role.ReadsImages() && role.Info().Accepts(k) {
			return role.Embedder, true
		}
	}
	return nil, false
}

// Captioner is the active description model's role (captioner:image).
func (r *Registry) Captioner() (Role, bool) {
	for _, role := range r.roles {
		if role.Captioner != nil && !role.Pending {
			return role, true
		}
	}
	return Role{}, false
}

// TextEmbedder is the active text embedder's role (embedder:text), which
// embeds the descriptions and the sentences searched by them.
func (r *Registry) TextEmbedder() (Role, bool) {
	for _, role := range r.roles {
		if role.ReadsDescriptions() && !role.Pending {
			return role, true
		}
	}
	return Role{}, false
}

// FaceDetector is the active face detector's role (detector:face), with
// its condition: the pictures it looks at by itself (ADR 0065 §3).
func (r *Registry) FaceDetector() (Role, bool) {
	for _, role := range r.faces {
		if role.Detector != nil && !role.Pending {
			return role, true
		}
	}
	return Role{}, false
}

// FaceRecogniser is the active face recogniser's role (recogniser:face).
func (r *Registry) FaceRecogniser() (Role, bool) {
	for _, role := range r.faces {
		if role.Recogniser != nil && !role.Pending {
			return role, true
		}
	}
	return Role{}, false
}

// FaceRoles are the face models' filled roles, the active first: the
// detector, the recogniser, then the recogniser of a switch, pending
// until its vectors are made (ADR 0065 §2).
func (r *Registry) FaceRoles() []Role { return slices.Clone(r.faces) }

// Servers are the servers the roles' models run on, each once.
func (r *Registry) Servers() []c.ModelServer {
	var out []c.ModelServer
	for _, role := range r.roles {
		if role.Server != nil && !slices.Contains(out, role.Server) {
			out = append(out, role.Server)
		}
	}
	return out
}

// Running are the roles whose models describe files of kind k: the
// embedders first, then the taggers, the active before the pending of
// each (the pending model of a switch describes the library before it is
// promoted, ADR 0014).
func (r *Registry) Running(k c.MediaKind) []Role {
	var out []Role
	for _, role := range r.roles {
		if role.Info().Accepts(k) {
			out = append(out, role)
		}
	}
	slices.SortStableFunc(out, func(a, b Role) int { return cmp.Compare(a.Rank, b.Rank) })
	return out
}

// Info is any installed model's info: its name, labels and trust.
func (r *Registry) Info(id string) (c.ModelInfo, bool) {
	info, ok := r.infos[id]
	return info, ok
}

// Counted says whether the merge counts a model's evidence: its model
// holds a role, active or pending, whatever its state (a disabled model's
// evidence stays what it was).
func (r *Registry) Counted(producer, model string) bool {
	info, ok := r.infos[model]
	return ok && r.held[model] && info.Producer == producer
}

// CountedModels are the infos of the counted models, by ID.
func (r *Registry) CountedModels() []c.ModelInfo {
	var out []c.ModelInfo
	for id := range r.held {
		if info, ok := r.infos[id]; ok {
			out = append(out, info)
		}
	}
	slices.SortFunc(out, func(a, b c.ModelInfo) int { return cmp.Compare(a.ID, b.ID) })
	return out
}

// Roles are every filled role of the models that describe files, the
// active first, in role order; the face models' are FaceRoles.
func (r *Registry) Roles() []Role { return slices.Clone(r.roles) }

// errNoInfo is an entry with nothing to run.
func errNoInfo(id string) error { return fmt.Errorf("the entry of %s has no producer", id) }

// Scale is an installed embedder's logit scale and bias, zero when its
// entry gives none.
func (r *Registry) Scale(id string) Scale { return r.scales[id] }

// ReadyRules are an installed embedder's ready-made rules; none when its
// entry gives none.
func (r *Registry) ReadyRules(id string) []ReadyRule { return r.ready[id] }

// Conditions are the conditions of the roles filled, the face models'
// too, each once.
func (r *Registry) Conditions() []When {
	var out []When
	for _, role := range slices.Concat(r.roles, r.faces) {
		if role.When != nil && !slices.Contains(out, *role.When) {
			out = append(out, *role.When)
		}
	}
	return out
}

// GroupCut is an installed recogniser's cosine for the groups of unnamed
// faces (ADR 0070 §3), zero when its entry gives none: then its faces are
// not grouped.
func (r *Registry) GroupCut(id string) float32 { return r.cuts[id] }

// Centres is an installed recogniser's split of a person's example faces
// into centres (ADR 0074 §2); the zero value for one centre.
func (r *Registry) Centres(id string) FaceCentres { return r.splits[id] }

// ReadInstalled is one installed model's entry for the registry, its
// files in root's models folder. Only entries this app runs are read.
func ReadInstalled(row c.InstalledModel, root string) (Installed, error) {
	var e CatalogueEntry
	if err := json.Unmarshal(row.Manifest, &e); err != nil {
		return Installed{}, err
	}
	e = withBuiltInRules(withBuiltInFaces(e))
	if e.Kind != KindModel || (!e.Supported() && !e.Served()) {
		return Installed{}, fmt.Errorf("it runs in %q, which this version does not run", e.RunsIn)
	}
	if producerOf(row.Role) == "" {
		return Installed{}, errNoInfo(row.ID)
	}
	dir := ModelDir(root, row.ID)
	in := Installed{Entry: e.Runner(dir, row.Labels), When: e.When, Scale: e.Scale(), Ready: e.ReadyRules}
	in.GroupCut, _ = e.GroupCut()
	if e.Faces != nil && e.Faces.Centres != nil {
		in.Centres = *e.Faces.Centres
	}
	if e.RunsIn == RunsInLlama {
		in.Server = &ServerModel{Entry: e, Dir: dir}
	}
	return in, nil
}

// withBuiltInFaces gives a face model the faces part of the built-in
// entry of the same ID: how the app reads the model, its outputs, its
// template, its calibration and its steps (ADR 0074 §3), is the app's,
// not the model's files', so an entry installed before a change of them
// takes the change. An ID the built-in catalogue does not have keeps its
// own.
func withBuiltInFaces(e CatalogueEntry) CatalogueEntry {
	if e.Faces == nil {
		return e
	}
	cat, err := BuiltIn()
	if err != nil {
		return e
	}
	now, ok := cat.Entry(e.ID)
	if !ok || now.Faces == nil {
		return e
	}
	spec := *now.Faces
	e.Faces = &spec
	return e
}

// withBuiltInRules gives an embedder the ready-made rules of the built-in
// entry of the same ID, as they are the app's and not the model's files', so
// a model installed before a change of them takes the change. An ID the
// built-in catalogue does not have keeps its own.
func withBuiltInRules(e CatalogueEntry) CatalogueEntry {
	if e.LogitScale == 0 {
		return e // it reads no text
	}
	cat, err := BuiltIn()
	if err != nil {
		return e
	}
	if now, ok := cat.Entry(e.ID); ok {
		e.ReadyRules = now.ReadyRules
	}
	return e
}

// producerOf is the producer of a role's models, by the role's name.
func producerOf(role c.ModelRole) string {
	switch {
	case strings.HasPrefix(string(role), "tagger:"):
		return c.ProducerTagger
	case strings.HasPrefix(string(role), "embedder:"):
		return c.ProducerEmbedder
	case strings.HasPrefix(string(role), "captioner:"):
		return c.ProducerCaptioner
	case role == c.RoleDetectorFace:
		return c.ProducerFaceDetector
	case role == c.RoleRecogniserFace:
		return c.ProducerFaceRecogniser
	}
	return ""
}
