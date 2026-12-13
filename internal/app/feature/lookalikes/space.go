package lookalikes

import (
	"context"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/lookalike"
	"reflib/internal/vectors"

	c "reflib/internal/contracts"
)

// The vectors a Lookalikes groups (ADR 0080): the pictures', by the image
// model, in vectors.db, or the descriptions', by the text model, in
// textvectors.db. Each kind keeps its groups beside its vectors, under its
// model, and its τ in a setting of its own; the method is the same.

// Space is what one kind of groups is made from and kept with.
type Space struct {
	// Vectors is the store the vectors, the cells, the lists and the
	// groups are in; Held the vectors held in memory. nil means there are
	// none, and nothing is grouped.
	Vectors func() c.VectorStore
	Held    func() *vectors.Loader
	// Model is the model in use whose vectors are grouped; "" for none.
	Model func(ctx context.Context) (string, error)
	// NoModel is the refusal of a call while Model is "".
	NoModel func() error
	// KeyTau keeps τ as the owner made it; KeyBuilt the last full build.
	KeyTau, KeyBuilt string
	// DefaultTau is τ before the owner moved it.
	DefaultTau float32
	// Answers says the owner's "Not alike" answers shape the groups.
	Answers bool
	// Job is the line of the Queue; Event the event sent when the groups
	// were made again.
	Job, Event string
}

// pictures is the space of the look-alike groups: the image model's
// vectors in vectors.db (ADR 0047 §7).
func pictures(b *base.Base) Space {
	return Space{
		Vectors: func() c.VectorStore { return b.Vectors }, Held: func() *vectors.Loader { return b.Held },
		Model: b.Embedder, NoModel: apierr.EmbedderNotInUse,
		KeyTau: "lookalike.tau", KeyBuilt: "lookalike.built", DefaultTau: lookalike.DefaultTau, Answers: true,
		Job: api.JobLookalike, Event: api.EvLookalikesChanged,
	}
}

// DescriptionTau is τ of the description groups before the owner moved
// it: descriptions of one subject by one model are alike in their words
// and their form, so a text model's cosines run lower than the image
// model's between pictures alike.
const DescriptionTau float32 = 0.80

// descriptions is the space of the description groups (ADR 0080): the
// text model's vectors of the descriptions in textvectors.db.
func descriptions(b *base.Base, texts c.VectorStore, held *vectors.Loader) Space {
	return Space{
		Vectors: func() c.VectorStore { return texts }, Held: func() *vectors.Loader { return held },
		Model: func(ctx context.Context) (string, error) { return roleModel(ctx, b, c.RoleEmbedderText) },
		NoModel: func() error {
			return apierr.New(api.APIUnavailable, api.ReasonNoTextModel, "No text model is in use", nil)
		},
		KeyTau: "descgroups.tau", KeyBuilt: "descgroups.built", DefaultTau: DescriptionTau,
		Job: api.JobDescriptionGroups, Event: api.EvDescriptionGroupsChanged,
	}
}

// roleModel is the model active in a role; "" for none.
func roleModel(ctx context.Context, b *base.Base, role c.ModelRole) (string, error) {
	roles, err := b.Lib.Roles(ctx)
	if err != nil {
		return "", err
	}
	for _, r := range roles {
		if r.Role == role {
			return r.Active, nil
		}
	}
	return "", nil
}

// NewDescriptionGroups keeps the groups of the descriptions' vectors by
// the text model (ADR 0080), and says when they changed
// (descgroups.changed). texts and held are textvectors.db and its vectors
// in memory; nil without them.
func NewDescriptionGroups(b *base.Base, texts c.VectorStore, held *vectors.Loader) *Lookalikes {
	return newIn(b, descriptions(b, texts, held))
}

// held is the space's vectors in memory; ok is false without them or
// without the space's store.
func (l *Lookalikes) held() (*vectors.Loader, bool) {
	h := l.space.Held()
	return h, h != nil && l.space.Vectors() != nil
}

// vectors is the space's store.
func (l *Lookalikes) vectors() c.VectorStore { return l.space.Vectors() }

// ModelOrFail is the model whose vectors are grouped, or the refusal of
// the space when there is none.
func (l *Lookalikes) ModelOrFail(ctx context.Context) (string, error) {
	if _, ok := l.held(); !ok {
		return "", l.space.NoModel()
	}
	model, err := l.space.Model(ctx)
	if err != nil {
		return "", apierr.Store(err, l.space.NoModel())
	}
	if model == "" {
		return "", l.space.NoModel()
	}
	return model, nil
}

// Members are the files of the group named by its medoid, without those
// hidden as NSFW; ok is false when there is no such group.
func (l *Lookalikes) Members(ctx context.Context, medoid c.FileID) ([]c.FileID, bool, error) {
	model, err := l.ModelOrFail(ctx)
	if err != nil {
		return nil, false, err
	}
	g, ok, err := l.shownGroupOf(ctx, model, medoid)
	if err != nil || !ok || g.Medoid != medoid {
		return nil, false, err
	}
	return g.Members, true, nil
}
