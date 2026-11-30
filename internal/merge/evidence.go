package merge

import (
	"encoding/json"
	"strings"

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
	FromAccount = "account"  // a site's account with no role (ADR 0049 §5)
	FromSeries  = "series"   // a suggested character's stored series (ADR 0049 §8)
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
	// Stated is the kind its source stated, empty for a bare name (ADR
	// 0049 §5).
	Stated c.TagType
	// Series are the series a tagger's label names with a character.
	Series []string
	// Held says why P is held under the suggestion threshold (HeldTwoKinds,
	// HeldSuspect); empty when it is not.
	Held string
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
	tag   c.TagID // a known tag by its ID: the classifier's evidence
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

// rawTags are a sidecar's tags. A tag without a namespace may carry one in
// its text, as a text sidecar's "artist:name".
func rawTags(e c.Evidence) []observation {
	var tags []c.RawTag
	if json.Unmarshal(e.Payload, &tags) != nil {
		return nil
	}
	out := make([]observation, 0, len(tags))
	for _, t := range tags {
		ns, text := t.Namespace, t.Text
		if prefix, rest, ok := strings.Cut(text, ":"); ok && ns == "" && namespaces[strings.ToLower(prefix)] != "" {
			ns, text = strings.ToLower(prefix), rest
		}
		score := float64(t.Score)
		if score <= 0 {
			score = 1
		}
		kind := namespaces[strings.ToLower(ns)]
		out = append(out, observation{
			Piece: Piece{Producer: e.Producer, Format: e.Model, From: FromTag, Text: text, P: trusts[e.Producer].p * score, Stated: kind},
			kind:  kind, raw: t,
		})
	}
	return out
}

// claimRead is a source claim as the merge reads it: Account is a site's
// account with no role (ADR 0049 §5), a bare name.
type claimRead struct {
	c.SourceClaim
	Account string `json:"account,omitempty"`
}

// claimed is what a source claim names: the artist and an account with no
// role, at the claim's confidence, the tags of a Danbooru name and the one
// tag of a Zerochan name, read whole.
func claimed(e c.Evidence) []observation {
	tr, known := trusts[e.Producer]
	var cl claimRead
	if !known || json.Unmarshal(e.Payload, &cl) != nil {
		return nil
	}
	p := cl.Confidence
	if p <= 0 {
		p = tr.p
	}
	var out []observation
	if cl.Artist != "" {
		out = append(out, observation{
			Piece: Piece{Producer: e.Producer, Format: e.Model, From: FromArtist, Text: cl.Artist, P: p, Stated: c.TagArtist},
			kind:  c.TagArtist, raw: c.RawTag{Text: cl.Artist, Namespace: "artist", Score: 1},
		})
	}
	if cl.Account != "" {
		out = append(out, observation{
			Piece: Piece{Producer: e.Producer, Format: e.Model, From: FromAccount, Text: cl.Account, P: p},
			raw:   c.RawTag{Text: cl.Account, Score: 1},
		})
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

// credits are the keywords and creators of the embedded metadata.
func credits(e c.Evidence) []observation {
	var raw map[string]string
	if json.Unmarshal(e.Payload, &raw) != nil {
		return nil
	}
	keywords, creators := metadata.Credits(raw)
	p := trusts[c.ProducerMetadata].p
	out := make([]observation, 0, len(keywords)+len(creators))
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
