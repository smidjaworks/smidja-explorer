// Package merge turns a file's evidence into tag suggestions and review
// items (ADR 0012, 0045): the evidence is normalised and looked up in the
// vocabulary, each candidate's confidence is combined from the producers
// that support it, and the thresholds sort the candidates into
// suggestions, unsure items, conflicts and new names. It is pure and
// deterministic: the same evidence, vocabulary and rules give the same
// result. A tag the owner confirmed or rejected is never touched.
package merge

import (
	"strconv"

	c "reflib/internal/contracts"
)

// Version is the version of the rules: the trust table, the caps, the
// normalisation and the built-in list of ignored names. Rules.Version adds
// the thresholds. When it changes, every library file is merged again.
const Version = "1"

// Rules are the thresholds of the merge (ADR 0045 §2).
type Rules struct {
	Suggest  float64 // a candidate at this or more is a suggestion
	Unsure   float64 // from this to Suggest, an unsure item; under it, dropped
	Conflict float64 // a runner-up of a single-valued kind at this or more makes a conflict
}

// DefaultRules are the thresholds agreed with the owner.
func DefaultRules() Rules { return Rules{Suggest: 0.6, Unsure: 0.3, Conflict: 0.5} }

// Version is the version the merge runs with: the rules' and the
// thresholds'.
func (r Rules) Version() string {
	return Version + ":" + ftoa(r.Suggest) + ":" + ftoa(r.Unsure) + ":" + ftoa(r.Conflict)
}

// maxConfidence is the most the merge gives: only the owner makes a tag
// certain.
const maxConfidence = 0.99

// trust is what a producer's evidence is worth in phase 3: its rank
// (ADR 0012) and its trust. A source claim carries its own confidence and
// uses the trust only when it gives none.
type trust struct {
	rank int
	p    float64
}

var trusts = map[string]trust{
	c.ProducerSourcePost: {rank: 2, p: 0.85},
	c.ProducerSidecar:    {rank: 2, p: 0.8},
	c.ProducerMetadata:   {rank: 3, p: 0.7},
	c.ProducerFilename:   {rank: 3, p: 0.7},
	c.ProducerOrigin:     {rank: 3, p: 0.9},
}

// nameTagTrust is what a tag in a file name is worth: Danbooru's names are
// cut short and join tags with '_', and Zerochan's spells a tag with dots.
const nameTagTrust = 0.5

// caps keep any number of weak producers of one rank under what one strong
// rank gives.
var caps = map[int]float64{2: 0.95, 3: 0.85, 4: 0.8, 5: 0.75, 6: 0.6}

// singleValued are the kinds a file has one of.
var singleValued = map[c.TagType]bool{c.TagArtist: true, c.TagMedium: true}

// namespaces are the namespaces a raw tag may carry that propose a kind;
// copyright is a series.
var namespaces = map[string]c.TagType{
	"artist":    c.TagArtist,
	"character": c.TagCharacter,
	"copyright": c.TagSeries,
	"series":    c.TagSeries,
	"general":   c.TagGeneral,
	"meta":      c.TagGeneral,
}

// Housekeeping is the built-in list of ignored names: the tags sites use
// for their own housekeeping, by key. The owner can stop ignoring one.
var Housekeeping = []string{
	"absurdres", "bad id", "bad link", "bad pixiv id", "bad twitter id", "check translation",
	"commentary", "commentary request", "duplicate", "english commentary", "highres",
	"image sample", "incredibly absurdres", "lowres", "md5 mismatch", "partial commentary",
	"tagme", "translated", "translation request",
}

// ftoa writes a threshold the shortest way.
func ftoa(f float64) string { return strconv.FormatFloat(f, 'g', -1, 64) }

// SingleValued says whether a file has one tag of a kind at most: an
// artist, a medium.
func SingleValued(t c.TagType) bool { return singleValued[t] }
