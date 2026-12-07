package sequences

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/sites"
)

// The values of ADR 0061 §2 that turn what two pictures hold into the
// features' values; the weights are Weights'.
const (
	// Likeness is the image vectors' cosine at which FeatureLikeness is
	// whole: the same composition, drawn further.
	Likeness = 0.9
	// likenessFrom is the cosine FeatureLikeness rises from, and
	// FeatureUnlike falls to.
	likenessFrom = 0.75
	// unlikeAt is the cosine at or below which FeatureUnlike is whole:
	// two pictures of other things.
	unlikeAt = 0.45
	// Copy is the cosine at or above which two pictures are one picture
	// saved twice (resized, compressed again), never two steps.
	Copy = 0.985
	// layoutFar is how many bits two perceptual hashes may differ in and
	// still say one layout: unrelated pictures differ in about 31.5 of 63,
	// 24 or fewer with a chance of about 1 in 100. At dupes.NearDistance
	// or fewer they are one picture.
	layoutFar = 24
	// paletteFar is the palettes' distance (palette.Distance) at which
	// FeaturePalette is 0.
	paletteFar = 150
	// maxGap is how far apart two numbered steps may be numbered and still
	// count as close: a step or two may be missing.
	maxGap = 3
	// Window is how far apart two pictures saved outside a batch may be
	// for FeatureTime.
	Window = 10 * time.Minute
	// neighbours is how many pictures after each, by the time saved, are
	// compared by the time.
	neighbours = 30
	// sameShape is how far apart two pictures' width to height may be and
	// still be one canvas: steps of one drawing share it.
	sameShape = 0.02
)

// Signal is one kind of reason two pictures are steps of one piece of
// work, as FoundBy lists them.
type Signal string

const (
	SignalPost     Signal = "post"
	SignalName     Signal = "name"
	SignalTime     Signal = "time"     // the batch or the time saved
	SignalLikeness Signal = "likeness" // the vectors, the layout or the palette
)

// signalOrder is the order FoundBy lists them in.
var signalOrder = []Signal{SignalPost, SignalName, SignalTime, SignalLikeness}

// Picture is one picture of a folder, as a finder reads it.
type Picture = c.SequencePicture

// Found is a chain of pictures found to be steps of one piece of work, in
// order.
type Found = c.FoundSequence

// item is a picture with what its name says.
type item struct {
	Picture
	tok     Token
	hasTok  bool
	generic bool // the stem is one a program or a camera gives
	post    string
	page    int
	hasPage bool
	norm    float64
}

// Rules is the finder of ADR 0061 §2: the clues between two pictures
// weighed by one table, the pairs it is sure of joined into chains.
type Rules struct {
	// Table is the weights; the zero value is Default.
	Table Weights
}

// RulesVersion is raised whenever what Rules reads changes; Version adds
// the table's hash.
const RulesVersion = 3

func (Rules) Name() string { return "rules" }

// Version is RulesVersion and the table's hash, so a new table looks at
// every folder again.
func (r Rules) Version() int { return RulesVersion*1_000_000 + int(r.weights().Hash()%1_000_000) }

// weights is the table in use.
func (r Rules) weights() Weights {
	if r.Table == (Weights{}) {
		return Default
	}
	return r.Table
}

// InUse is the table the rules weigh with.
func (r Rules) InUse() Weights { return r.weights() }

// Looser is the rules linking at the table's Candidate, as a look the
// owner asks for does ("Look for sequences here"); never the background.
func (r Rules) Looser() Rules {
	w := r.weights()
	w.Sure = w.Candidate
	return Rules{Table: w}
}

// Find finds the sequences among the pictures of one folder. not says
// whether the owner answered that two pictures are not steps of one
// piece of work; they are never put in one chain. A cancelled ctx stops
// it between two blocks of pictures.
func (r Rules) Find(ctx context.Context, pics []Picture, not func(a, b c.FileID) bool) ([]Found, error) {
	w := r.weights()
	items := read(pics)
	pairs := map[[2]int]evidence{}
	for _, group := range blocks(items) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		for x, i := range group {
			for _, j := range group[x+1:] {
				pair(items, pairs, i, j, w)
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return chains(items, pairs, not, w), nil
}

// read reads what each name says; a name with no step token beside one
// of its stem numbered in brackets is step 0.
func read(pics []Picture) []item {
	items := make([]item, len(pics))
	paren := map[string]bool{}
	for i, p := range pics {
		it := item{Picture: p}
		it.tok, it.hasTok = StepOf(p.Name)
		if it.hasTok && it.tok.Paren {
			paren[it.tok.Key] = true
		}
		if m := sites.Match(c.Origin{}, p.Name); m.PostURL != "" && m.Page != "" {
			if n, err := strconv.Atoi(m.Page); err == nil {
				it.post, it.page, it.hasPage = m.Site+" "+m.PostURL, n, true
			}
		}
		it.norm = norm(p.Vec)
		items[i] = it
	}
	for i := range items {
		if bare := bareStep(items[i].Name); !items[i].hasTok && paren[bare.Key] {
			items[i].tok, items[i].hasTok = bare, true
		}
		items[i].generic = items[i].hasTok && Generic(items[i].tok.Stem)
	}
	return items
}

// blocks are the groups of pictures worth comparing: of one post, of one
// stem, and each picture with those saved just after it. A group larger
// than a sequence is a folder of variants and is left out.
func blocks(items []item) [][]int {
	byPost, byStem := map[string][]int{}, map[string][]int{}
	for i, it := range items {
		if it.hasPage {
			byPost[it.post] = append(byPost[it.post], i)
		}
		if it.hasTok && !it.generic {
			byStem[it.tok.Key] = append(byStem[it.tok.Key], i)
		}
	}
	var out [][]int
	for _, m := range []map[string][]int{byPost, byStem} {
		for _, k := range slices.Sorted(maps.Keys(m)) {
			if g := m[k]; len(g) >= 2 && len(g) <= c.MaxSequenceSteps {
				out = append(out, g)
			}
		}
	}
	return append(out, timeBlocks(items)...)
}

// timeBlocks pairs each picture with the next ones saved after it.
func timeBlocks(items []item) [][]int {
	order := make([]int, len(items))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int {
		return cmp.Or(items[a].CreatedAt.Compare(items[b].CreatedAt), cmp.Compare(items[a].ID, items[b].ID))
	})
	var out [][]int
	for x, i := range order {
		end := min(len(order), x+1+neighbours)
		for _, j := range order[x+1 : end] {
			if timeOf(items[i], items[j]) > 0 || batchOf(items[i], items[j]) > 0 {
				out = append(out, []int{i, j})
			}
		}
	}
	return out
}

// pair works out the evidence between two pictures once.
func pair(items []item, pairs map[[2]int]evidence, i, j int, w Weights) {
	key := [2]int{min(i, j), max(i, j)}
	if _, done := pairs[key]; done {
		return
	}
	e := evidenceOf(items[i], items[j])
	if !e.never {
		e.p = w.Score(e.f)
	}
	pairs[key] = e
}

// signals is a set of signals.
type signals uint8

func (s signals) has(x Signal) bool { return s&bit(x) != 0 }

func bit(x Signal) signals { return 1 << slices.Index(signalOrder, x) }

// codes are the signals as FoundBy lists them.
func (s signals) codes() string {
	out := []string{}
	for _, x := range signalOrder {
		if s.has(x) {
			out = append(out, string(x))
		}
	}
	return strings.Join(out, ",")
}
