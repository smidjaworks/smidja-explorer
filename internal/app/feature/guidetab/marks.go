package guidetab

import (
	"reflib/internal/api"
	"reflib/internal/userguide"
)

// marker marks a query's words in a copy of an article and counts them: in all, by section, and which of the
// query's words it found.
type marker struct {
	q       userguide.Query
	found   []bool
	total   int
	section string         // the h2 the blocks marked now are under; "" before the first
	in      map[string]int // the marks under each h2
	heads   map[string]int // the marks in each h2's own title
}

func newMarker(q userguide.Query) *marker {
	return &marker{q: q, found: make([]bool, q.Words()), in: map[string]int{}, heads: map[string]int{}}
}

// all reports whether every word of the query was found.
func (m *marker) all() bool {
	for _, f := range m.found {
		if !f {
			return false
		}
	}
	return len(m.found) > 0
}

// spans marks one text.
func (m *marker) spans(text string) []api.GuideSpan {
	out := []api.GuideSpan{}
	for _, s := range m.q.Spans(text) {
		for _, w := range s.Words {
			m.found[w] = true
		}
		out = append(out, api.GuideSpan{Start: s.Start, End: s.End})
	}
	m.total += len(out)
	return out
}

// article is a copy of a with the query's words marked; title and lead counted apart from the text's sections.
func (m *marker) article(a api.GuideArticle) (api.GuideArticle, int, int) {
	a.TitleMarks = m.spans(a.Title)
	inTitle := len(a.TitleMarks)
	a.LeadMarks = m.spans(a.Lead)
	inLead := len(a.LeadMarks)
	a.Blocks = m.blocks(a.Blocks, true)
	a.Matches = m.total
	return a, inTitle, inLead
}

func (m *marker) blocks(bs []api.GuideBlock, top bool) []api.GuideBlock {
	out := make([]api.GuideBlock, len(bs))
	for i, b := range bs {
		if top && (b.Kind == api.GuideHeading && b.Level == 2 || b.Kind == api.GuideRelated) {
			m.section = b.ID
		}
		before := m.total
		b.Runs = m.runs(b.Runs)
		if top && b.Kind == api.GuideHeading && b.Level == 2 {
			m.heads[b.ID] += m.total - before
		}
		b.Blocks = m.blocks(b.Blocks, false)
		items := make([]api.GuideItem, len(b.Items))
		for j, it := range b.Items {
			items[j] = api.GuideItem{Blocks: m.blocks(it.Blocks, false)}
		}
		b.Items = items
		m.in[m.section] += m.total - before
		out[i] = b
	}
	return out
}

func (m *marker) runs(rs []api.GuideRun) []api.GuideRun {
	out := make([]api.GuideRun, len(rs))
	for i, r := range rs {
		r.Marks = m.spans(r.Text)
		out[i] = r
	}
	return out
}
