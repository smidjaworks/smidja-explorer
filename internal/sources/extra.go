package sources

import (
	"cmp"
	"context"
	"slices"
	"strings"

	c "reflib/internal/contracts"
)

// An extension's source claims (ADR 0072, step 2.3): kept as its results,
// read with a file's own claims, they help settle its site and its post.
// Their evidence is the extensions' to write (ExtraEvidence), when a
// result is kept or dropped; a read never writes or replaces it, as
// c.ProducerExtension is not one of c.SourceProducers.

// Extra is one extension's claims of a file, as its result keeps them.
type Extra struct {
	// Model is the extension that answered and its version: "<id>@<version>".
	Model string
	// Cap is the most confidence a claim counts with; 0 is
	// c.ExtensionCapDefault, and none is past c.ExtensionCapMost.
	Cap    float64
	Claims []c.SourceClaim
}

// Capped are the claims with their confidence, and their names' scores,
// kept to the cap.
func (e Extra) Capped() []c.SourceClaim {
	limit := e.Cap
	if limit <= 0 {
		limit = c.ExtensionCapDefault
	}
	limit = min(limit, c.ExtensionCapMost)
	out := make([]c.SourceClaim, 0, len(e.Claims))
	for _, cl := range e.Claims {
		cl.Confidence = min(cl.Confidence, limit)
		names := slices.Clone(cl.Names)
		for i := range names {
			names[i].Score = min(names[i].Score, float32(limit))
		}
		cl.Names = names
		out = append(out, cl)
	}
	return out
}

// extraClaims are the claims of the extensions, capped, as the read weighs
// them; their evidence is not the read's.
func extraClaims(extras []Extra) []claim {
	var out []claim
	for _, e := range extras {
		for _, cl := range e.Capped() {
			out = append(out, claim{producer: c.ProducerExtension, model: e.Model, SourceClaim: cl, kept: true})
		}
	}
	return out
}

// ExtraEvidence is an extension's one evidence row of a file: its claims
// capped and folded into one, the strongest's site, post and artist, every
// claim's names at that claim's confidence. ok is false when no claim
// names anything.
func ExtraEvidence(file c.FileID, e Extra) (c.Evidence, bool) {
	claims := e.Capped()
	if len(claims) == 0 {
		return c.Evidence{}, false
	}
	slices.SortStableFunc(claims, func(a, b c.SourceClaim) int { return cmp.Compare(b.Confidence, a.Confidence) })
	folded := claims[0]
	folded.Names = nil
	for _, cl := range claims {
		for _, n := range cl.Names {
			if n.Score <= 0 {
				n.Score = float32(cl.Confidence)
			}
			folded.Names = append(folded.Names, n)
		}
	}
	return row(file, c.ProducerExtension, e.Model, c.EvidenceSource, folded), true
}

// ExtraModel is the evidence's model of an extension's version.
func ExtraModel(id, version string) string { return id + "@" + version }

// ExtraOf says whether an evidence model is the extension id's, of any
// version.
func ExtraOf(model, id string) bool { return strings.HasPrefix(model, id+"@") }

// VersionWith is Version with the extensions that find sources folded in,
// each "<id>@<version>", in any order: a new one, or a new version of one,
// has every file read again.
func VersionWith(extensions []string) string {
	if len(extensions) == 0 {
		return Version()
	}
	sorted := slices.Sorted(slices.Values(extensions))
	return Version() + "+" + strings.Join(sorted, ",")
}

// Version is what the reader's reads are made with now: Version, with
// the extensions that find sources when Versions is set.
func (r Reader) Version(ctx context.Context) (string, error) {
	if r.Versions == nil {
		return Version(), nil
	}
	ids, err := r.Versions(ctx)
	if err != nil {
		return "", err
	}
	return VersionWith(ids), nil
}

// extras are the extensions' claims of the files, read once a chunk;
// none when Extra is not set.
func (p *Pass) extras(ctx context.Context, ids []c.FileID) (map[c.FileID][]Extra, error) {
	if p.r.Extra == nil {
		return nil, nil
	}
	return p.r.Extra(ctx, ids)
}

// readVersion reads the reads' version once a pass.
func (p *Pass) readVersion(ctx context.Context) error {
	if p.version != "" {
		return nil
	}
	v, err := p.r.Version(ctx)
	p.version = v
	return err
}
