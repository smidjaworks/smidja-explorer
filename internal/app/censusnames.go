package app

import (
	"cmp"
	"context"
	"log"
	"math"
	"slices"

	"reflib/internal/merge"

	c "reflib/internal/contracts"
)

// The name census (ADR 0049 §11): per key, on how many files a source
// states it as each kind, from every producer that can state one, streamed
// a page of files at a time. A change of it marks for the merge the files
// of the aliases whose suspicion changed and of the new names whose
// guessed kind changed.

// runNames counts the stated kinds, stores them, and marks what changed.
func (s *Census) runNames(ctx context.Context, rules merge.Rules) error {
	kinds, err := s.statedKinds(ctx, rules)
	if err != nil {
		return err
	}
	byKey := namesByKey(kinds)
	tags, keys, err := s.namesChanging(ctx, byKey)
	if err != nil {
		return err
	}
	if err := s.lib.PutNameKinds(ctx, kinds); err != nil {
		return err
	}
	log.Printf("census: %d stated kinds of %d keys; %d aliases and %d new names to merge again", len(kinds), len(byKey), len(tags), len(keys))
	if len(tags) > 0 || len(keys) > 0 {
		if err := s.lib.MarkMergeDueFor(ctx, tags, keys); err != nil {
			return err
		}
	}
	if s.NamesCounted != nil {
		s.NamesCounted()
	}
	return nil
}

// statedKinds counts, for each key and kind the sources state, the files
// that state it, by key and kind.
func (s *Census) statedKinds(ctx context.Context, rules merge.Rules) ([]c.NameKind, error) {
	counts := map[c.NameKind]int{}
	err := s.walkStated(ctx, func(rows []c.Evidence) {
		for _, nk := range merge.StatedKinds(rows, rules) {
			counts[c.NameKind{Key: nk.Key, Kind: nk.Kind}]++
		}
	})
	if err != nil {
		return nil, err
	}
	kinds := make([]c.NameKind, 0, len(counts))
	for nk, n := range counts {
		nk.Files = n
		kinds = append(kinds, nk)
	}
	slices.SortFunc(kinds, func(a, b c.NameKind) int { return cmp.Or(cmp.Compare(a.Key, b.Key), cmp.Compare(a.Kind, b.Kind)) })
	return kinds, nil
}

// namesByKey groups the census's rows by key, each key's the most files
// first.
func namesByKey(kinds []c.NameKind) map[string][]c.NameKind {
	out := map[string][]c.NameKind{}
	for _, nk := range kinds {
		out[nk.Key] = append(out[nk.Key], nk)
	}
	for _, rows := range out {
		c.SortNameKinds(rows)
	}
	return out
}

// namesChanging compares a new census with the stored one: the tags of the
// aliases whose suspicion changes, and the keys whose guessed kind does.
func (s *Census) namesChanging(ctx context.Context, now map[string][]c.NameKind) ([]c.TagID, []string, error) {
	tags, err := s.suspicionChanging(ctx, now)
	if err != nil {
		return nil, nil, err
	}
	var guessed []string
	for key, rows := range now {
		if _, ok := merge.CensusKind(rows); ok {
			guessed = append(guessed, key)
		}
	}
	slices.Sort(guessed)
	before, err := s.lib.NameKinds(ctx, guessed)
	if err != nil {
		return nil, nil, err
	}
	keys := slices.DeleteFunc(guessed, func(key string) bool {
		a, _ := merge.CensusKind(now[key])
		b, _ := merge.CensusKind(before[key])
		return a == b
	})
	return tags, keys, nil
}

// suspicionChanging are the tags of the aliases put under suspicion or
// taken out of it by the new census, by ID, each once.
func (s *Census) suspicionChanging(ctx context.Context, now map[string][]c.NameKind) ([]c.TagID, error) {
	tags, err := s.lib.Tags(ctx, "")
	if err != nil {
		return nil, err
	}
	aliases, err := s.lib.Aliases(ctx)
	if err != nil {
		return nil, err
	}
	in, err := aliasCheckInput(ctx, s.lib, tags, aliases)
	if err != nil {
		return nil, err
	}
	before := merge.AliasChecks(in)
	in.Stated = now
	after := merge.AliasChecks(in)
	was := map[string]c.TagID{}
	for _, ch := range before {
		was[ch.Text] = ch.Tag
	}
	var out []c.TagID
	for _, ch := range after {
		if _, ok := was[ch.Text]; ok {
			delete(was, ch.Text)
		} else {
			out = append(out, ch.Tag)
		}
	}
	for _, tag := range was {
		out = append(out, tag)
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

// walkStated streams the evidence of every stating producer a page of
// files at a time and hands each file's rows, held between two pages.
func (s *Census) walkStated(ctx context.Context, each func([]c.Evidence)) error {
	after := c.FileID(0)
	for turn(ctx, s.Held) {
		rows, bound, err := s.statedPage(ctx, after)
		if err != nil || len(rows) == 0 {
			return err
		}
		for start := 0; start < len(rows); {
			end := start
			for end < len(rows) && rows[end].File == rows[start].File {
				end++
			}
			each(rows[start:end])
			start = end
		}
		after = bound
	}
	return ctx.Err()
}

// statedPage is the next page after a file: every stating producer's rows
// of the files up to the bound, the last file each producer's page covers
// whole, sorted by file. The bound is the last file read when no page was
// full.
func (s *Census) statedPage(ctx context.Context, after c.FileID) ([]c.Evidence, c.FileID, error) {
	var all []c.Evidence
	bound, last := c.FileID(math.MaxInt64), after
	for _, p := range statingProducers {
		rows, err := s.lib.EvidenceAfter(ctx, p, after, censusPage)
		if err != nil {
			return nil, 0, err
		}
		if len(rows) == 0 {
			continue
		}
		end := rows[len(rows)-1].File
		if pageFiles(rows) >= censusPage {
			bound = min(bound, end)
		}
		last = max(last, end)
		all = append(all, rows...)
	}
	if bound == math.MaxInt64 {
		bound = last
	}
	all = slices.DeleteFunc(all, func(e c.Evidence) bool { return e.File > bound })
	slices.SortStableFunc(all, func(a, b c.Evidence) int { return cmp.Compare(a.File, b.File) })
	return all, bound, nil
}

// pageFiles counts the files of rows sorted by file.
func pageFiles(rows []c.Evidence) int {
	n := 0
	for i, e := range rows {
		if i == 0 || e.File != rows[i-1].File {
			n++
		}
	}
	return n
}
