package vectors

import (
	"context"
	"sync"
)

// Each runs fn for 0 to n-1 across a few goroutines, each over a slice of
// its own; it stops early when ctx ends. fn writes only what belongs to
// its own number. The look-alike build and the faces' neighbours use it.
func Each(ctx context.Context, n int, fn func(i int)) error {
	parts := scanParts()
	size := max(1, (n+parts-1)/parts)
	var wg sync.WaitGroup
	for start := 0; start < n; start += size {
		end := min(start+size, n)
		wg.Go(func() {
			for i := start; i < end; i++ {
				if i%1024 == 0 && ctx.Err() != nil {
					return
				}
				fn(i)
			}
		})
	}
	wg.Wait()
	return ctx.Err()
}
