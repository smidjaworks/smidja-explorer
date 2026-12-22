package metafiles

import (
	"context"
	"path/filepath"
	"slices"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/app/base"
	"reflib/internal/conv"
	"reflib/internal/exchange/facts"

	c "reflib/internal/contracts"
)

// Metadata files beside the pictures (ADR 0061 §5, board 118): the app's
// JSON sidecar of each picture and the file of each confirmed sequence,
// written only when the owner asks, through the gateway: a new file with
// Files.CreateNew, and a file of the app's own, recorded and unchanged
// since, written again in place with Files.ReplaceOwn when the owner chose
// to (§5.4). Anything else there is skipped; nothing of the owner's is
// replaced, and the pictures are never written.

// Metafiles is the writing of the metadata files over the base. What it
// needs of the export and the import, the facts and the sequences'
// places is handed to it by the assembly, each read at the time of the
// call.
type Metafiles struct {
	*base.Base
	// StartExchange runs a writing in the run slot the export and the
	// import share, unless one of them runs (the exchanges').
	StartExchange func(asked context.Context, kind, path string, run func(ctx context.Context) error) error
	// SetExchange changes the state of the run, sent at once when now is
	// true (the exchanges').
	SetExchange func(now bool, change func(x *api.Exchange))
	// ExchangeTurn waits between two chunks while the work is held; false
	// once ctx ends (the exchanges').
	ExchangeTurn func(ctx context.Context) bool
	// AddFacts reads into the facts the parts the choices tick: the tags'
	// names, the descriptions and the places in the sequences, given
	// (the facts').
	AddFacts func(ctx context.Context, fs []facts.File, choices api.MetadataChoices, places map[c.FileID]facts.Place) error
	// PlacesOf are each step's place in the sequences, by file (the
	// facts').
	PlacesOf func(ctx context.Context, seqs []c.Sequence) (map[c.FileID]facts.Place, error)
}

// NewMetafiles is the writing of the metadata files over the base; the
// assembly hands it the rest.
func NewMetafiles(b *base.Base) *Metafiles { return &Metafiles{Base: b} }

// MetadataService is api.MetadataAPI. Every exported method is callable
// from the UI; the writing's progress and Stop are the ExportService's
// Exchange and StopExchange.
type MetadataService struct {
	m *Metafiles
}

var _ api.MetadataAPI = (*MetadataService)(nil)

func NewMetadataService(m *Metafiles) *MetadataService { return &MetadataService{m: m} }

func (s *MetadataService) Plan(scope api.MetadataScope) (api.MetadataPlan, error) {
	ctx := s.m.Browse()
	t, err := s.m.TargetsOf(ctx, scope)
	if err != nil {
		return api.MetadataPlan{}, err
	}
	return s.m.metaPlan(ctx, t)
}

func (s *MetadataService) Write(scope api.MetadataScope, choices api.MetadataChoices) error {
	return s.m.startMetadata(scope, choices)
}

// Targets are what a writing is for: the pictures, by ID in the order
// of their paths once read, and the confirmed sequences with a step among
// them, each with its confirmed steps only.
type Targets struct {
	pictures []c.FileID
	seqs     []c.Sequence
	name     string // the sequence of a sequence's scope
}

// TargetsOf reads the scope's pictures and sequences.
func (k *Metafiles) TargetsOf(ctx context.Context, scope api.MetadataScope) (Targets, error) {
	var t Targets
	var err error
	switch {
	case scope.Sequence != 0:
		t, err = k.metaOfSequence(ctx, c.SequenceID(scope.Sequence))
	case scope.Dir != 0:
		if _, err := k.Dir(ctx, scope.Dir); err != nil {
			return t, err
		}
		t.pictures, err = k.Lib.QueryIDs(ctx, c.Query{
			Dirs: []c.DirID{c.DirID(scope.Dir)}, Recursive: scope.Below, InLibrary: scope.Below,
			Kinds: []c.MediaKind{c.KindImage}, ShowHidden: k.ShowsHidden(),
		})
	default:
		t.pictures, err = k.picturesOf(ctx, conv.Typed[c.FileID](scope.Files))
	}
	if err != nil {
		return t, apierr.Store(err, apierr.FileUnknown())
	}
	if scope.Sequence == 0 {
		t.seqs, err = k.ConfirmedSequences(ctx, t.pictures)
	}
	return t, apierr.Store(err, apierr.FileUnknown())
}

// metaOfSequence is a confirmed sequence and its confirmed steps.
func (k *Metafiles) metaOfSequence(ctx context.Context, id c.SequenceID) (Targets, error) {
	seq, err := k.Lib.Sequence(ctx, id)
	if err != nil {
		return Targets{}, apierr.Store(err, apierr.SequenceUnknown())
	}
	seq.Steps = confirmedSteps(seq.Steps)
	if seq.State != c.SequenceConfirmed || len(seq.Steps) < 2 {
		return Targets{}, errMetadataNothing()
	}
	files := conv.Map(seq.Steps, func(s c.SequenceStep) c.FileID { return s.File })
	return Targets{pictures: files, seqs: []c.Sequence{seq}, name: seq.Name}, nil
}

// confirmedSteps are the steps not only offered.
func confirmedSteps(steps []c.SequenceStep) []c.SequenceStep {
	return slices.DeleteFunc(slices.Clone(steps), func(s c.SequenceStep) bool { return s.Offered })
}

// picturesOf are the images among the files, not deleted.
func (k *Metafiles) picturesOf(ctx context.Context, ids []c.FileID) ([]c.FileID, error) {
	rows, err := k.Lib.Files(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]c.FileID, 0, len(rows))
	for _, f := range rows {
		if f.Kind == c.KindImage && f.DeletedAt.IsZero() {
			out = append(out, f.ID)
		}
	}
	return out, nil
}

// ConfirmedSequences are the confirmed sequences with a step among the
// pictures, each with its confirmed steps, by ID.
func (k *Metafiles) ConfirmedSequences(ctx context.Context, pictures []c.FileID) ([]c.Sequence, error) {
	marks, err := k.Lib.SequenceMarks(ctx, pictures)
	if err != nil {
		return nil, err
	}
	var ids []c.SequenceID
	for _, m := range marks {
		if m.State == c.SequenceConfirmed && !m.Offered {
			ids = append(ids, m.Sequence)
		}
	}
	slices.Sort(ids)
	keys := slices.Compact(ids)
	out := make([]c.Sequence, 0, len(keys))
	for _, id := range keys {
		seq, err := k.Lib.Sequence(ctx, id)
		if err != nil {
			return nil, err
		}
		if seq.Steps = confirmedSteps(seq.Steps); len(seq.Steps) >= 2 {
			out = append(out, seq)
		}
	}
	return out, nil
}

// errMetadataNothing says there is nothing to write metadata files for.
func errMetadataNothing() error {
	return apierr.New(api.APIInvalid, api.ReasonMetadataNothing, "There is nothing to write metadata files for", nil)
}

// metaPlan counts what writing the files would meet.
func (k *Metafiles) metaPlan(ctx context.Context, t Targets) (api.MetadataPlan, error) {
	plan := api.MetadataPlan{
		Pictures: len(t.pictures), SequenceName: t.name, Sequences: len(t.seqs), DeleteAllowed: k.DeleteAllowed(ctx),
	}
	look := newMetaLook(k)
	folders := map[string]string{}
	for part := range slices.Chunk(t.pictures, metaChunk) {
		pics, err := k.metaPictures(ctx, part)
		if err != nil {
			return plan, err
		}
		if err := countPictures(ctx, look, pics, c.WrittenSidecar, &plan.Sidecars); err != nil {
			return plan, err
		}
		if err := countPictures(ctx, look, pics, c.WrittenXMP, &plan.XMP); err != nil {
			return plan, err
		}
		for _, p := range pics {
			folders[c.PathKey(filepath.Dir(p.path))] = filepath.Dir(p.path)
		}
	}
	if err := k.planSequences(ctx, look, t.seqs, &plan.SequenceFiles); err != nil {
		return plan, err
	}
	plan.Folders = len(folders)
	if len(folders) == 1 {
		for _, f := range folders {
			plan.Folder = f
		}
	}
	return plan, nil
}

// countPictures counts what the pictures' files of a kind would meet.
func countPictures(ctx context.Context, look *metaLook, pics []metaPicture, kind c.WrittenKind, into *api.MetadataCounts) error {
	targets := conv.Map(pics, func(p metaPicture) metaTarget { return p.target(kind) })
	if err := look.records(ctx, targets); err != nil {
		return err
	}
	for _, t := range targets {
		countPlace(into, look.place(ctx, t))
	}
	return nil
}

// planSequences counts what the sequences' files would meet.
func (k *Metafiles) planSequences(ctx context.Context, look *metaLook, seqs []c.Sequence, into *api.MetadataCounts) error {
	paths, err := k.sequencePaths(ctx, seqs)
	if err != nil {
		return err
	}
	targets := make([]metaTarget, len(seqs))
	for i, s := range seqs {
		targets[i] = sequenceTarget(s, paths[i], false)
	}
	if err := look.records(ctx, targets); err != nil {
		return err
	}
	for _, t := range targets {
		countPlace(into, look.place(ctx, t))
	}
	return nil
}

// countPlace counts one file by what is at its place.
func countPlace(into *api.MetadataCounts, p metaPlace) {
	switch p.state {
	case metaNew:
		into.New++
	case metaOurs:
		into.Ours++
	case metaTheirs:
		into.Theirs++
	default:
		into.Cannot++
	}
}
