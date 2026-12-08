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
