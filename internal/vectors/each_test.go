package vectors

import (
	"context"
	"errors"
	"testing"
)

func TestEachRunsEveryNumberOnce(t *testing.T) {
	for _, n := range []int{0, 1, 7, 5000} {
		seen := make([]int, n)
		if err := Each(context.Background(), n, func(i int) { seen[i]++ }); err != nil {
			t.Fatal(err)
		}
		for i, k := range seen {
			if k != 1 {
				t.Fatalf("n=%d: number %d ran %d times", n, i, k)
			}
		}
	}
}

func TestEachStopsWhenTheContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := Each(ctx, 10, func(int) {}); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}
