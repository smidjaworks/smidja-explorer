package sequences

import (
	"cmp"
	"context"
	"slices"
	"strconv"
	"strings"

	c "reflib/internal/contracts"
)

// Joined is a sequence one or more finders found, with those finders in
// their order.
type Joined struct {
	c.FoundSequence
	With []c.FinderRef
}

// Result is what one finder found.
type Result struct {
	By    c.FinderRef
	Found []c.FoundSequence
}

// Refs are the finders' names and versions, in their order.
func Refs(finders []c.SequenceFinder) []c.FinderRef {
	out := make([]c.FinderRef, len(finders))
	for i, f := range finders {
		out[i] = c.RefOf(f)
	}
	return out
}

// FindAll runs each finder over the pictures, in their order, and joins
// what they found; the first error stops it.
func FindAll(ctx context.Context, finders []c.SequenceFinder, pics []Picture, not func(a, b c.FileID) bool) ([]Joined, error) {
	results := make([]Result, 0, len(finders))
	for _, f := range finders {
		found, err := f.Find(ctx, pics, not)
		if err != nil {
			return nil, err
		}
		results = append(results, Result{By: c.RefOf(f), Found: found})
	}
	return Join(results), nil
}

// Join joins what several finders found (ADR 0061 §2): the same set of
// pictures found by two is one sequence, named, ordered and given its
// roles by the first finder in the list that found it, its signals those
// of all, naming each finder, its confidence the highest of theirs; a
// set that shares a picture with one an earlier finder (or an earlier set
// of the same finder) found, but is not the same set, is left out. Listed
// by the first step's file.
func Join(results []Result) []Joined {
	var out []Joined
	taken := map[c.FileID]int{} // a picture's index in out
	for _, r := range results {
		for _, f := range r.Found {
			at, same := sameSet(out, taken, f.Steps)
			switch {
			case same:
				out[at].FoundBy = joinCodes(out[at].FoundBy, f.FoundBy)
				out[at].Confidence = max(out[at].Confidence, f.Confidence)
				if !slices.Contains(out[at].With, r.By) {
					out[at].With = append(out[at].With, r.By)
				}
			case at < 0:
				for _, st := range f.Steps {
					taken[st.File] = len(out)
				}
				out = append(out, Joined{FoundSequence: f, With: []c.FinderRef{r.By}})
			}
		}
	}
	slices.SortFunc(out, func(a, b Joined) int { return cmp.Compare(a.Steps[0].File, b.Steps[0].File) })
	return out
}

// sameSet is the index of the one joined sequence the steps meet, and
// whether its pictures are the steps'; at is -1 when they meet none, and
// -2 when they meet more than one.
func sameSet(out []Joined, taken map[c.FileID]int, steps []c.SequenceStep) (at int, same bool) {
	at = -1
	for _, st := range steps {
		i, ok := taken[st.File]
		switch {
		case !ok:
			continue
		case at == -1:
			at = i
		case at != i:
			return -2, false
		}
	}
	if at < 0 {
		return at, false
	}
	return at, SetKey(out[at].Steps) == SetKey(steps)
}

// joinCodes adds the codes of more to those of codes, each once, in the
// order first seen.
func joinCodes(codes, more string) string {
	out := strings.Split(codes, ",")
	for _, x := range strings.Split(more, ",") {
		if x != "" && !slices.Contains(out, x) {
			out = append(out, x)
		}
	}
	return strings.Join(slices.DeleteFunc(out, func(x string) bool { return x == "" }), ",")
}

// SetKey names a set of steps' files, whatever their order.
func SetKey(steps []c.SequenceStep) string {
	ids := make([]int64, len(steps))
	for i, s := range steps {
		ids[i] = int64(s.File)
	}
	slices.Sort(ids)
	var b strings.Builder
	for _, id := range ids {
		b.WriteString(strconv.FormatInt(id, 10))
		b.WriteByte(',')
	}
	return b.String()
}
