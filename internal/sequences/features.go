package sequences

import (
	"math"
	"math/bits"
	"slices"

	"reflib/internal/dupes"
	"reflib/internal/palette"
)

// evidence is what the rules read of two pictures: the features, the
// hard rules' answer, the confidence, and the raw values a labelled pair
// records.
type evidence struct {
	f Features
	// never: one picture saved twice, or one generic stem and no post:
	// never a pair, whatever the weights.
	never bool
	p     float64 // the confidence; 0 when never
	Raw
}

// Raw are the values the features are made from, as a labelled pair
// records them; -1 where not known.
type Raw struct {
	Copy    bool    `json:"copy"`
	Generic bool    `json:"generic"`
	Cosine  float64 `json:"cosine"`  // -1 without both vectors
	Layout  int     `json:"layout"`  // the hashes' bits apart, -1 without both
	Palette int     `json:"palette"` // palette.Distance, -1 without both
	Gap     int     `json:"gap"`     // the step numbers apart, -1 when not both numbered steps of one stem
	TimeGap int64   `json:"timeGap"` // seconds between the times saved
}

// evidenceOf reads the features of two pictures.
func evidenceOf(a, b item) evidence {
	e := evidence{Raw: Raw{Cosine: -1, Layout: -1, Palette: -1, Gap: -1}}
	e.TimeGap = int64(math.Abs(a.CreatedAt.Sub(b.CreatedAt).Seconds()))
	e.naming(a, b)
	e.shape(a, b)
	e.image(a, b)
	e.Copy = copied(a, b, e.Raw)
	e.never = e.Copy || (e.Generic && e.f[FeaturePost] == 0)
	e.f[FeatureBytes] = bytesOf(a, b)
	e.f[FeatureBatch] = batchOf(a, b)
	e.f[FeatureTime] = timeOf(a, b)
	return e
}

// naming reads what the names say: the post, the stem, the numbers and
// the role words.
func (e *evidence) naming(a, b item) {
	if a.hasPage && b.hasPage && a.post == b.post && a.page != b.page {
		e.f[FeaturePost] = 1
	}
	stem := a.hasTok && b.hasTok && a.tok.Key == b.tok.Key && a.tok != b.tok
	e.Generic = stem && (a.generic || b.generic)
	if stem && !e.Generic {
		e.f[FeatureStem] = 1
		e.f[FeatureRole] = role(a.tok, b.tok)
		e.f[FeatureNumber], e.Gap = number(a.tok, b.tok)
	}
	if e.f[FeaturePost] == 0 && e.f[FeatureStem] == 0 {
		e.f[FeatureNoName] = 1
	}
}

// role is 1 when both names carry a role word of another rank.
func role(a, b Token) float64 {
	if a.Rank != 0 && b.Rank != 0 && a.Rank != b.Rank {
		return 1
	}
	return 0
}

// number is how close two numbered steps of one stem and rank are: 1 a
// step apart, 0.9 two, 0.8 three, else 0; and the gap, -1 when not both
// numbered.
func number(a, b Token) (float64, int) {
	if !a.HasNumber || !b.HasNumber || a.Rank != b.Rank {
		return 0, -1
	}
	gap := a.Number - b.Number
	if gap < 0 {
		gap = -gap
	}
	if gap == 0 || gap > maxGap {
		return 0, gap
	}
	return 1 - 0.1*float64(gap-1), gap
}

// shape reads whether two pictures share a canvas: the same size, the
// same width to height, or another; nothing when either is not known.
func (e *evidence) shape(a, b item) {
	if a.Width <= 0 || a.Height <= 0 || b.Width <= 0 || b.Height <= 0 {
		return
	}
	ra, rb := float64(a.Width)/float64(a.Height), float64(b.Width)/float64(b.Height)
	switch {
	case math.Abs(ra-rb) > sameShape*max(ra, rb):
		e.f[FeatureOtherShape] = 1
	case a.Width == b.Width && a.Height == b.Height:
		e.f[FeatureSameSize], e.f[FeatureSameShape] = 1, 1
	default:
		e.f[FeatureSameShape] = 1
	}
}

// image reads the image clues: the vectors, the layout and the palette,
// each when both pictures have it.
func (e *evidence) image(a, b item) {
	if a.norm > 0 && b.norm > 0 && len(a.Vec) == len(b.Vec) {
		e.Cosine = cosine(a, b)
		e.f[FeatureLikeness] = ramp(e.Cosine, likenessFrom, Likeness)
		e.f[FeatureUnlike] = ramp(e.Cosine, likenessFrom, unlikeAt)
	}
	if a.PHash != 0 && b.PHash != 0 {
		e.Layout = bits.OnesCount64(a.PHash ^ b.PHash)
		e.f[FeatureLayout] = ramp(float64(e.Layout), layoutFar, dupes.NearDistance)
	}
	if len(a.Palette.Swatches) > 0 && len(b.Palette.Swatches) > 0 {
		e.Palette = palette.Distance(a.Palette, b.Palette)
		e.f[FeaturePalette] = ramp(float64(e.Palette), paletteFar, 0)
	}
}

// ramp is 0 at from, 1 at to, and in a straight line between; from may be
// above to.
func ramp(x, from, to float64) float64 {
	return min(1, max(0, (x-from)/(to-from)))
}

// copied says whether two pictures are one saved twice: the same bytes,
// the vectors at Copy or the hashes within dupes.NearDistance.
func copied(a, b item, r Raw) bool {
	return (a.MD5 != "" && a.MD5 == b.MD5) || r.Cosine >= Copy || (r.Layout >= 0 && r.Layout <= dupes.NearDistance)
}

// bytesOf is the smaller file's size over the larger's.
func bytesOf(a, b item) float64 {
	if a.Bytes <= 0 || b.Bytes <= 0 {
		return 0
	}
	return float64(min(a.Bytes, b.Bytes)) / float64(max(a.Bytes, b.Bytes))
}

// batchOf is 1 when both are in one batch.
func batchOf(a, b item) float64 {
	if a.Batch != 0 && a.Batch == b.Batch {
		return 1
	}
	return 0
}

// timeOf is how close two pictures outside a batch were saved: 1 at once,
// 0 at Window or further.
func timeOf(a, b item) float64 {
	if a.Batch != 0 || b.Batch != 0 {
		return 0
	}
	d := math.Abs(a.CreatedAt.Sub(b.CreatedAt).Seconds())
	return ramp(d, Window.Seconds(), 0)
}

// signalAt is how strong a feature must be to name its kind of clue in
// FoundBy: a palette a little alike is no reason to name the likeness.
const signalAt = 0.5

// signals are the kinds of clue the pair has, as FoundBy lists them.
func (e evidence) signals() signals {
	var s signals
	on := func(fs ...Feature) bool {
		return slices.ContainsFunc(fs, func(f Feature) bool { return e.f[f] >= signalAt })
	}
	if on(FeaturePost) {
		s |= bit(SignalPost)
	}
	if on(FeatureStem) {
		s |= bit(SignalName)
	}
	if on(FeatureBatch, FeatureTime) {
		s |= bit(SignalTime)
	}
	if on(FeatureLikeness, FeatureLayout, FeaturePalette) {
		s |= bit(SignalLikeness)
	}
	return s
}

// cosine is the cosine of the two pictures' vectors.
func cosine(a, b item) float64 {
	var dot float64
	for k := range a.Vec {
		dot += float64(a.Vec[k]) * float64(b.Vec[k])
	}
	return dot / (a.norm * b.norm)
}

func norm(v []float32) float64 {
	var s float64
	for _, x := range v {
		s += float64(x) * float64(x)
	}
	return math.Sqrt(s)
}

// PairRecord is what the rules read of two pictures, as a labelled pair
// keeps it for a later fitting (ADR 0061 §3): the features in the order
// of FeatureNames, the raw values, and the confidence by the table.
type PairRecord struct {
	Version    int       `json:"version"` // RulesVersion: the order and meaning of the features
	Features   []float64 `json:"features"`
	Confidence float64   `json:"confidence"`
	Raw
}

// Explain is what the rules read of two pictures, as by themselves.
func (r Rules) Explain(a, b Picture) PairRecord {
	items := read([]Picture{a, b})
	e := evidenceOf(items[0], items[1])
	out := PairRecord{Version: RulesVersion, Features: e.f[:], Raw: e.Raw}
	if !e.never {
		out.Confidence = r.weights().Score(e.f)
	}
	return out
}
