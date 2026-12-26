package guidetab

import (
	"cmp"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/userguide"
)

// How a match counts toward an article's rank (board 141, D6): the title over the lead over a section's
// heading over the text.
const (
	rankTitle   = 100
	rankLead    = 10
	rankHeading = 5
	rankPhrase  = 50  // the words typed in their order, as a key "Ctrl+Z" is written
	rankKey     = 100 // the keys typed, a row of a keys block: the article that says what they do, the shorter the block the more
)

type hit struct {
	api.GuideHit
	rank int
}

// Search finds the articles of a language that hold every word typed, the best first.
func (g *Guide) Search(l, typed string) ([]api.GuideHit, error) {
	b, err := g.book(l)
	if err != nil {
		return nil, err
	}
	q := userguide.ParseQuery(typed)
	if q.Empty() {
		return []api.GuideHit{}, nil
	}
	var hits []hit
	for _, a := range b.articles {
		if h, ok := find(q, a); ok {
			hits = append(hits, h)
		}
	}
	slices.SortStableFunc(hits, func(a, b hit) int { return cmp.Compare(b.rank, a.rank) })
	out := make([]api.GuideHit, 0, len(hits))
	for _, h := range hits {
		out = append(out, h.GuideHit)
	}
	return out, nil
}

// find marks an article and ranks it; false when it lacks a word of the query.
func find(q userguide.Query, a api.GuideArticle) (hit, bool) {
	m := newMarker(q)
	marked, inTitle, inLead := m.article(a)
	if !m.all() {
		return hit{}, false
	}
	h := hit{GuideHit: api.GuideHit{ID: a.ID, Title: a.Title, Matches: marked.Matches}}
	inText := marked.Matches - inTitle - inLead
	h.rank = inTitle*rankTitle + inLead*rankLead + inText
	for _, text := range texts(a.Blocks, nil) {
		h.rank += q.Phrases(text) * rankPhrase
	}
	h.rank += keyRank(q, a.Blocks)
	best := 0
	for _, s := range a.Sections {
		h.rank += m.heads[s.ID] * (rankHeading - 1)
		if n := m.in[s.ID]; n > best {
			best, h.Section, h.SectionTitle = n, s.ID, s.Title
		}
	}
	return h, true
}

// Article is an article by its ID with the words typed marked.
func (g *Guide) Article(l, id, typed string) (api.GuideArticle, bool, error) {
	b, err := g.book(l)
	if err != nil {
		return api.GuideArticle{}, false, err
	}
	i, ok := b.byID[id]
	if !ok {
		return api.GuideArticle{}, false, nil
	}
	a, _, _ := newMarker(userguide.ParseQuery(typed)).article(b.articles[i])
	return a, true, nil
}

// Contents is the guide's chapters in a language.
func (g *Guide) Contents(l string) (api.GuideContents, error) {
	b, err := g.book(l)
	if err != nil {
		return api.GuideContents{Chapters: []api.GuideChapter{}}, err
	}
	return b.contents, nil
}

// texts are the words of each block that holds runs, its runs joined: where a phrase is looked for.
func texts(bs []api.GuideBlock, out []string) []string {
	for _, b := range bs {
		if len(b.Runs) > 0 {
			out = append(out, runsText(b.Runs))
		}
		out = texts(b.Blocks, out)
		for _, it := range b.Items {
			out = texts(it.Blocks, out)
		}
	}
	return out
}

// keyRank ranks an article by the rows of its keys blocks that are the keys typed.
func keyRank(q userguide.Query, bs []api.GuideBlock) int {
	rank := 0
	for _, b := range bs {
		if b.Kind != api.GuideKeys {
			continue
		}
		for _, r := range b.Rows {
			if q.Phrases(strings.Join(r.Keys, " ")) > 0 {
				rank += rankKey + rankKey/len(b.Rows)
			}
		}
	}
	return rank
}
