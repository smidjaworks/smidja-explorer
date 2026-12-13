package guidetab

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	gmtext "github.com/yuin/goldmark/text"

	"reflib/internal/api"
	"reflib/internal/userguide"
)

// links says what an article's link to another names: its ID when it is written, "" when the outline has it but
// nobody has written it yet (its words are kept, without the link); an error when the outline does not have it.
type links func(file string) (id string, err error)

// pictures turns a picture's path in the Markdown into its address and size.
type pictures func(dest string) (src string, width, height int, err error)

// reader turns one article's Markdown body into blocks (board 140): the same subset the site draws
// (internal/site's Render), and an error on anything else, so a typo fails the test of every article.
type reader struct {
	src      []byte
	id       string
	links    links
	pictures pictures
	key      bool // inside <kbd></kbd>
	titled   bool // the h1 was seen
}

// parse reads an article's body into its blocks.
func parse(body []byte, id string, l links, p pictures) ([]api.GuideBlock, error) {
	md := goldmark.New(goldmark.WithParserOptions(parser.WithAttribute()))
	doc := md.Parser().Parse(gmtext.NewReader(body))
	r := &reader{src: body, id: id, links: l, pictures: p}
	return r.blocks(doc)
}

// blocks reads the block children of n.
func (r *reader) blocks(n ast.Node) ([]api.GuideBlock, error) {
	out := []api.GuideBlock{}
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		b, keep, err := r.block(c)
		if err != nil {
			return nil, err
		}
		if keep {
			out = append(out, b)
		}
	}
	return out, nil
}

func (r *reader) block(n ast.Node) (api.GuideBlock, bool, error) {
	switch v := n.(type) {
	case *ast.Paragraph:
		return r.paragraph(v)
	case *ast.TextBlock:
		b, err := r.runsBlock(api.GuideParagraph, v)
		return b, true, err
	case *ast.Heading:
		return r.heading(v)
	case *ast.List:
		b, err := r.list(v)
		return b, true, err
	case *ast.Blockquote:
		b, err := r.callout(v)
		return b, true, err
	case *ast.FencedCodeBlock:
		return r.fence(v), true, nil
	}
	return api.GuideBlock{}, false, fmt.Errorf("a %s: the guide does not use it", n.Kind())
}

// newBlock is a block of a kind with its lists empty, never nil: a nil slice would reach the UI as null.
func newBlock(kind string) api.GuideBlock {
	return api.GuideBlock{Kind: kind, Runs: []api.GuideRun{}, Items: []api.GuideItem{}, Blocks: []api.GuideBlock{}, Rows: []api.GuideRow{}}
}

// paragraph is a paragraph, or a Figure where it is a picture alone.
func (r *reader) paragraph(p *ast.Paragraph) (api.GuideBlock, bool, error) {
	if img, ok := p.FirstChild().(*ast.Image); ok && p.ChildCount() == 1 {
		src, w, h, err := r.pictures(string(img.Destination))
		if err != nil {
			return api.GuideBlock{}, false, err
		}
		b := newBlock(api.GuideFigure)
		b.Src, b.Width, b.Height, b.Text = src, w, h, userguide.Plain(img, r.src)
		return b, true, nil
	}
	b, err := r.runsBlock(api.GuideParagraph, p)
	return b, true, err
}

func (r *reader) runsBlock(kind string, n ast.Node) (api.GuideBlock, error) {
	b := newBlock(kind)
	runs, err := r.runs(n, api.GuideRun{})
	b.Runs = trimRuns(runs)
	return b, err
}

// heading leaves out the h1, which is the article's title; an h2 is a section with its anchor, Related named by
// the UI; an h3 is set as it is.
func (r *reader) heading(h *ast.Heading) (api.GuideBlock, bool, error) {
	words := userguide.Plain(h, r.src)
	switch {
	case h.Level == 1 && !r.titled:
		r.titled = true
		return api.GuideBlock{}, false, nil
	case h.Level == 2 && words == "Related":
		b := newBlock(api.GuideRelated)
		b.ID = "related"
		return b, true, nil
	case h.Level != 2 && h.Level != 3:
		return api.GuideBlock{}, false, fmt.Errorf("a heading of level %d: %q", h.Level, words)
	}
	b, err := r.runsBlock(api.GuideHeading, h)
	b.Level = h.Level
	if h.Level == 2 {
		b.ID = userguide.Slug(words)
		if v, ok := h.AttributeString("id"); ok {
			if id, ok := v.([]byte); ok {
				b.ID = string(id)
			}
		}
	}
	return b, true, err
}

func (r *reader) list(l *ast.List) (api.GuideBlock, error) {
	b := newBlock(api.GuideList)
	b.Ordered = l.IsOrdered()
	for c := l.FirstChild(); c != nil; c = c.NextSibling() {
		blocks, err := r.blocks(c)
		if err != nil {
			return b, err
		}
		b.Items = append(b.Items, api.GuideItem{Blocks: blocks})
	}
	return b, nil
}

// callout reads "> **Note**", "> **Tip**" or "> **Caution: its title**" off the quote's first paragraph.
func (r *reader) callout(q *ast.Blockquote) (api.GuideBlock, error) {
	b := newBlock(api.GuideCallout)
	p, ok := q.FirstChild().(*ast.Paragraph)
	if !ok {
		return b, errors.New("a quote that is not a callout")
	}
	em, ok := p.FirstChild().(*ast.Emphasis)
	if !ok || em.Level != 2 {
		return b, errors.New("a quote that is not a callout: start it with **Note**, **Tip** or **Caution: …**")
	}
	if b.Tone, b.Title = userguide.CalloutTone(userguide.Plain(em, r.src)); b.Tone == "" {
		return b, fmt.Errorf("a callout of kind %q", userguide.Plain(em, r.src))
	}
	p.RemoveChild(p, em)
	if first, ok := p.FirstChild().(*ast.Text); ok && len(bytes.TrimSpace(first.Segment.Value(r.src))) == 0 {
		p.RemoveChild(p, first)
	}
	if p.ChildCount() == 0 {
		q.RemoveChild(q, p)
	}
	var err error
	b.Blocks, err = r.blocks(q)
	return b, err
}

// fence is a keys block, props, facts, code to copy, or a part only the guide on the web draws.
func (r *reader) fence(f *ast.FencedCodeBlock) api.GuideBlock {
	lang := string(f.Language(r.src))
	var raw strings.Builder
	var lines []string
	for i := 0; i < f.Lines().Len(); i++ {
		line := f.Lines().At(i)
		raw.Write(line.Value(r.src))
		if s := strings.TrimSpace(string(line.Value(r.src))); s != "" {
			lines = append(lines, s)
		}
	}
	switch {
	case lang == "keys", lang == "props", lang == "facts":
		b := newBlock(lang)
		b.Rows = rows(lang, lines)
		return b
	case lang == "download" || strings.HasPrefix(lang, "extension-"):
		return newBlock(api.GuideWeb)
	}
	b := newBlock(api.GuideCode)
	b.Text = strings.TrimRight(raw.String(), "\n")
	return b
}
