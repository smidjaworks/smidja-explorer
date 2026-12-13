package guidetab

import (
	"fmt"
	"image"
	_ "image/png" // the guide's pictures are PNG
	"io/fs"
	"slices"
	"strings"
	"sync"

	"reflib/internal/api"
	"reflib/internal/userguide"
)

// Langs are the guide's languages; the first is the one for any other.
var Langs = []string{"en", "cs"}

// book is the guide in one language: its contents and its articles in the outline's order.
type book struct {
	contents api.GuideContents
	articles []api.GuideArticle
	byID     map[string]int
}

// Guide is the user guide built into the app: docs/guide's files, each language read at its first call.
type Guide struct {
	fsys  fs.FS
	once  map[string]*sync.Once
	books map[string]*book
	errs  map[string]error
}

// New reads the guide from fsys, which holds outline.md, en/, cs/ and img/ (docs/guide).
func New(fsys fs.FS) *Guide {
	g := &Guide{fsys: fsys, once: map[string]*sync.Once{}, books: map[string]*book{}, errs: map[string]error{}}
	for _, l := range Langs {
		g.once[l] = &sync.Once{}
	}
	return g
}

// lang is a language the guide has, English for any other.
func lang(l string) string {
	for _, have := range Langs {
		if l == have {
			return l
		}
	}
	return Langs[0]
}

// book is the guide in a language, read once.
func (g *Guide) book(l string) (*book, error) {
	l = lang(l)
	g.once[l].Do(func() { g.books[l], g.errs[l] = g.read(l) })
	return g.books[l], g.errs[l]
}

// Check reads every language and reports the first article that does not read: the test of the guide.
func (g *Guide) Check() error {
	for _, l := range Langs {
		if _, err := g.book(l); err != nil {
			return err
		}
	}
	return nil
}

// read reads every article written, in the outline's order, grouped by its chapters.
func (g *Guide) read(l string) (*book, error) {
	src, err := fs.ReadFile(g.fsys, "outline.md")
	if err != nil {
		return nil, err
	}
	o, err := userguide.ReadOutline(src)
	if err != nil {
		return nil, err
	}
	written := userguide.Written(g.fsys, o)
	b := &book{contents: api.GuideContents{Chapters: []api.GuideChapter{}}, byID: map[string]int{}}
	for _, c := range o.Chapters {
		ch := api.GuideChapter{Articles: []api.GuideEntry{}}
		for _, f := range c.Files {
			if !slices.Contains(written, f) {
				continue
			}
			a, err := g.article(l, f, o, written)
			if err != nil {
				return nil, err
			}
			ch.Title, b.contents.Version = a.Chapter, a.Version
			ch.Articles = append(ch.Articles, api.GuideEntry{ID: a.ID, Title: a.Title})
			b.byID[a.ID] = len(b.articles)
			b.articles = append(b.articles, a)
		}
		if len(ch.Articles) > 0 {
			b.contents.Chapters = append(b.contents.Chapters, ch)
		}
	}
	b.link()
	return b, nil
}

// link sets each article's Previous and Next, in the contents' order.
func (b *book) link() {
	for i := range b.articles {
		if i > 0 {
			b.articles[i].Prev = entry(b.articles[i-1])
		}
		if i+1 < len(b.articles) {
			b.articles[i].Next = entry(b.articles[i+1])
		}
	}
}

func entry(a api.GuideArticle) api.GuideEntry { return api.GuideEntry{ID: a.ID, Title: a.Title} }

// article reads one article of a language.
func (g *Guide) article(l, file string, o userguide.Outline, written []string) (api.GuideArticle, error) {
	a, err := userguide.ReadArticle(g.fsys, l, file)
	if err != nil {
		return api.GuideArticle{}, err
	}
	links := func(f string) (string, error) {
		switch {
		case slices.Contains(written, f):
			return "guide." + f, nil
		case o.Has(f):
			return "", nil
		}
		return "", fmt.Errorf("a link to %s.md, which the outline does not have", f)
	}
	blocks, err := parse(a.Body, a.Front.ID, links, g.picture(l))
	if err != nil {
		return api.GuideArticle{}, fmt.Errorf("%s/%s.md: %w", l, file, err)
	}
	return api.GuideArticle{
		ID: a.Front.ID, Chapter: a.Front.Chapter, Title: a.Front.Title, Lead: a.Front.Lead,
		Version: a.Front.Version, Minutes: a.Front.Minutes, Blocks: blocks, Sections: sections(blocks),
		TitleMarks: []api.GuideSpan{}, LeadMarks: []api.GuideSpan{},
	}, nil
}

// picture is an article's picture as the Guide tab loads it, with its size.
func (g *Guide) picture(l string) pictures {
	return func(dest string) (string, int, int, error) {
		name, err := userguide.PictureName(dest, l)
		if err != nil {
			return "", 0, 0, err
		}
		f, err := g.fsys.Open(name)
		if err != nil {
			return "", 0, 0, err
		}
		defer func() { _ = f.Close() }()
		cfg, _, err := image.DecodeConfig(f)
		if err != nil {
			return "", 0, 0, fmt.Errorf("%s: %w", name, err)
		}
		return api.RouteGuidePicture + name[len("img/"):], cfg.Width, cfg.Height, nil
	}
}

// sections are the article's h2s, for On this page.
func sections(blocks []api.GuideBlock) []api.GuideSection {
	out := []api.GuideSection{}
	for _, b := range blocks {
		if (b.Kind == api.GuideHeading && b.Level == 2) || b.Kind == api.GuideRelated {
			out = append(out, api.GuideSection{ID: b.ID, Title: runsText(b.Runs)})
		}
	}
	return out
}

func runsText(runs []api.GuideRun) string {
	var b strings.Builder
	for _, r := range runs {
		b.WriteString(r.Text)
	}
	return b.String()
}
