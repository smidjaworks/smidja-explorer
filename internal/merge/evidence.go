package merge

import (
	"encoding/json"

	"reflib/internal/tags/tagkey"

	"reflib/internal/metadata"

	c "reflib/internal/contracts"
)

// What of the evidence a piece came from, as the review screen names it.
const (
	FromTag     = "tag"      // a raw tag of a sidecar
	FromKeyword = "keyword"  // an IPTC keyword or an XMP subject
	FromCreator = "creator"  // the creator the metadata names
	FromArtist  = "artist"   // the artist a source claim names
	FromNameTag = "name_tag" // a tag in a file name: Danbooru's tag part or Zerochan's one tag
	FromAccount = "account"  // a site's account (ADR 0049 §5); with no role, a bare name
	// FromPersonShown is the IPTC Extension's person shown.
	FromPersonShown = "person_shown"
	FromSeries      = "series" // a suggested character's stored series (ADR 0049 §8)
	// FromChecked is the description model's yes to a described tag (ADR
	// 0036); FromResolved its choice of a tag for a new name (ADR 0012).
	FromChecked  = "checked"
	FromResolved = "resolved"
	// FromReadsLike is a description that reads like a tag by the text
	// model's vectors; FromWords one that has a tag's words (board 111).
	FromReadsLike = "reads_like"
	FromWords     = "words"
)

// Piece is one piece of evidence for a candidate: who said it, and with
// which model for a model's evidence, in which format (a sidecar's), what
// of it, the text as written, and what it is worth, trust times score.
type Piece struct {
	Producer string
	Model    string
	Format   string
	From     string
	Text     string
	P        float64
	// Raw is a model's own score before its trust; 0 for other producers.
	Raw float64
	// Least is, of a trained rule's, the lesser score of its two ways (ADR
	// 0085); 0 for any other.
	Least float64
	// Stated is the kind its source stated, empty for a bare name (ADR
	// 0049 §5).
	Stated c.TagType
	// Series are the series a tagger's label names with a character.
	Series []string
	// Held says why P is held under the suggestion threshold (HeldTwoKinds,
	// HeldSuspect); empty when it is not.
	Held string
	// Source is, for the resolver's piece, the producer of the new name it
	// read (Text), with that source's Format: where the name came from.
	Source string
}

// observation is a piece with how to look it up: the kind its namespace
// or its place states (or the file's stated artist gives a bare name), the
// raw tag, and whether it is a Danbooru name's tag part, split against the
// known keys.
type observation struct {
	Piece
	kind  c.TagType
	raw   c.RawTag
	split bool
	tag   c.TagID // a known tag by its ID: the classifier's and the matcher's evidence
	// desc is, for the matcher's, the hash of the description the tag was
	// checked against: it counts only while the tag's is the same.
	desc    uint32
	checked bool
	// knownOnly finds a tag or nothing: an account proposed as another
	// name of an artist.
	knownOnly bool
}

// observations reads the evidence the merge uses (ADR 0045 §5, 0047 §3):
// the sidecars' raw tags, the artists and name tags of source claims, the
// keywords and creators of the metadata, and the tags of the counted
// models. Everything else is left out.
func observations(evidence []c.Evidence, r Rules) []observation {
	var out []observation
	for _, e := range evidence {
		switch {
		case modelProducers[e.Producer]:
			out = append(out, modelTags(e, r)...)
		case e.Producer == c.ProducerMatcher && e.Kind == c.EvidenceTagScores:
			out = append(out, checkedTags(e)...)
		case e.Producer == c.ProducerCaptionMatch && e.Kind == c.EvidenceTagScores:
			out = append(out, captionTags(e)...)
		case e.Kind == c.EvidenceRawTags && e.Producer == c.ProducerSidecar:
			out = append(out, rawTags(e)...)
		case e.Kind == c.EvidenceSource:
			out = append(out, claimed(e)...)
		case e.Kind == c.EvidenceMetadata && e.Producer == c.ProducerMetadata:
			out = append(out, credits(e)...)
		}
	}
	return out
}

// rawTags are a sidecar's tags, each with the kind the read of sources
// gave it (stated, or guessed as the file's artist), else the one its
// namespace states. A tag without a namespace may carry one in its text,
// as a text sidecar's "artist:name".
func rawTags(e c.Evidence) []observation {
	var tags []c.RawTag
	if json.Unmarshal(e.Payload, &tags) != nil {
		return nil
	}
	out := make([]observation, 0, len(tags))
	for _, t := range tags {
		ns, text := t.Namespace, t.Text
		if prefix, rest, ok := tagkey.SplitNamespace(text); ok && ns == "" && t.Kind == "" {
			ns, text = prefix, rest
		}
		score := float64(t.Score)
		if score <= 0 {
			score = 1
		}
		kind, stated := nameKind(t)
		if kind == "" {
			kind, _ = tagkey.NamespaceKind(ns)
			stated = kind
		}
		out = append(out, observation{
			Piece: Piece{Producer: e.Producer, Format: e.Model, From: FromTag, Text: text, P: trusts[e.Producer].p * score, Stated: stated},
			kind:  kind, raw: t,
		})
	}
	return out
}

// nameKind is the kind a read of sources gave a name, and the same kind
// again when its source stated it; a guess gives it only as the kind.
func nameKind(t c.RawTag) (kind, stated c.TagType) {
	if t.KindSource == c.KindStated {
		return t.Kind, t.Kind
	}
	return t.Kind, ""
}

// claimed is what a source claim names: its names (the artists, the
// people shown, a site's account), each at its own confidence or the
// claim's, the tags of a Danbooru name and the one tag of a Zerochan name,
// read whole. A claim read before its names were kept names its artist.
func claimed(e c.Evidence) []observation {
	tr, known := trusts[e.Producer]
	var cl c.SourceClaim
	if !known || json.Unmarshal(e.Payload, &cl) != nil {
		return nil
	}
	p := cl.Confidence
	if p <= 0 {
		p = tr.p
	}
	names := cl.Names
	if len(names) == 0 && cl.Artist != "" {
		names = []c.RawTag{{Text: cl.Artist, Namespace: "artist", Kind: c.TagArtist, KindSource: c.KindStated}}
	}
	out := make([]observation, 0, len(names)+2)
	for _, n := range names {
		out = append(out, claimedName(e, n, p))
	}
	if cl.Tags != "" {
		out = append(out, observation{
			Piece: Piece{Producer: e.Producer, From: FromNameTag, Text: cl.Tags, P: nameTagTrust},
			split: true,
		})
	}
	if cl.Tag != "" {
		out = append(out, observation{
			Piece: Piece{Producer: e.Producer, From: FromNameTag, Text: cl.Tag, P: nameTagTrust},
			raw:   c.RawTag{Text: cl.Tag, Score: 1},
		})
	}
	return out
}

// claimedName is one name of a claim: its kind, where it came from, and
// its confidence, the claim's p when it has none. An account proposed as
// another name of an artist only finds a tag; it is never a new name.
func claimedName(e c.Evidence, n c.RawTag, p float64) observation {
	if n.Score > 0 {
		p = float64(n.Score)
	}
	if e.Producer == c.ProducerExtension {
		p = min(p, c.ExtensionCapMost) // no name of an extension past the most an owner may raise it to
	}
	from := string(n.From)
	if from == "" {
		from = FromArtist
	}
	kind, stated := nameKind(n)
	return observation{
		Piece: Piece{Producer: e.Producer, Format: e.Model, From: from, Text: n.Text, P: p, Stated: stated},
		kind:  kind, raw: c.RawTag{Text: n.Text, Namespace: string(kind), Score: 1},
		knownOnly: n.Of != "",
	}
}

// credits are the keywords, the creators and the people shown of the
// embedded metadata.
func credits(e c.Evidence) []observation {
	var raw map[string]string
	if json.Unmarshal(e.Payload, &raw) != nil {
		return nil
	}
	keywords, creators := metadata.Credits(raw)
	p := trusts[c.ProducerMetadata].p
	out := make([]observation, 0, len(keywords)+len(creators))
	for _, name := range metadata.PersonsShown(raw) {
		out = append(out, observation{
			Piece: Piece{Producer: e.Producer, From: FromPersonShown, Text: name, P: p, Stated: c.TagPerson},
			kind:  c.TagPerson, raw: c.RawTag{Text: name, Namespace: "person", Score: 1},
		})
	}
	for _, k := range keywords {
		out = append(out, observation{
			Piece: Piece{Producer: e.Producer, From: FromKeyword, Text: k, P: p},
			raw:   c.RawTag{Text: k, Score: 1},
		})
	}
	for _, name := range creators {
		out = append(out, observation{
			Piece: Piece{Producer: e.Producer, From: FromCreator, Text: name, P: p, Stated: c.TagArtist},
			kind:  c.TagArtist, raw: c.RawTag{Text: name, Namespace: "artist", Score: 1},
		})
	}
	return out
}
