// Package merge turns a file's evidence into tag suggestions and review
// items (ADR 0012, 0045): the evidence is normalised and looked up in the
// vocabulary, each candidate's confidence is combined from the producers
// that support it, and the thresholds sort the candidates into
// suggestions, unsure items, conflicts and new names. It is pure and
// deterministic: the same evidence, vocabulary and rules give the same
// result. A tag the owner confirmed or rejected is never touched.
// auto.go carries out the owner's rules that put a tag on by the
// classifier's score (ADR 0085).
package merge

import (
	"cmp"
	"hash/fnv"
	"slices"
	"strconv"

	c "reflib/internal/contracts"
)

// Version is the version of the rules: the trust table, the caps, the
// normalisation, the lookup by kind and the built-in list of ignored
// names. Rules.Version adds the thresholds. When it changes, every library
// file is merged again: 2 is the tag identity of ADR 0049, 3 the tags
// matched against a file's description (board 111), 4 a person's face
// (ADR 0065 §7), 5 the creators of the metadata as the file lists them, no
// name cut at its comma.
const Version = "5"

// Rules are the thresholds of the merge (ADR 0045 §2), and the models
// whose evidence counts, with their trust (ADR 0047 §8).
type Rules struct {
	Suggest  float64 // a candidate at this or more is a suggestion
	Unsure   float64 // from this to Suggest, an unsure item; under it, dropped
	Conflict float64 // a runner-up of a single-valued kind at this or more makes a conflict
	// Models are the counted models: those that hold a role now (for the
	// classifier, a rule kind on its embedding model), each with the trust
	// of its catalogue entry or rule kind. A model's evidence not in it
	// does not count.
	Models []ModelTrust
}

// ModelTrust is a counted model and its trust, 0 to 1, with its
// vocabulary: the labels its label_scores index, the kind each namespace
// gives and the namespaces never read. The version hashes the trust only:
// the labels of an installed model do not change.
type ModelTrust struct {
	Producer   string
	Model      string
	Trust      float64
	Vocabulary c.Vocabulary
}

// DefaultRules are the thresholds agreed with the owner.
func DefaultRules() Rules { return Rules{Suggest: 0.6, Unsure: 0.3, Conflict: 0.5} }

// Version is the version the merge runs with: the rules', the
// thresholds', and a short hash of the counted models with their trust, so
// a trust changed in the catalogue, or a role that changed model, merges
// every file again.
func (r Rules) Version() string {
	v := Version + ":" + ftoa(r.Suggest) + ":" + ftoa(r.Unsure) + ":" + ftoa(r.Conflict)
	if len(r.Models) > 0 {
		v += ":" + modelsHash(r.Models)
	}
	return v
}

// byModel are the models sorted by producer and model.
func byModel(models []ModelTrust) []ModelTrust {
	sorted := slices.Clone(models)
	slices.SortFunc(sorted, func(a, b ModelTrust) int {
		return cmp.Or(cmp.Compare(a.Producer, b.Producer), cmp.Compare(a.Model, b.Model))
	})
	return sorted
}

// modelsHash is a short hash of the models with their trust, sorted by
// producer and model.
func modelsHash(models []ModelTrust) string {
	h := fnv.New64a()
	for _, m := range byModel(models) {
		_, _ = h.Write([]byte(m.Producer + "|" + m.Model + "|" + ftoa(m.Trust) + "|"))
	}
	return strconv.FormatUint(h.Sum64(), 36)
}

// Trust is the trust of a model's evidence, and whether it counts: only
// the evidence of a counted model does.
func (r Rules) Trust(producer, model string) (float64, bool) {
	m, ok := r.model(producer, model)
	return m.Trust, ok
}

// model is a counted model.
func (r Rules) model(producer, model string) (ModelTrust, bool) {
	for _, m := range r.Models {
		if m.Producer == producer && m.Model == model {
			return m, true
		}
	}
	return ModelTrust{}, false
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
	// An extension's source claims (ADR 0072): a local producer at rank 3,
	// each claim at its own confidence, capped below a sidecar's unless
	// the owner raised the extension's cap (claimed).
	c.ProducerExtension: {rank: 3, p: c.ExtensionCapDefault},
	// The models' trust is per model, from Rules.Models (ADR 0047 §8).
	c.ProducerTagger:     {rank: 4},
	c.ProducerClassifier: {rank: 5},
	// A person's face (ADR 0065 §7): with the taggers, at the trust of
	// the recogniser.
	c.ProducerFaceMatch: {rank: 4},
	// The description model's answers in phase 5 (ADR 0036, 0012 step 3):
	// one strong yes, or a leftover mapped from a strong name, reaches the
	// cap of their rank, which is the suggestion threshold.
	c.ProducerMatcher:  {rank: 6, p: 0.75},
	c.ProducerResolver: {rank: 6, p: 0.75},
	// The tags matched against a file's description (board 111, D7, D8):
	// the same model's words, so the same rank and cap; its vectors and
	// its words each alone a Not sure item, together a suggestion.
	c.ProducerCaptionMatch: {rank: 6, p: 0.5},
}

// nameTagTrust is what a tag in a file name is worth: Danbooru's names are
// cut short and join tags with '_', and Zerochan's spells a tag with dots.
const nameTagTrust = 0.5

// caps keep any number of weak producers of one rank under what one strong
// rank gives.
var caps = map[int]float64{2: 0.95, 3: 0.85, 4: 0.8, 5: 0.75, 6: 0.6}

// singleValued are the kinds a file has one of: medium alone (ADR 0049
// §8). Artists, people, characters and series take any number.
var singleValued = map[c.TagType]bool{c.TagMedium: true}

// descriptive are the kinds that describe the image; the others name one
// particular thing each (ADR 0049 §1).
var descriptive = map[c.TagType]bool{c.TagMedium: true, c.TagSubject: true, c.TagGeneral: true, c.TagMeta: true}

// censusMinFiles is on how many files the census must state a key as one
// kind for a bare name to be guessed that kind.
const censusMinFiles = 3

// Why a piece is held under the suggestion threshold (ADR 0049 §8): it
// may be Not sure, never a suggestion alone.
const (
	HeldTwoKinds = "two_kinds" // a bare name a tag or alias has in two kinds
	HeldSuspect  = "suspect"   // found through an alias under suspicion (§7)
)

// photoKeys are the keys of the medium or subject that make a file a
// photo, for an account with no role.
var photoKeys = map[string]bool{"photo": true, "cosplay": true}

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

// SingleValued says whether a file has one tag of a kind at most: a
// medium.
func SingleValued(t c.TagType) bool { return singleValued[t] }
