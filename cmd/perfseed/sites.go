package main

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"sort"

	"reflib/internal/sites"

	c "reflib/internal/contracts"
)

// siteCount is how many site IDs the files are spread over.
const siteCount = 200

// unknownShare is the share of files whose site is not known.
const unknownShare = 0.08

// zipf picks an index from 0 to n-1, the first ones far more often.
type zipf struct{ cum []float64 }

func newZipf(n int, power float64) zipf {
	z := zipf{cum: make([]float64, n)}
	total := 0.0
	for i := range n {
		total += 1 / math.Pow(float64(i+1), power)
		z.cum[i] = total
	}
	for i := range z.cum {
		z.cum[i] /= total
	}
	return z
}

func (z zipf) pick(rng *rand.Rand) int {
	return min(sort.SearchFloat64s(z.cum, rng.Float64()), len(z.cum)-1)
}

// siteIDs are the built-in list's IDs, then made-up ones up to siteCount.
func siteIDs() []string {
	var out []string
	for _, s := range sites.All() {
		out = append(out, s.ID)
	}
	for i := len(out); i < siteCount; i++ {
		out = append(out, fmt.Sprintf("seedsite%03d", i))
	}
	return out
}

// readSites gives each file a site, or none, and the post it came in: a
// run of one to four files of a folder in a row shares a post.
func (s *seeder) readSites(ctx context.Context) error {
	ids := siteIDs()
	z := newZipf(len(ids), 1.1)
	post, left := 0, 0
	site := ""
	for i := range s.files {
		if left == 0 {
			post, left = post+1, 1+s.rng.IntN(4)
			site = ""
			if s.rng.Float64() >= unknownShare {
				site = ids[z.pick(s.rng)]
			}
		}
		left--
		s.files[i].site = site
		if err := s.lib.SaveSourceRead(ctx, sourceRead(s.files[i], post)); err != nil {
			return err
		}
	}
	return nil
}

// sourceRead is what the reading of sources would store for the file.
func sourceRead(f seedFile, post int) c.SourceRead {
	r := c.SourceRead{File: f.id, Version: "perfseed", Site: f.site}
	if f.site == "" {
		return r
	}
	r.Confidence = 0.9
	r.Sources = []c.Source{{
		Site:     f.site,
		PostURL:  fmt.Sprintf("https://%s.example/post/%d", f.site, post),
		MediaURL: fmt.Sprintf("https://%s.example/media/%d", f.site, f.id),
		Author:   fmt.Sprintf("artist %d", post%3000),
	}}
	return r
}
