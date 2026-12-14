package contracts

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Sequences (ADR 0061): two or more pictures that are the steps of one
// piece of work, in order, each step with an optional role. A picture is
// in one sequence at most. The app suggests them; the owner confirms,
// edits, makes them by hand or answers "Not a sequence".

// SequenceID is a sequence's row.
type SequenceID int64

// SequenceState is whether the owner confirmed a sequence.
type SequenceState string

const (
	SequenceSuggested SequenceState = "suggested"
	SequenceConfirmed SequenceState = "confirmed"
)

// StepRole is a step's role, from the app's short fixed list in the order
// a drawing usually takes; "" is none (ADR 0061 §1, Q4).
type StepRole string

const (
	RoleNone    StepRole = ""
	RoleSketch  StepRole = "sketch"
	RoleLines   StepRole = "lines"
	RoleFlats   StepRole = "flats"
	RoleShading StepRole = "shading"
	RoleFinal   StepRole = "final"
)

// StepRoles are the roles in their order, none first.
var StepRoles = []StepRole{RoleNone, RoleSketch, RoleLines, RoleFlats, RoleShading, RoleFinal}

// MaxSequenceSteps is the most steps a sequence has; more is a folder of
// variants, not a drawing (ADR 0061 §2).
const MaxSequenceSteps = 50

// FoundByOwner is FoundBy of a sequence the owner made.
const FoundByOwner = "owner"

// ErrBadSequence is a sequence of fewer than two pictures or more than
// MaxSequenceSteps, a picture given twice, a role not of StepRoles or no
// name.
var ErrBadSequence = errors.New("a sequence is 2 to 50 different pictures, each with a role of the list, and a name")

// SequenceStep is one step: the picture, its role, and whether it is only
// offered to a confirmed sequence (a picture found to fit it later).
type SequenceStep struct {
	File    FileID
	Role    StepRole
	Offered bool
}

// Sequence is a sequence with its steps in order.
type Sequence struct {
	ID    SequenceID
	UID   string // a UUID, stable across export and import
	Name  string
	State SequenceState
	// FoundBy are the signals that found it as codes ("post,name"), or
	// FoundByOwner.
	FoundBy string
	// FoundWith are the finders that found it, at their versions; none for
	// one the owner made.
	FoundWith []FinderRef
	// Confidence is how sure the finders were of a suggested sequence,
	// as FoundSequence's, when they last found it; 0 for one the owner
	// made. It orders the Sequences tab (board 125).
	Confidence float64
	// Maybe is a suggestion found only by a look the owner asked for
	// ("Look for sequences here"), below the confidence the background
	// suggests at: the Sequences tab names it Maybe; the tiles and the
	// viewer leave it out (ADR 0061 §2, board 126).
	Maybe     bool
	CreatedAt time.Time
	ChangedAt time.Time
	Steps     []SequenceStep
}

// SequenceMark is what a file's tile and the viewer need of its sequence:
// which one, its step (1-based) of how many, the role and the state.
type SequenceMark struct {
	Sequence SequenceID
	Name     string
	Step     int
	Steps    int
	Role     StepRole
	State    SequenceState
	Offered  bool
	Maybe    bool // a suggestion of a look the owner asked for, below sure (Sequence.Maybe)
}

// SequenceInput is what the finding reads of one picture of a folder: no
// picture is read for it (ADR 0061 §2).
type SequenceInput struct {
	ID        FileID
	Name      string
	CreatedAt time.Time
	MD5       string
	Batch     BatchID // 0 for none
	// Width and Height are the picture's, 0 when not probed yet.
	Width, Height int
	Bytes         int64  // the file's size
	PHash         uint64 // the perceptual hash; 0 for none or a plain picture
}

// SequencePicture is one picture as a finder reads it: what the library
// holds of it, its image vector, nil without one, and its colour palette,
// without swatches when it has none yet (ADR 0057).
type SequencePicture struct {
	SequenceInput
	Vec     []float32
	Palette Palette
}

// FoundSequence is a chain of pictures a finder found to be the steps of
// one piece of work, in order.
type FoundSequence struct {
	Name    string
	FoundBy string // the signals as codes, "post,name"
	// Confidence is how sure the finder is that these are the steps of
	// one piece of work, above 0 and at most 1. Only those at SequenceSureAt
	// or above are suggested (ADR 0061 §2).
	Confidence float64
	Steps      []SequenceStep
}

// SequenceTerm is one sequence: term of a search: a step, not only
// offered, of a sequence of the state (any shown, when empty: confirmed,
// or suggested and not a maybe) and, when Name is given, of that name,
// in any case of its letters.
type SequenceTerm struct {
	State   SequenceState
	Name    string
	Negated bool
}

// SequenceSureAt is the confidence a found sequence needs to be
// suggested: the owner sees only those the app is almost sure of.
const SequenceSureAt = 0.75

// SequenceAlmostSureAt is the confidence the Sequences tab calls almost
// sure; below it, from SequenceSureAt, likely (board 125).
const SequenceAlmostSureAt = 0.9

// SequenceFinder finds the sequences among the pictures of one folder
// (ADR 0061 §2). Every finder passes internal/sequences/seqtest: what it
// finds is the same for the same pictures whatever their order; each
// sequence passes CheckSequence, of the pictures given; a picture is in
// one at most; no two pictures not says are apart are in one; they are
// listed by their first step's file. A cancelled ctx stops it with
// ctx's error.
type SequenceFinder interface {
	// Name names the finder in what it found: lower-case letters and
	// digits, never changed.
	Name() string
	// Version is raised whenever what it finds changes, so the folders are
	// looked at again; 1 or more.
	Version() int
	// Find finds the sequences among the pictures. not says whether the
	// owner answered that two pictures are not steps of one piece of work.
	Find(ctx context.Context, pics []SequencePicture, not func(a, b FileID) bool) ([]FoundSequence, error)
}

// FinderRef names a finder at a version.
type FinderRef struct {
	Name    string
	Version int
}

// RefOf is a finder's name and version.
func RefOf(f SequenceFinder) FinderRef { return FinderRef{Name: f.Name(), Version: f.Version()} }

// String is the ref as stored, "rules@1".
func (r FinderRef) String() string { return r.Name + "@" + strconv.Itoa(r.Version) }

// FindersKey is the refs as stored, "rules@1,other@2", in their order; ""
// for none.
func FindersKey(refs []FinderRef) string {
	parts := make([]string, len(refs))
	for i, r := range refs {
		parts[i] = r.String()
	}
	return strings.Join(parts, ",")
}

// ParseFinders reads FindersKey back; a part it cannot read is left out.
func ParseFinders(s string) []FinderRef {
	var out []FinderRef
	for part := range strings.SplitSeq(s, ",") {
		name, v, ok := strings.Cut(part, "@")
		n, err := strconv.Atoi(v)
		if ok && name != "" && err == nil {
			out = append(out, FinderRef{Name: name, Version: n})
		}
	}
	return out
}

// SequenceCounts are how many sequences there are of each state.
type SequenceCounts struct {
	Suggested int
	Confirmed int
}

// SequenceCountAreas are the areas CountSequences is read from.
const SequenceCountAreas = AreaFiles | AreaSequences

// CheckSequence checks the steps of a sequence and its name.
func CheckSequence(name string, steps []SequenceStep) error {
	if name == "" || len(steps) < 2 || len(steps) > MaxSequenceSteps {
		return ErrBadSequence
	}
	seen := map[FileID]bool{}
	for _, s := range steps {
		if seen[s.File] || !KnownRole(s.Role) {
			return ErrBadSequence
		}
		seen[s.File] = true
	}
	return nil
}

// KnownRole says whether a role is of StepRoles.
func KnownRole(r StepRole) bool {
	for _, k := range StepRoles {
		if k == r {
			return true
		}
	}
	return false
}

// MarksOf are the marks of those of the files that are steps of the
// sequences, as read: the step counted among the sequence's steps read.
func MarksOf(seqs []Sequence, files []FileID) map[FileID]SequenceMark {
	want := map[FileID]bool{}
	for _, f := range files {
		want[f] = true
	}
	out := map[FileID]SequenceMark{}
	for _, s := range seqs {
		for i, st := range s.Steps {
			if want[st.File] {
				out[st.File] = SequenceMark{
					Sequence: s.ID, Name: s.Name, Step: i + 1, Steps: len(s.Steps), Role: st.Role, State: s.State, Offered: st.Offered,
					Maybe: s.Maybe && s.State == SequenceSuggested,
				}
			}
		}
	}
	return out
}

// NewSequenceUID is a random UUID (version 4).
func NewSequenceUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:]) // crypto/rand never fails on the systems the app runs on
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// SequenceLabelSource is the owner's answer a labelled pair came from
// (ADR 0061 §3).
type SequenceLabelSource string

const (
	LabelConfirm      SequenceLabelSource = "confirm"      // Confirm: every two steps are steps of one
	LabelNotSequence  SequenceLabelSource = "not_sequence" // Not a sequence: no two are
	LabelNotStep      SequenceLabelSource = "not_step"     // Not a step of this: that picture and each other step are not
	LabelAdd          SequenceLabelSource = "add"          // Add a picture: it and each step are
	LabelMakeSequence SequenceLabelSource = "make"         // Make a sequence from the selection: every two are
)

// SequenceLabel is one pair of pictures the owner answered about, kept to
// fit the rules' weights on later (ADR 0061 §3): whether the two are steps
// of one piece of work, the answer it came from, whether the finder had
// missed it (a sequence the owner made of pictures not suggested
// together), when, the finder at its version, and what the finder read of
// the pair then, as JSON.
type SequenceLabel struct {
	A, B     FileID // A < B
	Same     bool
	Source   SequenceLabelSource
	Missed   bool
	At       time.Time
	Finder   string // FinderRef.String
	Features string
}

// SequenceStore keeps the sequences (ADR 0061 §3). Every write marks
// AreaSequences; a write with a step is one step of undo.
type SequenceStore interface {
	// Sequence is one sequence with its steps; ErrNoRow when there is none.
	// The steps of deleted files are left out.
	Sequence(ctx context.Context, id SequenceID) (Sequence, error)
	// SequenceOf is the sequence a file is a step of; ok is false for none.
	SequenceOf(ctx context.Context, file FileID) (s Sequence, ok bool, err error)
	// SequenceMarks are the marks of the files that are steps, in one read;
	// a file in none is left out.
	SequenceMarks(ctx context.Context, files []FileID) (map[FileID]SequenceMark, error)
	// SequencesIn lists the sequences with a step in the folder, by ID.
	SequencesIn(ctx context.Context, dir DirID) ([]Sequence, error)
	// SequenceNots lists the owner's "not together" pairs of which both
	// files are given.
	SequenceNots(ctx context.Context, files []FileID) ([]DuplicatePair, error)
	// SequenceNotPairs lists every "not together" pair, by A, then B: what
	// the export writes.
	SequenceNotPairs(ctx context.Context) ([]DuplicatePair, error)
	// SequenceInputs lists the images of one folder the finding reads: on
	// disk, not deleted, by ID.
	SequenceInputs(ctx context.Context, dir DirID) ([]SequenceInput, error)
	// SequenceDirs lists the folders in the library holding two or more
	// such images, by ID.
	SequenceDirs(ctx context.Context) ([]DirID, error)
	// SequenceDirsDue lists those of SequenceDirs not last looked at with
	// the finders given (LookedAtSequences), by ID.
	SequenceDirsDue(ctx context.Context, with []FinderRef) ([]DirID, error)
	// CountSequences counts the sequences of two or more steps on disk,
	// of the files nsfw takes.
	CountSequences(ctx context.Context, nsfw NsfwChoice) (SequenceCounts, error)
	// SuggestedSequences lists the suggested sequences of two or more
	// steps on disk, as CountSequences counts them, the surest first, then
	// by ID (board 125).
	SuggestedSequences(ctx context.Context) ([]Sequence, error)
	// ConfirmedSequences lists the confirmed sequences of two or more steps
	// on disk, by ID: what the export writes (ADR 0061 §3).
	ConfirmedSequences(ctx context.Context) ([]Sequence, error)

	// MakeSequence makes a sequence of the steps, in their order, and
	// returns it. A picture in another sequence is taken out of it, which
	// goes when one step is left. An empty UID gets a new one. A file not
	// known is ErrNoRow; CheckSequence's errors are ErrBadSequence.
	MakeSequence(ctx context.Context, step StepID, s Sequence) (SequenceID, error)
	// SetSequenceSteps replaces the steps of a sequence: its order, roles
	// and pictures, as MakeSequence takes them; its state stays.
	SetSequenceSteps(ctx context.Context, step StepID, id SequenceID, steps []SequenceStep) error
	// RenameSequence names a sequence; an empty name is ErrBadSequence.
	RenameSequence(ctx context.Context, step StepID, id SequenceID, name string) error
	// ConfirmSequence confirms a sequence and the steps offered to it.
	ConfirmSequence(ctx context.Context, step StepID, id SequenceID) error
	// RejectSequence is "Not a sequence": the sequence goes, and no two of
	// its pictures are suggested together again.
	RejectSequence(ctx context.Context, step StepID, id SequenceID) error
	// AddSequenceNots keeps the pairs as "not together", each one way
	// round (PairOf), as an import brings them: a pair kept already stays
	// once, a file paired with itself is left out. A file not known is
	// ErrNoRow, and nothing is written.
	AddSequenceNots(ctx context.Context, step StepID, pairs []DuplicatePair) error
	// NotStep is "Not a step of this": the picture leaves the sequence and
	// is never suggested with its other steps again; a sequence left with
	// one step goes. A file not a step of it is ErrNoRow.
	NotStep(ctx context.Context, step StepID, id SequenceID, file FileID) error
	// SaveFoundSequences is the finding's write, no step of undo: the
	// suggested sequences of drop go (a confirmed one stays, without the
	// steps offered to it), then each of
	// add is made suggested, with its FoundBy and FoundWith; one of add
	// with the ID of a confirmed sequence has its steps offered to it,
	// after its own; one with the ID of a suggested sequence has its
	// FoundBy, FoundWith and Confidence set, its steps left. A picture in a sequence
	// by then is left out of a new one, which is skipped below two steps.
	// Sequences left with fewer than two steps go.
	SaveFoundSequences(ctx context.Context, drop []SequenceID, add []Sequence) error
	// LookedAtSequences records that the finders given looked at the
	// folder last; no step of undo, no count. A folder not known is
	// ErrNoRow.
	LookedAtSequences(ctx context.Context, dir DirID, with []FinderRef) error

	// SequenceLabels lists the labelled pairs, in the order recorded.
	SequenceLabels(ctx context.Context) ([]SequenceLabel, error)
	// RecordSequenceLabels keeps the labelled pairs as part of the step of
	// the answer they came from, so undoing it takes them away; no count.
	// Each pair is put A before B; a file not known is ErrNoRow, a pair of
	// one file ErrBadSequence, and nothing is kept.
	RecordSequenceLabels(ctx context.Context, step StepID, labels []SequenceLabel) error
}
