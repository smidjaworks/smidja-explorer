package memlib

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"time"

	c "reflib/internal/contracts"
)

// ---- the reading of sources (ADR 0043) ----

func (l *Library) SourcesUnread(_ context.Context, version string, ids []c.FileID) ([]c.FileID, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return filter(ids, func(id c.FileID) bool {
		r, ok := l.reads[id]
		return !ok || r.Version != version
	}), nil
}

func (l *Library) SaveSourceRead(_ context.Context, r c.SourceRead) (err error) {
	defer l.changes.Told(c.AreaSites, &err)
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.files[r.File] == nil {
		return c.ErrNoRow
	}
	if r.HasOrigin {
		l.origins[r.File] = r.Origin
	} else if !l.given.origins[r.File] {
		delete(l.origins, r.File)
	}
	l.replaceSourceEvidence(r)
	l.relinkSources(r)
	if l.reads == nil {
		l.reads = map[c.FileID]c.FileSite{}
	}
	l.reads[r.File] = c.FileSite{Site: r.Site, Confidence: r.Confidence, Version: r.Version, ReadAt: l.Clock()}
	l.markDue(false, r.File)
	return nil
}

// replaceSourceEvidence swaps the file's evidence of the producers a read
// writes for the read's. The caller holds mu.
func (l *Library) replaceSourceEvidence(r c.SourceRead) {
	l.evidence = filter(l.evidence, func(e c.Evidence) bool {
		return e.File != r.File || !slices.Contains(c.SourceProducers, e.Producer)
	})
	for _, e := range r.Evidence {
		e.File = r.File
		if e.CreatedAt.IsZero() {
			e.CreatedAt = l.Clock()
		}
		l.nextEv++
		e.ID = l.nextEv
		l.evidence = append(l.evidence, e)
	}
}

// givenLink is a file's link to a source.
type givenLink struct {
	file   c.FileID
	source c.SourceID
}

// givenSources are the links and the origins a file was given, by an import
// or a removed copy, and no read of its own found: a read leaves them, as
// sqlitelib's columns kept say.
type givenSources struct {
	links   map[givenLink]bool
	origins map[c.FileID]bool
}

func newGivenSources() givenSources {
	return givenSources{links: map[givenLink]bool{}, origins: map[c.FileID]bool{}}
}

// drop forgets those of a file.
func (g givenSources) drop(file c.FileID) {
	delete(g.origins, file)
	maps.DeleteFunc(g.links, func(k givenLink, _ bool) bool { return k.file == file })
}

// giveSources marks the sources and the origin of a removed copy as given
// to the file they are folded into. The caller holds mu.
func (l *Library) giveSources(removed c.FileID) {
	for _, s := range l.links[removed] {
		l.given.links[givenLink{removed, s}] = true
	}
	if _, ok := l.origins[removed]; ok {
		l.given.origins[removed] = true
	}
}

// relinkSources unlinks the sources an earlier read linked (never fetched),
// links the read's, and drops the earlier ones no file links any more. The
// caller holds mu.
func (l *Library) relinkSources(r c.SourceRead) {
	old := filter(l.links[r.File], func(id c.SourceID) bool {
		return l.sources[id].FetchedAt.IsZero() && !l.given.links[givenLink{r.File, id}]
	})
	l.links[r.File] = filter(l.links[r.File], func(id c.SourceID) bool { return !slices.Contains(old, id) })
	for _, s := range r.Sources {
		id := l.derivedSource(s)
		if !slices.Contains(l.links[r.File], id) {
			l.links[r.File] = append(l.links[r.File], id)
		}
	}
	for _, id := range old {
		if !l.linked(id) {
			delete(l.sources, id)
		}
	}
}

// derivedSource is the stored post with the addresses of s, or s stored
// as a new one; a post stored without an author, and never fetched, takes
// the one of s. The caller holds mu.
func (l *Library) derivedSource(s c.Source) c.SourceID {
	if s.PostURL != "" {
		for id, old := range l.sources {
			if old.PostURL == s.PostURL && old.MediaURL == s.MediaURL {
				if old.Author == "" && old.FetchedAt.IsZero() {
					old.Author = s.Author
					l.sources[id] = old
				}
				return id
			}
		}
	}
	l.nextSrc++
	s.ID, s.FetchedAt = l.nextSrc, time.Time{}
	l.sources[s.ID] = s
	return s.ID
}

// linked says whether any file links the source. The caller holds mu.
func (l *Library) linked(id c.SourceID) bool {
	for _, ids := range l.links {
		if slices.Contains(ids, id) {
			return true
		}
	}
	return false
}

func (l *Library) ResetSourceReads(_ context.Context, ids []c.FileID) (err error) {
	defer l.changes.Told(c.AreaSites, &err)
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, id := range ids {
		if r, ok := l.reads[id]; ok {
			r.Version = ""
			l.reads[id] = r
		}
	}
	return nil
}

func (l *Library) SiteOf(_ context.Context, file c.FileID) (c.FileSite, bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	r, ok := l.reads[file]
	return r, ok && l.files[file] != nil, nil
}

func (l *Library) SitesOf(_ context.Context, files []c.FileID) (map[c.FileID]c.FileSite, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make(map[c.FileID]c.FileSite, len(files))
	for _, f := range files {
		if r, ok := l.reads[f]; ok && l.files[f] != nil {
			out[f] = r
		}
	}
	return out, nil
}

func (l *Library) SiteCounts(_ context.Context, nsfw c.NsfwChoice) ([]c.SiteCount, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	counts := map[string]int{}
	for id, r := range l.reads {
		if l.countedAs(id, nsfw) {
			counts[r.Site]++
		}
	}
	out := make([]c.SiteCount, 0, len(counts))
	for site, n := range counts {
		out = append(out, c.SiteCount{Site: site, Files: n})
	}
	slices.SortFunc(out, func(a, b c.SiteCount) int { return cmp.Compare(a.Site, b.Site) })
	return out, nil
}
