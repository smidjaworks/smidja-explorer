package app

import (
	"slices"
	"testing"
)

func TestPageLimitTakesTheCallersDefaultAndMost(t *testing.T) {
	cases := []struct{ limit, def, most, want int }{
		{0, 20, 100, 20},
		{-3, 20, 100, 20},
		{50, 20, 100, 50},
		{300, 20, 100, 100},
		{300, reviewPage, reviewPageMax, 300}, // review's pages are not the duplicates'
		{900, reviewPage, reviewPageMax, reviewPageMax},
	}
	for _, tc := range cases {
		if got := pageLimit(tc.limit, tc.def, tc.most); got != tc.want {
			t.Errorf("pageLimit(%d, %d, %d) = %d, want %d", tc.limit, tc.def, tc.most, got, tc.want)
		}
	}
}

func TestPageOfIsTheItemsFromOffset(t *testing.T) {
	all := make([]int, 600)
	for i := range all {
		all[i] = i
	}
	if got := pageOf(all, 0, 500); len(got) != 500 {
		t.Errorf("a page of 500 has %d items", len(got))
	}
	if got := pageOf(all, 590, 20); !slices.Equal(got, all[590:]) {
		t.Errorf("the last page is %v", got)
	}
	if got := pageOf(all, -1, 2); !slices.Equal(got, []int{0, 1}) {
		t.Errorf("a negative offset gives %v", got)
	}
	if got := pageOf(all, 700, 20); len(got) != 0 {
		t.Errorf("past the end gives %v", got)
	}
	if got := pageOf(all, 0, 0); len(got) != 0 {
		t.Errorf("a limit of 0 gives %v", got)
	}
}
