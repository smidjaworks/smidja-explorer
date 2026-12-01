package main

import (
	"context"
	"time"

	c "reflib/internal/contracts"
)

// makeBatches puts runs of 3 to 40 files of a folder, oldest first, in a
// batch each; about one run in ten stays out of any batch.
func (s *seeder) makeBatches(ctx context.Context) error {
	var groups []c.BatchGroup
	for start := 0; start < len(s.files); {
		end := min(start+3+s.rng.IntN(38), len(s.files))
		for k := start + 1; k < end; k++ {
			if s.files[k].dir != s.files[start].dir {
				end = k
				break
			}
		}
		if s.rng.IntN(10) != 0 {
			groups = append(groups, batchOf(s.files[start:end]))
		}
		start = end
	}
	return s.lib.SaveBatches(ctx, nil, groups)
}

// batchOf is the batch of a run of files of one folder.
func batchOf(run []seedFile) c.BatchGroup {
	g := c.BatchGroup{
		Site: run[0].site, Dir: run[0].dir,
		StartedAt: time.Unix(0, run[0].at), EndedAt: time.Unix(0, run[len(run)-1].at),
	}
	for _, f := range run {
		g.Files = append(g.Files, f.id)
	}
	return g
}
