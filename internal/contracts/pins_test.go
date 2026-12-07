package contracts_test

import (
	"slices"
	"testing"

	c "reflib/internal/contracts"
)

func TestReorderedMovesOneElement(t *testing.T) {
	ids := []int{1, 2, 3, 4}
	cases := []struct {
		name   string
		id, to int
		want   []int
	}{
		{"to the front", 3, 0, []int{3, 1, 2, 4}},
		{"to the end", 1, 3, []int{2, 3, 4, 1}},
		{"to its own place", 2, 1, []int{1, 2, 3, 4}},
		{"before the start is the start", 4, -5, []int{4, 1, 2, 3}},
		{"past the end is the end", 1, 99, []int{2, 3, 4, 1}},
		{"not among them", 9, 0, []int{1, 2, 3, 4}},
	}
	for _, tc := range cases {
		if got := c.Reordered(ids, tc.id, tc.to); !slices.Equal(got, tc.want) {
			t.Errorf("%s: Reordered = %v, want %v", tc.name, got, tc.want)
		}
	}
	if !slices.Equal(ids, []int{1, 2, 3, 4}) {
		t.Errorf("Reordered changed its ids: %v", ids)
	}
}

func TestReorderedBlockMovesTheBlockTogether(t *testing.T) {
	ids := []int{1, 2, 3, 4, 5}
	cases := []struct {
		name  string
		block []int
		to    int
		want  []int
	}{
		{"to the front, in the block's order", []int{4, 2}, 0, []int{4, 2, 1, 3, 5}},
		{"to a place of what is left", []int{1, 5}, 2, []int{2, 3, 1, 5, 4}},
		{"to the end", []int{1, 2}, 3, []int{3, 4, 5, 1, 2}},
		{"before the start is the start", []int{5}, -1, []int{5, 1, 2, 3, 4}},
		{"past the end is the end", []int{1}, 99, []int{2, 3, 4, 5, 1}},
		{"an element not among them is left out", []int{9, 3}, 0, []int{3, 1, 2, 4, 5}},
		{"an element twice moves once", []int{3, 3, 1}, 3, []int{2, 4, 5, 3, 1}},
		{"no block", nil, 2, []int{1, 2, 3, 4, 5}},
		{"only strangers", []int{8, 9}, 1, []int{1, 2, 3, 4, 5}},
		{"all of them", []int{5, 4, 3, 2, 1}, 2, []int{5, 4, 3, 2, 1}},
	}
	for _, tc := range cases {
		if got := c.ReorderedBlock(ids, tc.block, tc.to); !slices.Equal(got, tc.want) {
			t.Errorf("%s: ReorderedBlock = %v, want %v", tc.name, got, tc.want)
		}
	}
	if !slices.Equal(ids, []int{1, 2, 3, 4, 5}) {
		t.Errorf("ReorderedBlock changed its ids: %v", ids)
	}
	if got := c.ReorderedBlock(nil, []string{"a"}, 0); len(got) != 0 {
		t.Errorf("ReorderedBlock of none = %v", got)
	}
}
