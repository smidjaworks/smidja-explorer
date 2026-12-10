package sources

import (
	"cmp"
	"encoding/json"
	"slices"

	"reflib/internal/sites"

	c "reflib/internal/contracts"
)

// readerVersion changes when what a read derives changes; with the site
// list's version it makes Version.
const readerVersion = "3"

// Version is what a read is made with: when it changes, every file is read
// again in the background.
func Version() string { return readerVersion + ":" + sites.Version() }

// weightSidecar is how much a sidecar's site says: written by the tool or
// the person who saved the file (ADR 0012, rank 2), but copied by hand at
// times.
const weightSidecar = 0.8

// Input is what is known of one file when its sources are read.
type Input struct {
	File      c.FileID
	Name      string
	MD5       string // the file's own, lower-case hex; empty until the worker read it
	Origin    c.Origin
	HasOrigin bool
	Sidecars  []Sidecar
	// Artists are the keys (tagkey.Alias) of the artists the library
	// knows, by a tag's name or another name of an artist tag: a file
	// name's "a_and_b" is two artists only when both are among them.
	Artists map[string]bool
	// Extra are the extensions' claims of the file, kept as their results:
	// weighed with the rest, their evidence left to the extensions.
	Extra []Extra
}

// claim is one producer's word on the post, with where it came from.
type claim struct {
	producer string
	model    string // the sidecar's format, so two sidecars stay apart
	c.SourceClaim
	kept bool // an extension's, whose evidence the read does not write
}

// Derive turns what is known of a file into a read: one claim per producer
// that says something, raw tags from the sidecars, and the site the claims
// settle on. The site is the one with the highest combined confidence; a
// recorded origin or a name beats a sidecar on a tie.
func Derive(in Input) c.SourceRead {
	claims := nameAndOrigin(in)
	for _, s := range in.Sidecars {
		if cl, ok := sidecarClaim(s); ok {
			claims = append(claims, cl)
		}
	}
	claims = append(claims, extraClaims(in.Extra)...)
	r := c.SourceRead{File: in.File, Version: Version(), Origin: in.Origin, HasOrigin: in.HasOrigin}
	r.Site, r.Confidence = settle(claims)
	if src, ok := sourceOf(r.Site, claims, in.Origin); ok {
		r.Sources = []c.Source{src}
	}
	r.Evidence = evidence(in, claims)
	return r
}

// nameAndOrigin are the claims of the recorded origin and of the name,
// read together against the site list and weighed against the MD5.
func nameAndOrigin(in Input) []claim {
	m := sites.Match(in.Origin, in.Name).WithFileMD5(in.MD5)
	var out []claim
	if in.HasOrigin {
		o := c.SourceClaim{
			HostURL: in.Origin.HostURL, ReferrerURL: in.Origin.ReferrerURL, Zone: in.Origin.Zone,
			Confidence: m.OriginConfidence,
		}
		if m.From&(sites.FromHost|sites.FromReferrer) != 0 {
			o.Site, o.MediaURL = m.Site, m.MediaURL
		}
		if page := sites.Match(in.Origin, ""); page.Site == o.Site && o.Site != "" {
			o.PostURL, o.Artist = page.PostURL, page.Artist // what the recorded page names
		}
		if o.Artist != "" {
			o.Names = []c.RawTag{account(o.Site, o.Artist, o.Confidence)}
		}
		out = append(out, claim{producer: c.ProducerOrigin, SourceClaim: o})
	}
	if m.From&sites.FromName != 0 {
		out = append(out, claim{producer: c.ProducerFilename, SourceClaim: c.SourceClaim{
			Site: m.Site, PostURL: m.PostURL, Artist: m.Artist, Tags: m.Tags, Tag: m.Tag, MD5: m.MD5, Confidence: m.NameConfidence,
			Names: nameArtists(m.Artist, in.Artists, m.NameConfidence),
		}})
	}
	return out
}

// sidecarClaim is what a sidecar says of the post, when it says anything:
// the site it names, or the site of the post's address.
func sidecarClaim(s Sidecar) (claim, bool) {
	if s.PostURL == "" && s.Artist == "" && s.Site == "" && len(s.Names) == 0 {
		return claim{}, false
	}
	cl := claim{producer: c.ProducerSidecar, model: s.Format, SourceClaim: c.SourceClaim{PostURL: s.PostURL, Artist: s.Artist}}
	if site, ok := sites.Lookup(s.Site); ok {
		cl.Site = site.ID
	} else {
		cl.Site = sites.OnSite(s.PostURL)
	}
	if cl.Site != "" {
		cl.Confidence = weightSidecar
	}
	for _, n := range s.Names {
		cl.Names = append(cl.Names, withRole(n, cl.Site, cl.Confidence))
	}
	return cl, true
}

// settle is the site the claims agree on most, and its confidence.
func settle(claims []claim) (string, float64) {
	best, conf := "", 0.0
	for _, cl := range claims {
		if cl.Site == "" || cl.Site == best {
			continue
		}
		if s := siteConfidence(cl.Site, claims); s > conf {
			best, conf = cl.Site, s
		}
	}
	return best, conf
}

// siteConfidence combines the claims for one site.
func siteConfidence(site string, claims []claim) float64 {
	var weights []float64
	for _, cl := range claims {
		if cl.Site == site {
			weights = append(weights, cl.Confidence)
		}
	}
	return sites.Combine(weights...)
}

// sourceOf is the post of the site settled on, from the claims for it: the
// address a name or a sidecar gives, else the recorded page when it is on
// the site; the media address the origin recorded; the artist named.
func sourceOf(site string, claims []claim, o c.Origin) (c.Source, bool) {
	if site == "" {
		return c.Source{}, false
	}
	s := c.Source{Site: site}
	for _, cl := range claims {
		if cl.Site != site {
			continue
		}
		s.PostURL = cmp.Or(s.PostURL, cl.PostURL)
		s.MediaURL = cmp.Or(s.MediaURL, cl.MediaURL)
		s.Author = cmp.Or(s.Author, cl.Artist)
	}
	if s.PostURL == "" && sites.OnSite(o.ReferrerURL) == site {
		s.PostURL = o.ReferrerURL
	}
	return s, true
}

// evidence is the rows of a read: each claim, and each sidecar's tags, a
// bare one that is an artist the claims state guessed as that artist.
func evidence(in Input, claims []claim) []c.Evidence {
	out := []c.Evidence{}
	for _, cl := range claims {
		if !cl.kept {
			out = append(out, row(in.File, cl.producer, cl.model, c.EvidenceSource, cl.SourceClaim))
		}
	}
	artists := statedArtists(claims)
	for _, s := range in.Sidecars {
		if len(s.Tags) > 0 {
			tags := sameFileArtist(slices.Clone(s.Tags), artists)
			out = append(out, row(in.File, c.ProducerSidecar, s.Format, c.EvidenceRawTags, tags))
		}
	}
	return out
}

// row is one evidence row with its payload as JSON.
func row(file c.FileID, producer, model string, kind c.EvidenceKind, payload any) c.Evidence {
	b, err := json.Marshal(payload)
	if err != nil {
		b = []byte("null") // the payloads here hold nothing that cannot be marshalled
	}
	return c.Evidence{File: file, Producer: producer, Model: model, Kind: kind, Payload: b}
}
