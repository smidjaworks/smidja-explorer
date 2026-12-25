package conv

import (
	"slices"
	"strconv"
	"testing"
)

type id int64

func TestMapAndTheIDsNeverGiveNil(t *testing.T) {
	if Map([]int(nil), strconv.Itoa) == nil || Plain([]id(nil)) == nil || Typed[id](nil) == nil {
		t.Error("nil for an empty slice")
	}
	if got := Map([]int{1, 2}, strconv.Itoa); !slices.Equal(got, []string{"1", "2"}) {
		t.Errorf("Map: %v", got)
	}
	if got := Typed[id](Plain([]id{3, 4})); !slices.Equal(got, []id{3, 4}) {
		t.Errorf("Plain and Typed: %v", got)
	}
}

func TestPageOf(t *testing.T) {
	set := Set([]id{5, 1, 3, 9})
	set[7] = false
	if got := PageOf(set, 1, 2); !slices.Equal(got, []id{3, 5}) {
		t.Errorf("after 1, two: %v", got)
	}
	if got := PageOf(set, 0, -1); !slices.Equal(got, []id{1, 3, 5, 9}) {
		t.Errorf("all: %v", got)
	}
	if got := PageOf(set, 9, 5); got == nil || len(got) != 0 {
		t.Errorf("past the end: %v", got)
	}
}

func TestFirstAndWindowFollowTheRuleOfALimit(t *testing.T) {
	s := []int{1, 2, 3, 4}
	for _, tc := range []struct {
		offset, limit int
		want          []int
	}{
		{0, 2, []int{1, 2}},
		{0, 0, []int{}},
		{0, -1, []int{1, 2, 3, 4}},
		{0, 9, []int{1, 2, 3, 4}},
		{3, 5, []int{4}},
		{9, 1, []int{}},
		{-2, 1, []int{1}},
		{2, -5, []int{3, 4}},
	} {
		if got := Window(s, tc.offset, tc.limit); !slices.Equal(got, tc.want) {
			t.Errorf("Window(%d, %d) = %v, want %v", tc.offset, tc.limit, got, tc.want)
		}
	}
	if got := First(s, 0); len(got) != 0 {
		t.Errorf("First(0) = %v", got)
	}
}

func TestRunsAreTheNeighboursWithOneKey(t *testing.T) {
	var got [][]int
	Runs([]int{1, 1, 2, 3, 3, 3, 1}, func(v int) int { return v }, func(run []int) { got = append(got, run) })
	want := [][]int{{1, 1}, {2}, {3, 3, 3}, {1}}
	if !slices.EqualFunc(got, want, slices.Equal[[]int]) {
		t.Errorf("runs %v, want %v", got, want)
	}
	Runs([]int(nil), func(v int) int { return v }, func([]int) { t.Error("a run of nothing") })
}

// A queue gives its items back in the order added, however it is taken,
// and lets its array go once most of it was taken.
func TestAQueueKeepsItsOrder(t *testing.T) {
	var q Queue[int]
	if got := q.Take(3); len(got) != 0 || q.Len() != 0 {
		t.Errorf("an empty queue gave %v", got)
	}
	var want, got []int
	next := 0
	for round := range 50 {
		for range round % 7 {
			q.Push(next)
			want = append(want, next)
			next++
		}
		taken := q.Take(round % 5)
		got = append(got, taken...)
		if len(taken) > 0 {
			taken[0] = -1 // the caller's own: the queue is not changed
		}
	}
	got = append(got, q.Take(q.Len())...)
	if !slices.Equal(got, want) || q.Len() != 0 {
		t.Errorf("taken %v; want %v", got, want)
	}
	if got := q.Take(-1); len(got) != 0 {
		t.Errorf("a negative count took %v", got)
	}
}

// What was taken and put back comes again first, in its order.
func TestAQueueTakesItemsBack(t *testing.T) {
	var q Queue[int]
	q.Push(1, 2, 3, 4)
	taken := q.Take(2)
	q.Push(5)
	q.PutBack(taken...)
	if got := q.Take(q.Len()); !slices.Equal(got, []int{1, 2, 3, 4, 5}) {
		t.Errorf("after two were put back: %v", got)
	}
	q.PutBack(6)
	if got := q.Take(9); !slices.Equal(got, []int{6}) {
		t.Errorf("put back into an empty queue: %v", got)
	}
}

// What is left after most was taken is in an array of its own; before,
// it stays where it was.
func TestAQueueLetsItsArrayGo(t *testing.T) {
	var q Queue[int]
	q.Push(make([]int, 1000)...)
	q.Take(400)
	if q.Len() != 600 || cap(q.items) < 600 || q.taken != 400 {
		t.Errorf("after 400 of 1000: %d left in an array of %d, %d taken", q.Len(), cap(q.items), q.taken)
	}
	q.Take(200)
	if q.Len() != 400 || cap(q.items) != 400 || q.taken != 0 {
		t.Errorf("after 600 of 1000: %d left in an array of %d, %d taken; want a new array of 400", q.Len(), cap(q.items), q.taken)
	}
}

func TestDistinctKeepsTheFirstOfEach(t *testing.T) {
	if got := Distinct([]id{3, 1, 3, 2, 1}); !slices.Equal(got, []id{3, 1, 2}) {
		t.Errorf("Distinct: %v", got)
	}
	if Distinct([]string(nil)) == nil {
		t.Error("nil for an empty slice")
	}
}

func TestKeyedKeepsTheLaterOfAKey(t *testing.T) {
	type row struct {
		key  string
		seen int
	}
	got := Keyed([]row{{"a", 1}, {"b", 2}, {"a", 3}}, func(r row) string { return r.key })
	if len(got) != 2 || got["a"].seen != 3 || got["b"].seen != 2 {
		t.Errorf("Keyed: %v", got)
	}
	if empty := Keyed([]row(nil), func(r row) string { return r.key }); empty == nil || len(empty) != 0 {
		t.Errorf("Keyed of nothing: %v, want an empty map", empty)
	}
}
