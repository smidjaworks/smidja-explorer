package app

import (
	"context"

	"reflib/internal/api"
	c "reflib/internal/contracts"
	"reflib/internal/conv"
)

// Sources are the models "Found from" lists by name (board 60): a line
// per tagger the merge counts, and the image model's two rules.
func (s *ReviewService) Sources() api.ReviewSources {
	out := api.ReviewSources{Taggers: []string{}}
	if s.core.Models == nil {
		return out
	}
	reg := s.core.Models.Registry()
	for _, info := range reg.CountedModels() {
		if info.Producer == c.ProducerTagger {
			out.Taggers = append(out.Taggers, info.ID)
		}
	}
	if e, ok := reg.Embedder(c.KindImage); ok {
		out.Embedder = e.Info().ID
	}
	if d, ok := reg.Captioner(); ok && (d.Matcher != nil || d.Resolver != nil) {
		out.Describer = d.Info().ID
	}
	if r, ok := reg.FaceRecogniser(); ok {
		out.Recogniser = r.Info().ID
	}
	return out
}

// NameRead is what the description model in use read a new name as: the
// tag it read it as on the most of the name's files, the lowest ID on a
// tie, and on how many (board 92, Q4).
func (s *ReviewService) NameRead(key string) (api.NameRead, error) {
	ctx := context.Background()
	if s.core.Models == nil {
		return api.NameRead{}, nil
	}
	role, ok := s.core.Models.Registry().Captioner()
	if !ok || role.Resolver == nil {
		return api.NameRead{}, nil
	}
	out := api.NameRead{Model: role.Info().ID}
	entries, err := s.core.Lib.ReviewGroupFiles(ctx, c.ReviewUnresolved, key)
	if err == nil {
		entries, err = s.core.shownEntries(ctx, entries)
	}
	if err != nil {
		return out, storeError(err, errTagUnknown())
	}
	ev, err := s.core.Lib.EvidenceOf(ctx, c.ProducerResolver, conv.Map(entries, func(e c.ReviewEntry) c.FileID { return e.File }))
	if err != nil {
		return out, storeError(err, errFileUnknown())
	}
	counts := map[c.TagID]int{}
	for _, rows := range ev {
		if tag := readAs(resolvedOf(rows, out.Model), key); tag != 0 {
			counts[tag]++
		}
	}
	for tag, n := range counts {
		if n > out.Files || (n == out.Files && int64(tag) < out.Tag) {
			out.Tag, out.Files = int64(tag), n
		}
	}
	return out, nil
}

// readAs is the tag an answer read the key as, 0 for none or not asked.
func readAs(r c.Resolved, key string) c.TagID {
	for i, k := range r.Keys {
		if k == key {
			return r.Tags[i]
		}
	}
	return 0
}
