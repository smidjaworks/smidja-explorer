package contracts

import (
	"context"
	"hash/fnv"
)

// The matcher's check (ADR 0036 step 2): the description model is given an
// image and the tags step 1 found plausible, each with its description,
// and answers which apply. It chooses only from the tags it is given.

// MaxMatchTags is the most tags one check asks about.
const MaxMatchTags = 8

// TagCheck is a tag a check asks about, with its description.
type TagCheck struct {
	Tag         TagID
	Name        string
	Description string
}

// MatchInput is one image view and the tags to check on it.
type MatchInput struct {
	Input
	Tags []TagCheck
}

// MatchResult is a check's answer for one input, in the order given: of
// its tags, those that apply.
type MatchResult struct {
	File    FileID
	Ref     ViewRef
	Applies []TagID
	Err     error // this input only: a missing file, an answer cut, unreadable or refused
}

// Matcher checks tags on images on the description model's server. Its
// Info is the description model's, with Producer matcher.
type Matcher interface {
	Info() ModelInfo
	// Match answers a batch, one result per input in order. Its error is
	// for the whole batch (no server, ctx cancelled).
	Match(ctx context.Context, in []MatchInput) ([]MatchResult, error)
}

// DescriptionHash is the hash of a tag's description a check was made
// against: the matcher's evidence of a tag counts only while the tag's
// description is the same (ADR 0036).
func DescriptionHash(description string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(description))
	return h.Sum32()
}
