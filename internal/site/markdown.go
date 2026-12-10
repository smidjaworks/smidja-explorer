package site

import (
	"bytes"
	"errors"
	"fmt"
	"html"
	"html/template"
	"strings"
	"unicode"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer"
	gmtext "github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
	"golang.org/x/text/unicode/norm"
)

// Picture is an image an article shows, as the page links it: its address and its size in pixels.
type Picture struct {
	Src           string
	Width, Height int
}

// Resolver turns what a Markdown file names into what the page links: another article by its file name
// (Article: the address, and whether it is written; an error when the outline does not have it), a picture
// by its path in the Markdown, and the download block.
type Resolver struct {
	Article  func(file string) (href string, written bool, err error)
	Picture  func(dest string) (Picture, error)
	Download func() template.HTML
	Nav      NavText
}

// Section is one h2 of a page: its anchor, its title and its words, for On this page and the search.
type Section struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

// Rendered is a Markdown file as a page's body.
type Rendered struct {
	Title    string
	HTML     template.HTML
	Sections []Section
	// Scripts are design/extensions-page's scripts its extension blocks need, in the order they run; none for a page
	// without them.
	Scripts []string
}

// Render turns a guide article or a site page into the body of an Article (board 166, D2): the first h1 is
// the Article's title and is left out; "> **Note**", "> **Tip**" and "> **Caution: …**" are Callouts; a
// picture alone in its paragraph a Figure; a keys block KeyHints, props a PropertyList, facts the Facts;
// <kbd> a key Badge; json a Snippet as written; the extension blocks (extblocks.go) the places the Extensions
// pages' scripts draw in. Anything else a guide does not use is an error, so a typo fails the build.
func Render(src []byte, r Resolver) (Rendered, error) {
	md := goldmark.New(
		goldmark.WithParserOptions(parser.WithAttribute()),
		goldmark.WithRendererOptions(renderer.WithNodeRenderers(util.Prioritized(&blocks{r: r}, 100))),
	)
	doc := md.Parser().Parse(gmtext.NewReader(src))
	t := &tidy{src: src, r: r}
	if err := t.run(doc); err != nil {
		return Rendered{}, err
	}
	var buf bytes.Buffer
	if err := md.Renderer().Render(&buf, src, doc); err != nil {
		return Rendered{}, err
	}
	return Rendered{
		Title:    t.title,
		HTML:     template.HTML(buf.String()), // goldmark escapes the text; raw HTML is refused but <kbd>
		Sections: sections(doc, src),
		Scripts:  scriptsFor(t.fences),
	}, nil
}

// tidy changes the parsed file into what the page draws, before it is rendered.
type tidy struct {
	src    []byte
	r      Resolver
	title  string
	ids    map[string]bool
	fences []string
}

func (t *tidy) run(doc ast.Node) error {
	t.ids = map[string]bool{}
	var nodes []ast.Node
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			nodes = append(nodes, n)
		}
		return ast.WalkContinue, nil
	})
	for _, n := range nodes {
		if err := t.node(n); err != nil {
			return err
		}
	}
	return nil
}

func (t *tidy) node(n ast.Node) error {
	switch v := n.(type) {
	case *ast.Heading:
		return t.heading(v)
	case *ast.Blockquote:
		return t.callout(v)
	case *ast.Link:
		return t.link(v)
	case *ast.Image:
		return t.picture(v)
	case *ast.RawHTML:
		return t.raw(v)
	case *ast.HTMLBlock:
		return errors.New("a block of HTML: write it in Markdown")
	case *ast.FencedCodeBlock:
		return t.fence(v)
	}
	return nil
}

func (t *tidy) heading(h *ast.Heading) error {
	words := plain(h, t.src)
	switch {
	case h.Level == 1 && t.title == "":
		t.title = words
		h.Parent().RemoveChild(h.Parent(), h)
		return nil
	case h.Level == 1:
		return fmt.Errorf("a second h1: %q", words)
	case h.Level != 2:
		return nil
	}
	id := ""
	if v, ok := h.AttributeString("id"); ok {
		id = string(asBytes(v))
	}
	if words == "Related" {
		h.RemoveChildren(h)
		h.AppendChild(h, ast.NewString([]byte(t.r.Nav.Related)))
		id = "related"
	}
	if id == "" {
		id = Slug(words)
	}
	if t.ids[id] {
		return fmt.Errorf("two sections named %q", id)
	}
	t.ids[id] = true
	h.SetAttributeString("id", []byte(id))
	return nil
}

func asBytes(v any) []byte {
	switch b := v.(type) {
	case []byte:
		return b
	case string:
		return []byte(b)
	}
	return nil
}

// callout reads "> **Note**", "> **Tip**" or "> **Caution: its title**" off the quote's first paragraph.
func (t *tidy) callout(q *ast.Blockquote) error {
	p, ok := q.FirstChild().(*ast.Paragraph)
	if !ok {
		return errors.New("a quote that is not a callout")
	}
	em, ok := p.FirstChild().(*ast.Emphasis)
	if !ok || em.Level != 2 {
		return errors.New("a quote that is not a callout: start it with **Note**, **Tip** or **Caution: …**")
	}
	kind, title, _ := strings.Cut(plain(em, t.src), ":")
	tone := map[string]string{"Note": toneNote, "Tip": toneTip, "Caution": toneCaution}[kind]
	if tone == "" {
		return fmt.Errorf("a callout of kind %q", kind)
	}
	p.RemoveChild(p, em)
	if first, ok := p.FirstChild().(*ast.Text); ok && len(bytes.TrimSpace(first.Segment.Value(t.src))) == 0 {
		p.RemoveChild(p, first)
	}
	if p.ChildCount() == 0 {
		q.RemoveChild(q, p)
	}
	q.SetAttributeString("tone", []byte(tone))
	q.SetAttributeString("title", []byte(capital(strings.TrimSpace(title))))
	return nil
}

func (t *tidy) link(l *ast.Link) error {
	dest := string(l.Destination)
	if strings.HasPrefix(dest, "https://") || strings.HasPrefix(dest, "#") {
		return nil
	}
	file, anchor, _ := strings.Cut(dest, "#")
	if !strings.HasSuffix(file, ".md") || strings.Contains(file, "/") {
		return fmt.Errorf("a link to %q: link an article by its file name", dest)
	}
	href, written, err := t.r.Article(strings.TrimSuffix(file, ".md"))
	if err != nil {
		return err
	}
	if !written {
		unwrap(l)
		return nil
	}
	if anchor != "" {
		href += "#" + anchor
	}
	l.Destination = []byte(href)
	return nil
}

// unwrap puts a link's words in its place: an article the outline has but nobody has written yet.
func unwrap(l *ast.Link) {
	parent := l.Parent()
	for c := l.FirstChild(); c != nil; {
		next := c.NextSibling()
		parent.InsertBefore(parent, l, c)
		c = next
	}
	parent.RemoveChild(parent, l)
}

func (t *tidy) picture(img *ast.Image) error {
	pic, err := t.r.Picture(string(img.Destination))
	if err != nil {
		return err
	}
	img.Destination = []byte(pic.Src)
	img.SetAttributeString("width", []byte(fmt.Sprint(pic.Width)))
	img.SetAttributeString("height", []byte(fmt.Sprint(pic.Height)))
	if p, ok := img.Parent().(*ast.Paragraph); ok && p.ChildCount() == 1 {
		p.SetAttributeString("figure", []byte("1"))
	}
	return nil
}

func (t *tidy) raw(r *ast.RawHTML) error {
	var b strings.Builder
	for i := 0; i < r.Segments.Len(); i++ {
		seg := r.Segments.At(i)
		b.Write(seg.Value(t.src))
	}
	if s := b.String(); s != "<kbd>" && s != "</kbd>" {
		return fmt.Errorf("HTML %q: only <kbd> is written in an article", s)
	}
	return nil
}

func (t *tidy) fence(f *ast.FencedCodeBlock) error {
	switch lang := string(f.Language(t.src)); lang {
	case "", "keys", "props", "facts", "json":
		return nil
	case download:
		if t.r.Download == nil {
			return errors.New("a download block outside the Download page")
		}
		return nil
	default:
		if _, ok := extensionFences[lang]; ok {
			t.fences = append(t.fences, lang)
			return nil
		}
		return fmt.Errorf("a block of %q", lang)
	}
}

// plain is the words of a node, without their marks.
func plain(n ast.Node, src []byte) string {
	var b strings.Builder
	_ = ast.Walk(n, func(c ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch v := c.(type) {
		case *ast.Text:
			b.Write(v.Segment.Value(src))
			if v.SoftLineBreak() || v.HardLineBreak() {
				b.WriteByte(' ')
			}
		case *ast.String:
			b.Write(v.Value)
		case *ast.CodeSpan:
			for g := v.FirstChild(); g != nil; g = g.NextSibling() {
				if tx, ok := g.(*ast.Text); ok {
					b.Write(tx.Segment.Value(src))
				}
			}
			return ast.WalkSkipChildren, nil
		}
		return ast.WalkContinue, nil
	})
	return strings.TrimSpace(b.String())
}

// Slug is a heading's anchor: its words in lower case without diacritics, joined by hyphens.
func Slug(words string) string {
	var b strings.Builder
	dash := false
	for _, r := range norm.NFD.String(strings.ToLower(words)) {
		switch {
		case unicode.Is(unicode.Mn, r):
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			b.WriteRune(r)
			dash = false
		default:
			dash = true
		}
	}
	return b.String()
}

// sections gathers the page's h2s and the words under each; the words before the first h2 are a section
// without an anchor.
func sections(doc ast.Node, src []byte) []Section {
	out := []Section{{}}
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		if h, ok := n.(*ast.Heading); ok && h.Level == 2 {
			id, _ := h.AttributeString("id")
			out = append(out, Section{ID: string(asBytes(id)), Title: plain(h, src)})
			continue
		}
		last := &out[len(out)-1]
		last.Text = strings.TrimSpace(last.Text + " " + blockWords(n, src))
	}
	return out
}

func blockWords(n ast.Node, src []byte) string {
	if f, ok := n.(*ast.FencedCodeBlock); ok {
		var b strings.Builder
		for i := 0; i < f.Lines().Len(); i++ {
			line := f.Lines().At(i)
			b.WriteString(strings.TrimSpace(string(line.Value(src))) + " ")
		}
		return b.String()
	}
	return plain(n, src)
}

func esc(s string) string { return html.EscapeString(s) }

// capital starts a callout's title with a capital, as a heading is written ("Caution: your answers…").
func capital(s string) string {
	for i, r := range s {
		return string(unicode.ToUpper(r)) + s[i+len(string(r)):]
	}
	return s
}
