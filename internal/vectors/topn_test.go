package vectors

import (
	"cmp"
	"math/rand"
	"slices"
	"testing"
)

func TestTopNKeepsTheBestInOrder(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for _, n := range []int{0, 1, 3, 10, 100} {
		all := rng.Perm(50)
		top := NewTopN(n, cmp.Compare[int])
		for _, x := range all {
			top.Push(x)
		}
		got := top.Sorted()
		slices.Sort(all)
		want := all[:min(n, len(all))]
		if !slices.Equal(got, want) || got == nil {
			t.Errorf("n %d: %v, want %v", n, got, want)
		}
		if len(top.Sorted()) != 0 {
			t.Errorf("n %d: not empty after Sorted", n)
		}
	}
}

func TestTopNKeeps(t *testing.T) {
	top := NewTopN(2, cmp.Compare[int])
	top.Push(5)
	top.Push(3)
	if top.Keeps(7) || !top.Keeps(4) {
		t.Error("Keeps should compare with the worst kept")
	}
}
