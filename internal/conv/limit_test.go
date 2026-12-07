package conv

import (
	"slices"
	"testing"
)

func TestLimitTakesTheCallersDefaultAndMost(t *testing.T) {
	cases := []struct{ limit, def, most, want int }{
		{0, 20, 100, 20},
		{-3, 20, 100, 20},
		{50, 20, 100, 50},
		{300, 20, 100, 100},
		{300, 50, 500, 300},
		{900, 50, 500, 500},
	}
	for _, tc := range cases {
		if got := Limit(tc.limit, tc.def, tc.most); got != tc.want {
			t.Errorf("Limit(%d, %d, %d) = %d, want %d", tc.limit, tc.def, tc.most, got, tc.want)
		}
	}
}

func TestAWindowOfALimitIsTheItemsFromOffset(t *testing.T) {
	all := make([]int, 600)
	for i := range all {
		all[i] = i
	}
	if got := Window(all, 0, Limit(500, 20, 500)); len(got) != 500 {
		t.Errorf("a page of 500 has %d items", len(got))
	}
	if got := Window(all, 590, Limit(20, 20, 500)); !slices.Equal(got, all[590:]) {
		t.Errorf("the last page is %v", got)
	}
	if got := Window(all, -1, 2); !slices.Equal(got, []int{0, 1}) {
		t.Errorf("a negative offset gives %v", got)
	}
	if got := Window(all, 700, 20); len(got) != 0 {
		t.Errorf("past the end gives %v", got)
	}
}
