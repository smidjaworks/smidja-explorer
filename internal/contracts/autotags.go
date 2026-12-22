package contracts

import (
	"context"
	"errors"
	"slices"
	"time"
)

// Tags put on by the owner's rules (ADR 0085).

// ProducerAutoTag is among the producers of a tag a rule of the owner's put
// on a file, beside the evidence it went by. It writes no evidence.
const ProducerAutoTag = "auto_tag"

// AutoMin and AutoMax are the least and the most sure a rule may ask the
// classifier to be, in hundredths.
const (
	AutoMin = 50
	AutoMax = 99
	// AutoSureLeast is what a rule that is Sure asks of each of a trained
	// rule's two ways to score, in hundredths (board 263).
	AutoSureLeast = 80
)

// ErrBadAutoRule is a rule that asks for less than AutoMin or more than
// AutoMax.
var ErrBadAutoRule = errors.New("a rule tags from 50 to 99 per cent")

// AutoRule has a tag put on every file the classifier is at least Percent
// sure of, while On. Sure asks more of a file scored by a trained rule: each
// of its two ways to score has to give AutoSureLeast by itself. It says
// nothing of a file scored in any other way.
type AutoRule struct {
	Tag     TagID
	Percent int
	On      bool
	Sure    bool
}

// Valid is ErrBadAutoRule for a percentage out of range.
func (r AutoRule) Valid() error {
	if r.Percent < AutoMin || r.Percent > AutoMax {
		return ErrBadAutoRule
	}
	return nil
}

// AutoRun is one run of a rule: when it began, and how many files still
// have the tag from it, unanswered by the owner.
type AutoRun struct {
	Tag   TagID
	At    time.Time
	Files int
}

// RuleMade says whether a rule put the tag on the file and the owner has
// not said anything of it: a tag the file has, but no answer to learn from.
func RuleMade(a TagAssignment) bool {
	return a.State == TagConfirmed && slices.Contains(a.Producers, ProducerAutoTag) && !slices.Contains(a.Producers, ProducerManual)
}

// AutoTagStore keeps the owner's rules and what they tagged.
type AutoTagStore interface {
	// AutoRules lists the rules, by tag.
	AutoRules(ctx context.Context) ([]AutoRule, error)
	// PutAutoRule writes a tag's rule, replacing the one stored; one that is
	// on marks due for the merge, which carries it out, the files the tag is
	// suggested or not sure for. An unknown tag is ErrNoRow.
	PutAutoRule(ctx context.Context, r AutoRule) error
	// DeleteAutoRule removes a tag's rule; the tags it put on stay.
	DeleteAutoRule(ctx context.Context, tag TagID) error
	// AutoOpen lists, by ID, the files a tag's rule has still to say of: the
	// tag is suggested or not sure on them, and no rule put it there before.
	AutoOpen(ctx context.Context, tag TagID) ([]FileID, error)
	// AutoTag confirms the tags on their files for the rules, with
	// ProducerAutoTag beside the producers given, as part of the run that
	// began at run, and marks the files due. A tag the owner answered for is
	// left as it is, and so is one a rule put on that file before: what was
	// taken back is not put on again. It returns the files it tagged. It is
	// no step of undo: TakeBackAutoRun is.
	AutoTag(ctx context.Context, run time.Time, tags []TagAssignment) ([]FileID, error)
	// AutoRuns lists a tag's runs with files left, newest first, by the
	// files nsfw takes alone.
	AutoRuns(ctx context.Context, tag TagID, limit int, nsfw NsfwChoice) ([]AutoRun, error)
	// TakeBackAutoRun takes the tag off the files the run put it on, but
	// those the owner answered for since, and marks them due, so that it is
	// a suggestion again. It returns the files.
	TakeBackAutoRun(ctx context.Context, step StepID, tag TagID, run time.Time) ([]FileID, error)
}
