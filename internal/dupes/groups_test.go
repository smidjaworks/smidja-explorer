package dupes

import (
	"reflect"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// offered is what a group offers: its files, and its links by pair, those
// answered "keep all" apart.
type offered struct {
	Files      []c.FileID
	Exact      bool
	Open, Kept []c.DuplicatePair
}

func offeredOf(groups []Group) []offered {
	var out []offered
	for _, g := range groups {
		o := offered{Files: g.Files, Exact: g.Exact}
		for i, a := range g.Files {
			for _, b := range g.Files[i+1:] {
				switch {
				case g.Open(a, b):
					o.Open = append(o.Open, c.PairOf(a, b))
				case g.Paired(a, b):
					o.Kept = append(o.Kept, c.PairOf(a, b))
				}
			}
		}
		out = append(out, o)
	}
	return out
}

func TestGroupsJoinExactAndNearCopies(t *testing.T) {
	files := []c.FileHash{
		{ID: 1, Size: 10, MD5: "m1", PHash: 0xFFFF_0000_FFFF_0000},
		{ID: 2, Size: 10, MD5: "m1", PHash: 0xFFFF_0000_FFFF_0000},
		{ID: 3, Size: 11, MD5: "m1"},                               // another size: not a copy
		{ID: 4, Size: 50, MD5: "m4", PHash: 0x0F0F_0F0F_0F0F_0F0F}, // near 5
		{ID: 5, Size: 40, MD5: "m5", PHash: 0x0F0F_0F0F_0F0F_0F3F}, // two bits off
		{ID: 6, Size: 40, MD5: "m6", PHash: 0x0F0F_0F0F_0F0F_0FFF}, // four bits off 4, two off 5
		{ID: 7, Size: 40, MD5: "m7"},                               // no hash, no twin
		{ID: 8, Size: 40, MD5: "m8"},
		{ID: 9, Size: 40, MD5: "m9"},
	}
	want := []offered{
		{Files: []c.FileID{1, 2}, Exact: true, Open: []c.DuplicatePair{{A: 1, B: 2}}},
		{Files: []c.FileID{4, 5, 6}, Open: []c.DuplicatePair{{A: 4, B: 5}, {A: 4, B: 6}, {A: 5, B: 6}}},
	}
	if got := offeredOf(Groups(files, nil)); !reflect.DeepEqual(got, want) {
		t.Errorf("groups %+v, want %+v", got, want)
	}
}

// Thousands of copies of one file are one group whose links are not
// listed: 20,000 of them have 200 million.
func TestManyCopiesOfOneFileAreOneGroup(t *testing.T) {
	const n = 20000
	files := make([]c.FileHash, n)
	for i := range files {
		files[i] = c.FileHash{ID: c.FileID(i + 1), Size: 10, MD5: "m", PHash: 0xFFFF_0000_FFFF_0000}
	}
	var got []Group
	if spent := testing.AllocsPerRun(1, func() { got = Groups(files, nil) }); spent > n*10 {
		t.Errorf("%.0f allocations for %d copies", spent, n)
	}
	if len(got) != 1 || len(got[0].Files) != n || !got[0].Exact || !got[0].Open(1, n) || len(got[0].OpenWith(7)) != n-1 {
		t.Fatalf("%d groups", len(got))
	}
}

// A plain picture hashes to 0; plain pictures are not near one another.
func TestGroupsLeaveOutTheEmptyHash(t *testing.T) {
	files := []c.FileHash{{ID: 1, Size: 1, MD5: "a"}, {ID: 2, Size: 2, MD5: "b"}}
	if got := Groups(files, nil); len(got) != 0 {
		t.Errorf("groups %+v", got)
	}
}

// A pair answered "not the same" is no link; a pair answered "keep all"
// holds the group but asks nothing: a group whose links are all kept is not
// offered, and a file that joins it brings it back with the kept links.
func TestGroupsHeedAnsweredPairs(t *testing.T) {
	files := []c.FileHash{
		{ID: 1, Size: 10, MD5: "m1"}, {ID: 2, Size: 10, MD5: "m1"}, {ID: 3, Size: 10, MD5: "m1"},
	}
	answers := Answers{
		{A: 1, B: 2}: c.AnswerKeepAll, {A: 1, B: 3}: c.AnswerKeepAll, {A: 2, B: 3}: c.AnswerKeepAll,
	}
	if got := Groups(files, answers); len(got) != 0 {
		t.Errorf("all kept: %+v", got)
	}
	files = append(files, c.FileHash{ID: 4, Size: 10, MD5: "m1"})
	want := []offered{{Files: []c.FileID{1, 2, 3, 4}, Exact: true, Open: []c.DuplicatePair{{A: 1, B: 4}, {A: 2, B: 4}, {A: 3, B: 4}}, Kept: []c.DuplicatePair{{A: 1, B: 2}, {A: 1, B: 3}, {A: 2, B: 3}}}}
	got := Groups(files, answers)
	if o := offeredOf(got); !reflect.DeepEqual(o, want) {
		t.Fatalf("with a new copy: %+v, want %+v", o, want)
	}
	if with := got[0].OpenWith(4); !reflect.DeepEqual(with, []c.FileID{1, 2, 3}) || len(got[0].OpenWith(1)) != 1 {
		t.Errorf("4 is open with %v", with)
	}
	if !got[0].Open(4, 1) || got[0].Open(2, 1) || got[0].KeptCopy(1) || got[0].KeptCopy(4) {
		t.Errorf("open links of %+v", got[0])
	}
	for i := range files { // 4 only looks like the others
		files[i].PHash = 0xF0F0
	}
	files[3].MD5 = "m4"
	answers[c.PairOf(1, 4)], answers[c.PairOf(2, 4)], answers[c.PairOf(3, 4)] = c.AnswerNotSame, c.AnswerNotSame, c.AnswerNotSame
	answers[c.PairOf(2, 3)] = ""
	want = []offered{{Files: []c.FileID{1, 2, 3}, Exact: true, Open: []c.DuplicatePair{{A: 2, B: 3}}, Kept: []c.DuplicatePair{{A: 1, B: 2}, {A: 1, B: 3}}}}
	got = Groups(files, answers)
	if o := offeredOf(got); !reflect.DeepEqual(o, want) {
		t.Errorf("4 not the same, 2 and 3 open: %+v, want %+v", o, want)
	} else if !got[0].KeptCopy(1) || got[0].KeptCopy(2) {
		t.Errorf("1 is kept beside both, 2 is open with 3")
	}
}

// "Not the same" was said while two files only looked alike; once their
// bytes are the same they are duplicates by definition (ADR 0043), and only
// "keep all" closes them.
func TestTheSameBytesAreAPairWhateverWasAnswered(t *testing.T) {
	files := []c.FileHash{{ID: 1, Size: 10, MD5: "m1"}, {ID: 2, Size: 10, MD5: "m1"}}
	answers := Answers{c.PairOf(1, 2): c.AnswerNotSame}
	got := Groups(files, answers)
	if len(got) != 1 || !got[0].Exact || !got[0].Open(1, 2) || !got[0].Same(1, 2) {
		t.Fatalf("not the same: %+v", got)
	}
	answers[c.PairOf(1, 2)] = c.AnswerKeepAll
	if got := Groups(files, answers); len(got) != 0 {
		t.Errorf("all kept: %+v", got)
	}
}

func TestSuggestKeep(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	cases := []struct {
		name  string
		files []Choice
		want  c.FileID
		why   KeepReason
	}{
		{"the largest", []Choice{{ID: 1, Size: 10, Owned: true}, {ID: 2, Size: 20, Created: t0.Add(time.Hour)}}, 2, KeepLargest},
		{"then tags or a note", []Choice{{ID: 1, Size: 10, Created: t0}, {ID: 2, Size: 10, Owned: true, Created: t0.Add(time.Hour)}}, 2, KeepOwned},
		{"then the oldest", []Choice{{ID: 1, Size: 10, Created: t0.Add(time.Hour)}, {ID: 2, Size: 10, Created: t0}}, 2, KeepOldest},
		{"then the lowest ID", []Choice{{ID: 2, Size: 10, Created: t0}, {ID: 1, Size: 10, Created: t0}}, 1, KeepOldest},
		{"the largest of owned ones", []Choice{{ID: 1, Size: 30, Owned: true}, {ID: 2, Size: 20, Owned: true}}, 1, KeepLargest},
		{"none", nil, 0, ""},
	}
	for _, tc := range cases {
		if got, why := SuggestKeep(tc.files); got != tc.want || why != tc.why {
			t.Errorf("%s: %d for %q, want %d for %q", tc.name, got, why, tc.want, tc.why)
		}
	}
}

// In a chain of near copies, A like B and B like C, all three are one
// group, but A and C are no pair.
func TestAChainIsOneGroupWithoutTheFarPair(t *testing.T) {
	files := []c.FileHash{
		{ID: 1, Size: 10, MD5: "a", PHash: 0x0F0F_0F0F_0F0F_0F00},
		{ID: 2, Size: 10, MD5: "b", PHash: 0x0F0F_0F0F_0F0F_0F1F}, // 5 bits from 1
		{ID: 3, Size: 10, MD5: "c", PHash: 0x0F0F_0F0F_0F0F_0FFF}, // 3 from 2, 8 from 1
	}
	got := Groups(files, nil)
	if len(got) != 1 || !reflect.DeepEqual(got[0].Files, []c.FileID{1, 2, 3}) {
		t.Fatalf("groups %+v", got)
	}
	g := got[0]
	if !g.Paired(1, 2) || !g.Paired(3, 2) || g.Paired(1, 3) || g.Paired(3, 1) {
		t.Errorf("links %+v", offeredOf(got))
	}
	if found, ok := GroupOf(got, 3); !ok || !found.Has(1) {
		t.Errorf("the group of 3: %+v, %v", found, ok)
	}
	if _, ok := GroupOf(got, 4); ok {
		t.Errorf("4 is in no group")
	}
}
