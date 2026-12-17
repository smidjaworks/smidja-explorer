package memlib

import (
	"context"
	"hash/fnv"
	"math"
	"slices"
	"strings"

	"reflib/internal/search"

	c "reflib/internal/contracts"
)

// The full-text index in memory (ADR 0045). Where SQLite marks a file due
// with triggers, this store finds the due files itself: it keeps, for each
// file settled, a fingerprint of the text it indexes (name, note, the
// confirmed tags with their names and aliases, the evidence the index
// reads, the sources) and of whether it is in the library; a file whose
// fingerprint changed since is due. So every write of indexed text marks the
// file, whatever method made it. Matching and ranking follow FTS5:
// whole words through search.Count, bm25 over the rows.

// indexedProducers are the producers whose evidence the index reads, as
// the triggers of sqlitelib list them, besides the owner's own
// descriptions (c.EvidenceOwnCaption).
var indexedProducers = []string{c.ProducerSidecar, c.ProducerMetadata, c.ProducerCaptioner}

// searchIndex is the index's rows and what each was written from.
type searchIndex struct {
	docs  map[c.FileID]c.SearchDoc
	saved map[c.FileID]int64 // the fingerprint a file's row (or its absence) was settled at
}

// init makes the maps on first use. The caller holds mu.
func (s *searchIndex) init() {
	if s.docs == nil {
		s.docs, s.saved = map[c.FileID]c.SearchDoc{}, map[c.FileID]int64{}
	}
}

func (l *Library) SearchDue(_ context.Context, limit int) ([]c.DueFile, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.search.init()
	prints := l.fingerprints()
	out := []c.DueFile{}
	for _, id := range l.searchFiles() {
		if len(out) == limit {
			break
		}
		if d, due := l.dueFile(id, prints[id]); due {
			out = append(out, d)
		}
	}
	return out, nil
}

// searchFiles is every file, by ID. The rows of files gone go with them,
// as SQLite's trigger deletes them.
func (l *Library) searchFiles() []c.FileID {
	for id := range l.search.docs {
		if l.files[id] == nil {
			delete(l.search.docs, id)
			delete(l.search.saved, id)
		}
	}
	ids := make([]c.FileID, 0, len(l.files))
	for id := range l.files {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

// dueFile says whether a file is due: in the library with a fingerprint
// other than the one its row was written at, or out of it with a row.
func (l *Library) dueFile(id c.FileID, print int64) (c.DueFile, bool) {
	in := l.inLibrary(id)
	saved, ok := l.search.saved[id]
	_, hasRow := l.search.docs[id]
	due := (in && (!ok || saved != print)) || (!in && hasRow)
	return c.DueFile{File: id, Mark: print, InLibrary: in}, due
}

func (l *Library) SaveSearch(_ context.Context, done []c.DueFile, docs []c.SearchDoc) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.search.init()
	written := map[c.FileID]bool{}
	for _, d := range docs {
		if l.files[d.File] != nil {
			l.search.docs[d.File] = d
			written[d.File] = true
		}
	}
	for _, d := range done {
		if !written[d.File] {
			delete(l.search.docs, d.File)
		}
		l.search.saved[d.File] = d.Mark // a file changed since keeps another fingerprint: still due
	}
	return nil
}

func (l *Library) ResetSearch(context.Context) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.search = searchIndex{}
	return nil
}

func (l *Library) SearchCoverage(context.Context) (c.SearchCoverage, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.search.init()
	prints := l.fingerprints()
	var out c.SearchCoverage
	for id := range l.files {
		if !l.counted(id) {
			continue
		}
		out.Files++
		if saved, ok := l.search.saved[id]; ok && saved == prints[id] {
			out.Indexed++
		}
	}
	return out, nil
}

// fingerprints hashes, for every file, what its row is made from.
func (l *Library) fingerprints() map[c.FileID]int64 {
	evidence := map[c.FileID][]c.Evidence{}
	for _, e := range l.evidence {
		if slices.Contains(indexedProducers, e.Producer) || (e.Producer == c.ProducerManual && e.Kind == c.EvidenceOwnCaption) {
			evidence[e.File] = append(evidence[e.File], e)
		}
	}
	aliases := map[c.TagID][]string{}
	for text, a := range l.aliases {
		aliases[a.Tag] = append(aliases[a.Tag], text)
	}
	out := make(map[c.FileID]int64, len(l.files))
	for id, f := range l.files {
		out[id] = l.fingerprint(f, evidence[id], aliases)
	}
	return out
}

// fingerprint hashes one file's indexed text.
func (l *Library) fingerprint(f *c.File, evidence []c.Evidence, aliases map[c.TagID][]string) int64 {
	h := fnv.New64a()
	write := func(parts ...string) {
		for _, p := range parts {
			_, _ = h.Write([]byte(p))
			_, _ = h.Write([]byte{0})
		}
	}
	write(f.Name, f.Note)
	if l.isLibrary(f.Dir) {
		write("library") // coming into the library again makes the file due again
	}
	for _, t := range l.confirmedTags(f.ID) {
		names := slices.Clone(aliases[t.ID])
		slices.Sort(names)
		write(append([]string{t.Name}, names...)...)
	}
	for _, e := range evidence {
		write(e.Producer, e.Model, string(e.Kind), string(e.Payload))
	}
	for _, sid := range l.links[f.ID] {
		s := l.sources[sid]
		write(append([]string{s.Caption, s.Author, s.AuthorHandle}, s.Hashtags...)...)
		for _, t := range s.SiteTags {
			write(t.Text)
		}
	}
	return int64(h.Sum64())
}

// confirmedTags is the tags confirmed on a file, by ID.
func (l *Library) confirmedTags(file c.FileID) []c.Tag {
	var out []c.Tag
	for id, a := range l.assigned[file] {
		if a.State == c.TagConfirmed {
			out = append(out, l.tags[id])
		}
	}
	slices.SortFunc(out, func(a, b c.Tag) int { return int(a.ID - b.ID) })
	return out
}

// ---- matching ----

// matchesWords says whether a file matches every word of a query: one not
// negated in its name, as any part of it, or in its row; a negated one in
// neither. With fold the names of its parts count as its own. The caller
// holds mu.
func (l *Library) matchesWords(f *c.File, words []c.SearchWord, fold bool) bool {
	for _, w := range words {
		if (l.hasWord(f, w) || fold && l.inPartName(f.ID, w.Text)) == w.Negated {
			return false
		}
	}
	return true
}

func (l *Library) hasWord(f *c.File, w c.SearchWord) bool {
	if strings.Contains(c.NameKey(f.Name), w.Text) {
		return true
	}
	doc, ok := l.search.docs[f.ID]
	return ok && search.Match(w) != "" && wordCount(doc, w) > 0
}

// columns is a row's text by column.
func columns(d c.SearchDoc) []string {
	return []string{d.Name, d.Note, d.Tags, d.Source, d.Meta, d.Sidecar, d.Caption}
}

// wordCount is how often a word occurs in a row, over all its columns.
func wordCount(d c.SearchDoc, w c.SearchWord) int {
	n := 0
	for _, col := range columns(d) {
		n += search.Count(col, w)
	}
	return n
}

// bm25 parameters, as FTS5 has them.
const (
	bm25K1 = 1.2
	bm25B  = 0.75
)

// rankScores is each row's bm25 score for the words not negated, as FTS5
// computes it, higher being better; a row that matches none has none.
// The caller holds mu.
func (l *Library) rankScores(words []c.SearchWord) map[c.FileID]float64 {
	var terms []c.SearchWord
	for _, w := range words {
		if !w.Negated && search.Match(w) != "" {
			terms = append(terms, w)
		}
	}
	lengths, avg := l.rowLengths()
	out := map[c.FileID]float64{}
	for _, w := range terms {
		counts := map[c.FileID]int{}
		for id, d := range l.search.docs {
			if n := wordCount(d, w); n > 0 {
				counts[id] = n
			}
		}
		idf := termIDF(len(l.search.docs), len(counts))
		for id, n := range counts {
			tf := float64(n)
			out[id] += idf * tf * (bm25K1 + 1) / (tf + bm25K1*(1-bm25B+bm25B*float64(lengths[id])/avg))
		}
	}
	return out
}

// termIDF is FTS5's inverse document frequency, never below a millionth.
func termIDF(rows, hits int) float64 {
	idf := math.Log((float64(rows) - float64(hits) + 0.5) / (float64(hits) + 0.5))
	return max(idf, 1e-6)
}

// rowLengths is how many words each row holds, and the mean.
func (l *Library) rowLengths() (map[c.FileID]int, float64) {
	out := make(map[c.FileID]int, len(l.search.docs))
	total := 0
	for id, d := range l.search.docs {
		for _, col := range columns(d) {
			out[id] += len(search.Tokens(col))
		}
		total += out[id]
	}
	if len(out) == 0 || total == 0 {
		return out, 1
	}
	return out, float64(total) / float64(len(out))
}
