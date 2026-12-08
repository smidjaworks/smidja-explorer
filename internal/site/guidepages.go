package site

import (
	"encoding/json"
	"fmt"
	"strings"
)

// articleLink is how a page links an article of the guide by its file name: written, a link; in the outline but
// not written, its words alone; anything else, an error.
func (b *builder) articleLink(p *Page) func(file string) (string, bool, error) {
	return func(file string) (string, bool, error) {
		for _, f := range b.written {
			if f == file {
				return p.href("guide/" + file + "/"), true, nil
			}
		}
		if b.outline.Has(file) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("a link to %s.md, which the outline does not have", file)
	}
}

// guidePicture is an article's picture, "../img/<lang>/<file>", as the page links it.
func (b *builder) guidePicture(p *Page) func(dest string) (Picture, error) {
	return func(dest string) (Picture, error) {
		name := strings.TrimPrefix(dest, "../")
		if !strings.HasPrefix(name, "img/"+p.Lang+"/") || strings.Contains(strings.TrimPrefix(name, "img/"), "..") {
			return Picture{}, fmt.Errorf("a picture at %q: an article shows its own language's pictures, ../img/%s/", dest, p.Lang)
		}
		w, h, err := size(b.src.Guide, name)
		if err != nil {
			return Picture{}, err
		}
		return Picture{Src: p.Asset("guide/" + name), Width: w, Height: h}, nil
	}
}

// Entry is an article as the guide's contents, its rails and its search list it.
type Entry struct {
	File     string    `json:"-"`
	Title    string    `json:"title"`
	Lead     string    `json:"lead"`
	Href     string    `json:"href"`
	Minutes  string    `json:"-"`
	Sections []Section `json:"sections"`
	Current  bool      `json:"-"`
}

// ChapterEntry is a chapter with the articles written in it.
type ChapterEntry struct {
	Title    string
	Lead     string
	Count    int
	Open     bool
	Articles []Entry
}

// GuideHomeData is the guide's home (board 165).
type GuideHomeData struct {
	Lead     string
	Chapters []ChapterEntry
}

// ArticleData is an article's page (board 166).
type ArticleData struct {
	Chapter  string
	Article  Rendered
	Front    Front
	Meta     string
	Chapters []ChapterEntry
	Sections []Section
	Prev     *Entry
	Next     *Entry
	Contents string
	Search   string
}

// guide reads and renders every written article of a language, in the outline's order.
func (b *builder) guide(lang string) ([]Article, []Rendered, error) {
	var arts []Article
	var outs []Rendered
	for _, f := range b.written {
		a, err := ReadArticle(b.src.Guide, lang, f)
		if err != nil {
			return nil, nil, err
		}
		p := &Page{Lang: lang, Path: "guide/" + f + "/"}
		out, err := Render(a.Body, Resolver{Nav: b.text[lang].Nav, Article: b.articleLink(p), Picture: b.guidePicture(p)})
		if err != nil {
			return nil, nil, fmt.Errorf("%s/%s.md: %w", lang, f, err)
		}
		arts = append(arts, a)
		outs = append(outs, out)
	}
	return arts, outs, nil
}

// chapters groups the written articles by the outline's chapters, as page p links them.
func (b *builder) chapters(p *Page, arts []Article, outs []Rendered, current string) []ChapterEntry {
	var out []ChapterEntry
	for _, ct := range p.T.Chapters {
		c := ChapterEntry{Title: ct.Title, Lead: ct.Lead}
		for i, a := range arts {
			if b.outline.ChapterOf(a.File) != ct.Key {
				continue
			}
			e := b.entry(p, a, outs[i])
			e.Current = a.File == current
			c.Open = c.Open || e.Current
			c.Articles = append(c.Articles, e)
		}
		if c.Count = len(c.Articles); c.Count > 0 {
			out = append(out, c)
		}
	}
	return out
}

func (b *builder) entry(p *Page, a Article, out Rendered) Entry {
	return Entry{
		File: a.File, Title: a.Front.Title, Lead: a.Front.Lead, Href: p.href("guide/" + a.File + "/"),
		Minutes: plural(p.T.Nav.Minutes, p.Lang, a.Front.Minutes), Sections: out.Sections,
	}
}

func (b *builder) guideHome(lang string) error {
	arts, outs, err := b.guide(lang)
	if err != nil {
		return err
	}
	p := b.newPage(lang, "guide/", b.text[lang].Guide.Title, "guide")
	p.Data = GuideHomeData{Lead: b.sub(p.T.Guide.Lead), Chapters: b.chapters(p, arts, outs, "")}
	if err := b.write("guidehome", p); err != nil {
		return err
	}
	return b.searchIndex(p, arts, outs)
}

// searchIndex writes guide/search.json: each article's title, lead and sections, its address from the guide's home.
func (b *builder) searchIndex(p *Page, arts []Article, outs []Rendered) error {
	entries := make([]Entry, 0, len(arts))
	for i, a := range arts {
		e := b.entry(p, a, outs[i])
		e.Href = a.File + "/"
		entries = append(entries, e)
	}
	data, err := json.Marshal(entries)
	if err != nil {
		return err
	}
	b.out[langRoot(p.Lang)+"guide/search.json"] = data
	return nil
}

func (b *builder) articles(lang string) error {
	arts, outs, err := b.guide(lang)
	if err != nil {
		return err
	}
	for i, a := range arts {
		p := b.newPage(lang, "guide/"+a.File+"/", a.Front.Title, "guide")
		d := ArticleData{
			Chapter: chapterTitle(p.T, b.outline.ChapterOf(a.File)), Article: outs[i], Front: a.Front,
			Meta:     b.sub(p.T.Nav.ForVersion) + " · " + plural(p.T.Nav.Minutes, lang, a.Front.Minutes),
			Chapters: b.chapters(p, arts, outs, a.File), Contents: p.href("guide/"), Search: p.href("guide/"),
		}
		for _, s := range outs[i].Sections {
			if s.ID != "" {
				d.Sections = append(d.Sections, s)
			}
		}
		if i > 0 {
			e := b.entry(p, arts[i-1], outs[i-1])
			d.Prev = &e
		}
		if i+1 < len(arts) {
			e := b.entry(p, arts[i+1], outs[i+1])
			d.Next = &e
		}
		p.Data = d
		if err := b.write("article", p); err != nil {
			return err
		}
	}
	return nil
}

func chapterTitle(t *Text, key string) string {
	for _, c := range t.Chapters {
		if c.Key == key {
			return c.Title
		}
	}
	return key
}

// plural picks a counted sentence's form by the language's rules (the forms of Intl.PluralRules for whole
// numbers: Czech one, few for 2 to 4, other; English one, other).
func plural(p Plural, lang string, n int) string {
	form := p.Other
	switch {
	case n == 1:
		form = p.One
	case lang == "cs" && n >= 2 && n <= 4 && p.Few != "":
		form = p.Few
	}
	return strings.ReplaceAll(form, "{n}", fmt.Sprint(n))
}
