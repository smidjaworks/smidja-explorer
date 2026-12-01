package dupes

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"testing"

	c "reflib/internal/contracts"
)

// finderFiles are clusters of exact and near copies among files alike with
// nothing: size families of exact copies, and pictures a few bits apart.
func finderFiles() []c.FileHash {
	rng := rand.New(rand.NewPCG(7, 11))
	var out []c.FileHash
	id := c.FileID(1)
	for cluster := range 30 {
		base := rng.Uint64() | 1
		for k := range 2 + cluster%4 {
			f := c.FileHash{ID: id, Size: int64(1000 + cluster), MD5: fmt.Sprintf("m%d", cluster)}
			if cluster%2 == 1 {
				f.MD5 = fmt.Sprintf("m%d-%d", cluster, k)
				f.PHash = base ^ (1 << (k * 2)) // two bits from the next copy at most
			}
			out = append(out, f)
			id++
		}
	}
	for range 200 {
		out = append(out, c.FileHash{ID: id, Size: int64(id), MD5: fmt.Sprintf("x%d", id), PHash: rng.Uint64() | 1})
		id++
	}
	return out
}

type answerMap map[c.DuplicatePair]c.DuplicateAnswer

func (m answerMap) of(p c.DuplicatePair) c.DuplicateAnswer { return m[p] }

// One answer groups again only the part it touched: every other group is
// as it was, and the whole equals the groups found from nothing.
func TestFinderRegroupsOnlyTheGroupAnswered(t *testing.T) {
	files := finderFiles()
	answers := answerMap{}
	var f Finder
	before := f.Groups(files, answers.of)
	if !reflect.DeepEqual(before, Groups(files, answers.of)) {
		t.Fatal("the first call differs from Groups")
	}
	if len(before) < 10 {
		t.Fatalf("only %d groups", len(before))
	}
	touched := before[3]
	answers[touched.Pairs[0]] = c.AnswerNotSame
	after := f.Groups(files, answers.of)
	if f.regrouped != 1 {
		t.Errorf("%d parts grouped again, want 1", f.regrouped)
	}
	if want := Groups(files, answers.of); !reflect.DeepEqual(after, want) {
		t.Errorf("after the answer %+v, want %+v", after, want)
	}
	for _, g := range before {
		if g.Has(touched.Files[0]) {
			continue
		}
		got, ok := GroupOf(after, g.Files[0])
		if !ok || !reflect.DeepEqual(got, g) {
			t.Errorf("group of %d changed: %+v, was %+v", g.Files[0], got, g)
		}
	}
}

// Answers, their removal and a changed hash all give what Groups gives.
func TestFinderEqualsGroupsThroughChanges(t *testing.T) {
	files := finderFiles()
	answers := answerMap{}
	var f Finder
	check := func(step string) {
		t.Helper()
		if got, want := f.Groups(files, answers.of), Groups(files, answers.of); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %+v, want %+v", step, got, want)
		}
	}
	check("start")
	groups := Groups(files, answers.of)
	for _, p := range groups[0].Pairs {
		answers[p] = c.AnswerKeepAll
	}
	check("all kept")
	answers[groups[1].Pairs[0]] = c.AnswerNotSame
	check("not the same")
	clear(answers)
	check("answers gone")
	if f.regrouped != 2 {
		t.Errorf("%d parts grouped again, want 2", f.regrouped)
	}
	files = append(files[:2:2], files[3:]...)
	check("a file gone")
	files = append(files, c.FileHash{ID: 9999, Size: files[0].Size, MD5: files[0].MD5})
	check("a copy came")
	check("nothing changed")
	if f.regrouped != 0 {
		t.Errorf("%d parts grouped again with nothing changed", f.regrouped)
	}
}
