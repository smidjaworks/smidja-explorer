package models

import (
	"cmp"
	"context"
	"fmt"
	"log"
	"slices"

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

// Role is a role the registry fills: its name, the model in it (a tagger
// or an embedder), its condition, and whether it is the pending model of
// a switch rather than the active one.
type Role struct {
	Name     c.ModelRole
	Tagger   c.Tagger   // set for a tagger
	Embedder c.Embedder // set for an embedder
	When     *When
	Pending  bool
	// Rank orders a file's jobs: the embedders 0, the taggers from 1 in
	// role order (ADR 0047 §17).
	Rank int
}

// Info is the model's info, whichever kind it is.
func (r Role) Info() c.ModelInfo {
	if r.Tagger != nil {
		return r.Tagger.Info()
	}
	return r.Embedder.Info()
}

// Installed is what the registry needs of an installed model: its entry
// and the condition its role takes by default (nil for none).
type Installed struct {
	Entry Entry
	When  *When
	// Scale is an embedder's calibration of a cosine to a text: its
	// logit scale (already exponentiated) and bias; zero for none.
	Scale Scale
}

// Scale is an embedder's logit scale and bias (ADR 0047 §1).
type Scale struct {
	Logit float64
	Bias  float64
}

// Reader turns an installed model's row into its entry: the catalogue's
// business. The app's is Manager.Reader, over the manifests as
// installed and the models folder as it is now.
type Reader func(m c.InstalledModel) (Installed, error)

// Runners make the tagger or embedder of an entry: the worker runners in
// the app, fakes in tests.
type Runners struct {
	Tagger   func(Entry) c.Tagger
	Embedder func(Entry) c.Embedder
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
	roles  []Role          // the ready models in roles: active, then pending, in role order
	held   map[string]bool // every model in a role, active or pending, ready or not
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
	r := &Registry{infos: map[string]c.ModelInfo{}, scales: map[string]Scale{}, held: map[string]bool{}}
	entries := map[string]Installed{}
	for _, m := range models {
		if m.Role == c.RoleRuntime {
			continue
		}
		in, err := read(m)
		if err != nil {
			log.Printf("models: the entry of %s: %v", m.ID, err)
			continue
		}
		if len(in.Entry.Info.Vocabulary.Labels) == 0 {
			in.Entry.Info.Vocabulary.Labels = m.Labels
		}
		r.infos[m.ID] = in.Entry.Info
		r.scales[m.ID] = in.Scale
		if m.State == c.ModelReady {
			entries[m.ID] = in
		}
	}
	slices.SortFunc(roles, func(a, b c.RoleSlot) int { return cmp.Compare(a.Role, b.Role) })
	for _, slot := range roles {
		r.held[slot.Active], r.held[slot.Pending] = true, true
	}
	delete(r.held, "")
	for _, pending := range []bool{false, true} {
		for _, slot := range roles {
			if role, ok := fill(slot, pending, entries, run); ok {
				r.roles = append(r.roles, role)
			}
		}
	}
	r.rank()
	return r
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
	case in.Entry.Info.Producer == c.ProducerTagger && run.Tagger != nil:
		role.Tagger = run.Tagger(in.Entry)
	case in.Entry.Info.Producer == c.ProducerEmbedder && run.Embedder != nil:
		role.Embedder = run.Embedder(in.Entry)
	default:
		return Role{}, false
	}
	return role, true
}

// rank numbers the taggers in role order, the active before the pending.
func (r *Registry) rank() {
	n := 0
	for i := range r.roles {
		if r.roles[i].Tagger != nil {
			n++
			r.roles[i].Rank = n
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

// Embedder is the active embedder of files of kind k.
func (r *Registry) Embedder(k c.MediaKind) (c.Embedder, bool) {
	for _, role := range r.roles {
		if role.Embedder != nil && !role.Pending && role.Info().Accepts(k) {
			return role.Embedder, true
		}
	}
	return nil, false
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

// Roles are every filled role, the active first, in role order.
func (r *Registry) Roles() []Role { return slices.Clone(r.roles) }

// errNoInfo is an entry with nothing to run.
func errNoInfo(id string) error { return fmt.Errorf("the entry of %s has no producer", id) }

// Scale is an installed embedder's logit scale and bias, zero when its
// entry gives none.
func (r *Registry) Scale(id string) Scale { return r.scales[id] }

// Conditions are the conditions of the roles filled, each once.
func (r *Registry) Conditions() []When {
	var out []When
	for _, role := range r.roles {
		if role.When != nil && !slices.Contains(out, *role.When) {
			out = append(out, *role.When)
		}
	}
	return out
}
