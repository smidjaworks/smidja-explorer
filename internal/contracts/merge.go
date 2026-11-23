package contracts

import "context"

// Merge (ADR 0012)

// AliasResolver maps a raw tag to a canonical one.
type AliasResolver interface {
	Resolve(raw RawTag) (tag Tag, ok bool)
}

// TrustPolicy ranks producers. Higher wins a conflict; agreement between
// producers raises confidence. The default order is in ADR 0012.
type TrustPolicy interface {
	Trust(producer string) int
}

// MergeResult is what the merge step proposes for one file.
type MergeResult struct {
	Assignments []TagAssignment // state is always TagSuggested
	Review      []ReviewItem    // conflicts, low-confidence picks, unresolved raw tags
}

// Merger derives tag suggestions from all evidence for a file. It must be
// deterministic and must never touch a confirmed or rejected assignment.
type Merger interface {
	Merge(ctx context.Context, file FileID, evidence []Evidence, existing []TagAssignment) (MergeResult, error)
}

// LeftoverResolver asks a local language model to map unresolved raw tags and
// captions to tags. It may only choose from the candidates it is given; new
// names come back as proposals for the owner, never as assignments.
type LeftoverResolver interface {
	Resolve(ctx context.Context, unresolved []RawTag, captions []Caption, candidates []Tag) (matched []TagAssignment, proposed []Tag, err error)
}

// ReviewKind is why something needs the owner's attention.
type ReviewKind string

const (
	ReviewConflict   ReviewKind = "conflict"   // producers disagree on a single-valued type
	ReviewUnsure     ReviewKind = "unsure"     // best candidate is below the confidence threshold
	ReviewUnresolved ReviewKind = "unresolved" // raw tags no alias matched
	ReviewNewTag     ReviewKind = "new_tag"    // the resolver proposes a tag that does not exist
)

// ReviewItem is one entry of the review screen beyond plain suggestions.
type ReviewItem struct {
	ID         ReviewID
	File       FileID
	Kind       ReviewKind
	Type       TagType         // for conflict and unsure
	Candidates []TagAssignment // for conflict and unsure
	Raw        []RawTag        // for unresolved
	Proposed   *Tag            // for new_tag
}
