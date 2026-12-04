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

// The starting values of ADR 0061 §2.
const (
	// Likeness is the image vectors' cosine at or above which two pictures
	// look like steps of one piece of work, to be fitted on the owner's
	// answers.
	Likeness = 0.80
	// Window is how far apart two pictures saved outside a batch may be.
	Window = 10 * time.Minute
	// neighbours is how many pictures after each, by the time saved, are
	// compared by likeness and time.
	neighbours = 30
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

// candidate is ADR 0061's rule: the post alone, the name with one more
// signal, or likeness with the time.
func (s signals) candidate() bool {
	return s.has(SignalPost) || (s.has(SignalName) && (s.has(SignalTime) || s.has(SignalLikeness))) ||
		(s.has(SignalLikeness) && s.has(SignalTime))
}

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

// Rules is the finder of ADR 0061 §2: the post, the name, the time and
// the likeness between two pictures, joined into chains.
type Rules struct{}

// RulesVersion is raised whenever what Rules finds changes.
const RulesVersion = 1

func (Rules) Name() string { return "rules" }

func (Rules) Version() int { return RulesVersion }

// Find finds the sequences among the pictures of one folder. not says
// whether the owner answered that two pictures are not steps of one
// piece of work; they are never put in one chain. A cancelled ctx stops
// it between two blocks of pictures.
func (Rules) Find(ctx context.Context, pics []Picture, not func(a, b c.FileID) bool) ([]Found, error) {
	items := read(pics)
	pairs := map[[2]int]signals{}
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

// pair works out the signals between two pictures once.
func pair(items []item, pairs map[[2]int]signals, i, j int) {
	key := [2]int{min(i, j), max(i, j)}
	if _, done := pairs[key]; done {
		return
	}
	a, b := items[i], items[j]
	var s signals
	if a.hasPage && b.hasPage && a.post == b.post && a.page != b.page {
		s |= bit(SignalPost)
	}
	if a.hasTok && b.hasTok && a.tok.Key == b.tok.Key && a.tok != b.tok {
		s |= bit(SignalName)
	}
	if sameTime(a, b) {
		s |= bit(SignalTime)
	}
	if alike(a, b) {
		s |= bit(SignalLikeness)
	}
	pairs[key] = s
}

// sameTime: in one batch, or saved within Window where neither is in one.
func sameTime(a, b item) bool {
	if a.Batch != 0 || b.Batch != 0 {
		return a.Batch == b.Batch
	}
	d := a.CreatedAt.Sub(b.CreatedAt)
	return d <= Window && d >= -Window
}

// alike: the vectors' cosine at or above Likeness, and not one picture
// twice (an exact duplicate is no step).
func alike(a, b item) bool {
	if a.norm == 0 || b.norm == 0 || len(a.Vec) != len(b.Vec) || (a.MD5 != "" && a.MD5 == b.MD5) {
		return false
	}
	var dot float64
	for k := range a.Vec {
		dot += float64(a.Vec[k]) * float64(b.Vec[k])
	}
	return dot/(a.norm*b.norm) >= Likeness
}

func norm(v []float32) float64 {
	var s float64
	for _, x := range v {
		s += float64(x) * float64(x)
	}
	return math.Sqrt(s)
}
