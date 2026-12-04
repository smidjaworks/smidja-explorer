package sequences

import (
	"cmp"
	"context"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/sites"
)

// The values of ADR 0061 §2.
const (
	// Likeness is the image vectors' cosine at or above which two pictures
	// look like steps of one drawing: the same composition, drawn further.
	// Pictures of one subject that are not one drawing are mostly below it.
	Likeness = 0.85
	// Copy is the cosine at or above which two pictures are one picture
	// saved twice (resized, compressed again), not two steps.
	Copy = 0.985
	// Window is how far apart two pictures saved outside a batch may be.
	Window = 10 * time.Minute
	// neighbours is how many pictures after each, by the time saved, are
	// compared by likeness and time.
	neighbours = 30
	// sameShape is how far apart two pictures' width to height may be and
	// still be one canvas: steps of one drawing share it.
	sameShape = 0.02
)

// The weight of each signal in a pair's confidence (pairScore).
const (
	weightPost     = 0.6
	weightName     = 0.5
	weightRole     = 0.85 // two role words of one stem: the names say they are steps
	weightLikeness = 0.55 // at Likeness, rising to weightLikeness+likenessRise just under Copy
	likenessRise   = 0.25
	weightTime     = 0.1
	// unknownShape is what a pair's confidence is worth when either
	// picture's size is not known yet.
	unknownShape = 0.9
)

// Signal is one reason two pictures are steps of one piece of work.
type Signal string

const (
	SignalPost     Signal = "post"
	SignalName     Signal = "name"
	SignalTime     Signal = "time"
	SignalLikeness Signal = "likeness"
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
	post    string
	page    int
	hasPage bool
	norm    float64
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

// evidence is what links two pictures: the signals, whether both names
// carry a different role word of one stem, the shape and the cosine.
type evidence struct {
	sig   signals
	role  bool
	shape shape
	cos   float64
}

// shape is whether two pictures share a canvas.
type shape uint8

const (
	shapeSame shape = iota
	shapeUnknown
	shapeOther
)

// strong is ADR 0061's rule for a pair the app is sure of: one canvas
// (or a size not known yet), and either both names saying a step of one
// stem by a role word, or the post or the name with the likeness of
// steps. The time is never enough, nor any one signal alone.
func (e evidence) strong() bool {
	if e.shape == shapeOther {
		return false
	}
	named := e.sig.has(SignalPost) || e.sig.has(SignalName)
	return e.role || (named && e.sig.has(SignalLikeness))
}

// score is the pair's confidence, 0 to 1: the signals' weights joined as
// independent chances (noisy-OR), the post and the name counted once as
// they read the same name.
func (e evidence) score() float64 {
	if !e.strong() {
		return 0
	}
	miss := 1 - e.naming()
	if e.sig.has(SignalLikeness) {
		rise := (e.cos - Likeness) / (Copy - Likeness)
		miss *= 1 - (weightLikeness + likenessRise*min(1, max(0, rise)))
	}
	if e.sig.has(SignalTime) {
		miss *= 1 - weightTime
	}
	out := 1 - miss
	if e.shape == shapeUnknown {
		out *= unknownShape
	}
	return out
}

// naming is the weight of what the names say.
func (e evidence) naming() float64 {
	switch {
	case e.role:
		return weightRole
	case e.sig.has(SignalPost):
		return weightPost
	case e.sig.has(SignalName):
		return weightName
	}
	return 0
}

// Rules is the finder of ADR 0061 §2: the post, the name, the time and
// the likeness between two pictures, joined into chains.
type Rules struct{}

// RulesVersion is raised whenever what Rules finds changes.
const RulesVersion = 2

func (Rules) Name() string { return "rules" }

func (Rules) Version() int { return RulesVersion }

// Find finds the sequences among the pictures of one folder. not says
// whether the owner answered that two pictures are not steps of one
// piece of work; they are never put in one chain. A cancelled ctx stops
// it between two blocks of pictures.
func (Rules) Find(ctx context.Context, pics []Picture, not func(a, b c.FileID) bool) ([]Found, error) {
	items := read(pics)
	pairs := map[[2]int]evidence{}
	for _, group := range blocks(items) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		for x, i := range group {
			for _, j := range group[x+1:] {
				pair(items, pairs, i, j)
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return chains(items, pairs, not), nil
}

// read reads what each name says.
func read(pics []Picture) []item {
	items := make([]item, len(pics))
	for i, p := range pics {
		it := item{Picture: p}
		it.tok, it.hasTok = StepOf(p.Name)
		if m := sites.Match(c.Origin{}, p.Name); m.PostURL != "" && m.Page != "" {
			if n, err := strconv.Atoi(m.Page); err == nil {
				it.post, it.page, it.hasPage = m.Site+" "+m.PostURL, n, true
			}
		}
		it.norm = norm(p.Vec)
		items[i] = it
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
		if it.hasTok {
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
			if sameTime(items[i], items[j]) {
				out = append(out, []int{i, j})
			}
		}
	}
	return out
}

// pair works out the evidence between two pictures once.
func pair(items []item, pairs map[[2]int]evidence, i, j int) {
	key := [2]int{min(i, j), max(i, j)}
	if _, done := pairs[key]; done {
		return
	}
	a, b := items[i], items[j]
	e := evidence{shape: shapeOf(a, b), cos: cosine(a, b)}
	e.sig, e.role = namesSay(a, b)
	if sameTime(a, b) {
		e.sig |= bit(SignalTime)
	}
	if e.cos >= Likeness && e.cos < Copy && (a.MD5 == "" || a.MD5 != b.MD5) {
		e.sig |= bit(SignalLikeness)
	}
	pairs[key] = e
}

// namesSay is what two pictures' names say: the same post, the same stem,
// and whether both carry a role word of another rank.
func namesSay(a, b item) (sig signals, role bool) {
	if a.hasPage && b.hasPage && a.post == b.post && a.page != b.page {
		sig |= bit(SignalPost)
	}
	if a.hasTok && b.hasTok && a.tok.Key == b.tok.Key && a.tok != b.tok {
		sig |= bit(SignalName)
		role = a.tok.Rank != 0 && b.tok.Rank != 0 && a.tok.Rank != b.tok.Rank
	}
	return sig, role
}

// shapeOf: whether two pictures share a canvas, by their width to height.
func shapeOf(a, b item) shape {
	if a.Width <= 0 || a.Height <= 0 || b.Width <= 0 || b.Height <= 0 {
		return shapeUnknown
	}
	ra, rb := float64(a.Width)/float64(a.Height), float64(b.Width)/float64(b.Height)
	if math.Abs(ra-rb) <= sameShape*max(ra, rb) {
		return shapeSame
	}
	return shapeOther
}

// sameTime: in one batch, or saved within Window where neither is in one.
func sameTime(a, b item) bool {
	if a.Batch != 0 || b.Batch != 0 {
		return a.Batch == b.Batch
	}
	d := a.CreatedAt.Sub(b.CreatedAt)
	return d <= Window && d >= -Window
}

// cosine is the cosine of the two pictures' vectors; 0 when either has
// none.
func cosine(a, b item) float64 {
	if a.norm == 0 || b.norm == 0 || len(a.Vec) != len(b.Vec) {
		return 0
	}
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
