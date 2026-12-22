package productsite

import (
	"encoding/json"
	"html/template"
	"slices"
	"strings"

	"reflib/internal/userguide"
)

// Link is a link as a page draws it: its words, its address from that page, and whether it is the page itself.
type Link struct {
	Label   string
	Href    string
	Current bool
	Note    string
}

// writingExtensions is the guide's article for who builds an extension: the home page's Build your own and the
// footer lead to it (board 260).
const writingExtensions = "writing-extensions"

// FootCol is a column of the SiteFooter.
type FootCol struct {
	Title string
	Links []Link
}

// Page is what the layout draws around a page's own part: the header, the footer and the language switch.
type Page struct {
	Lang       string
	Path       string // from the language's root, "" or ending in "/"
	Title      string
	Desc       string
	Name       string
	T          *Text
	Root       string // the site's root from this page
	Home       string
	Links      []Link
	Download   string
	OtherHref  string
	OtherLabel string
	OtherLang  string
	Foot       []FootCol
	Script     template.JS
	Data       any
}

func (p *Page) file() string { return langRoot(p.Lang) + p.Path + "index.html" }

// href is the address of a page of this language (its path from the language's root) from this page.
func (p *Page) href(target string) string {
	return rel(langRoot(p.Lang)+p.Path, langRoot(p.Lang)+target)
}

// Asset is the address of a file at the site's root (assets, pictures) from this page.
func (p *Page) Asset(target string) string { return rel(langRoot(p.Lang)+p.Path, target) }

// Icon draws an icon of the design system.
func (p *Page) Icon(name string) template.HTML { return Icon(name, 16) }

// SmallIcon draws an icon of the design system at a chip's size.
func (p *Page) SmallIcon(name string) template.HTML { return Icon(name, 12) }

func (b *builder) newPage(lang, pagePath, title, current string) *Page {
	t := b.text[lang]
	p := &Page{Lang: lang, Path: pagePath, Name: b.cfg.Name, T: t, Desc: b.text[lang].Footer.About}
	p.Title = b.cfg.Name
	if title != "" {
		p.Title = title + " · " + b.cfg.Name
	}
	p.Root = rel(langRoot(lang)+pagePath, "")
	p.Home = p.href("")
	p.Download = p.href("download/")
	for _, l := range []struct{ key, label string }{
		{"screenshots", t.Nav.Screenshots}, {featuresKey, t.Nav.Features}, {"guide", t.Nav.Guide}, {download, t.Nav.Download}, {"privacy", t.Nav.Privacy},
	} {
		p.Links = append(p.Links, Link{Label: l.label, Href: p.href(l.key + "/"), Current: l.key == current})
	}
	other := Langs[0]
	if lang == Langs[0] {
		other = Langs[1]
	}
	p.OtherLang, p.OtherLabel = other, b.text[other].Nav.Language
	p.OtherHref = rel(langRoot(lang)+pagePath, langRoot(other)+pagePath)
	p.Foot = b.footer(p)
	p.Script = b.script(lang)
	return p
}

func (b *builder) footer(p *Page) []FootCol {
	t := p.T
	return []FootCol{
		{Title: t.Footer.Product, Links: []Link{
			{Label: t.Nav.Screenshots, Href: p.href("screenshots/")},
			{Label: t.Nav.Features, Href: p.href("features/")},
			{Label: t.Nav.Download, Href: p.href("download/")},
			{Label: t.Footer.ReleaseNotes, Href: p.href("download/") + "#release-notes"},
			{Label: t.Footer.Requirements, Href: p.href("download/") + "#requirements"},
		}},
		{Title: t.Footer.Guide, Links: b.footGuide(p)},
		{Title: t.Footer.Project, Links: []Link{
			{Label: t.Nav.Privacy, Href: p.href("privacy/")},
			{Label: t.Nav.Credits, Href: p.href("credits/")},
			{Label: t.Footer.Source, Href: b.cfg.Source},
			{Label: t.Footer.Extensions, Href: b.cfg.Extensions},
			{Label: p.OtherLabel, Href: p.OtherHref},
		}},
	}
}

// footGuide is the footer's Guide column: the contents, the first two articles, and the one on writing an
// extension, so an author finds it from every page (board 260).
func (b *builder) footGuide(p *Page) []Link {
	links := []Link{{Label: p.T.Nav.Contents, Href: p.href("guide/")}}
	files := append(slices.Clone(b.written[:min(2, len(b.written))]), writingExtensions)
	for _, f := range files {
		if a, err := userguide.ReadArticle(b.src.Guide, p.Lang, f); err == nil {
			links = append(links, Link{Label: a.Front.Title, Href: p.href("guide/" + f + "/")})
		}
	}
	return links
}

// script is what site.js reads of the page's language: the counted and the empty search, a picture's place.
func (b *builder) script(lang string) template.JS {
	t := b.text[lang]
	data, _ := json.Marshal(map[string]any{
		"matches": t.Guide.Matches, "nothing": t.Guide.Nothing, "of": t.Nav.Of,
		"pause": t.Nav.Pause, "play": t.Nav.Play, "playAgain": t.Nav.PlayAgain,
		"book": string(Icon("book", 16)),
	})
	// Inside a <script> element only "</" could end it early.
	return template.JS(strings.ReplaceAll(string(data), "</", `<\/`))
}
