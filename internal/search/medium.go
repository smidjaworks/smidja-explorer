package search

import (
	"strings"

	c "reflib/internal/contracts"
)

// The medium filter (board 58, part 0 decision 2): medium:photo,
// medium:art, medium:ai and medium:screenshot name a group of medium tags;
// any other value names one medium tag, by name or alias. A file is in a
// group by its confirmed medium, or by its suggested one while it has none
// confirmed; one with no medium yet is in none. medium:video is the files of
// that kind, which are in no other medium. Several groups take the
// files of any of them; a minus leaves a group or a tag out.

// MediumGroup is a group of the medium filter: its key in the syntax and
// the names of the medium tags it takes, as the library seeds them.
type MediumGroup struct {
	Key   string
	Names []string
}

// The seeded names that are also group keys.
const (
	seededPhoto      = "photo"
	seededScreenshot = "screenshot"
)

// MediumGroups are the four groups, in the order the sidebar lists them.
var MediumGroups = []MediumGroup{
	{Key: seededPhoto, Names: []string{seededPhoto}},
	{Key: "art", Names: []string{"illustration", "sketch", "3D render", "pixel art"}},
	{Key: "ai", Names: []string{"AI-generated"}},
	{Key: seededScreenshot, Names: []string{seededScreenshot}},
}

// MediumVideo is the fifth key of the filter: the files of the kind video,
// which no tag decides (ADR 0082 §4). It stands last, as the one not guessed.
const MediumVideo = "video"

// MediumKindOf is the kind of file a value of medium: names; ok is false
// for a value that names a group of tags or a tag.
func MediumKindOf(value string) (c.MediaKind, bool) {
	if strings.EqualFold(strings.TrimSpace(value), MediumVideo) {
		return c.KindVideo, true
	}
	return "", false
}

// MediumGroupOf is the group a value of medium: names, read without regard
// to case; ok is false for a value that names a tag instead.
func MediumGroupOf(value string) (MediumGroup, bool) {
	want := strings.ToLower(strings.TrimSpace(value))
	for _, g := range MediumGroups {
		if g.Key == want {
			return g, true
		}
	}
	return MediumGroup{}, false
}

// MediumTerm is a medium: term, a group or a tag by name.
type MediumTerm struct {
	Value   string // as typed, without quotes
	Negated bool
}
