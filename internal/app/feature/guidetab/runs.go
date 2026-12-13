package guidetab

import (
	"fmt"
	"strings"

	"github.com/yuin/goldmark/ast"

	"reflib/internal/api"
	"reflib/internal/userguide"
)

// runs reads the inline children of n, each set as style and what it adds: bold, italic, code, a key, a link.
func (r *reader) runs(n ast.Node, style api.GuideRun) ([]api.GuideRun, error) {
	var out []api.GuideRun
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		more, err := r.inline(c, style)
		if err != nil {
			return nil, err
		}
		for _, m := range more {
			out = appendRun(out, m)
		}
	}
	return out, nil
}

func (r *reader) inline(n ast.Node, style api.GuideRun) ([]api.GuideRun, error) {
	style.Key = style.Key || r.key
	switch v := n.(type) {
	case *ast.Text:
		text := string(v.Segment.Value(r.src))
		if v.SoftLineBreak() || v.HardLineBreak() {
			text += " "
		}
		return []api.GuideRun{withText(style, text)}, nil
	case *ast.String:
		return []api.GuideRun{withText(style, string(v.Value))}, nil
	case *ast.Emphasis:
		style.Strong = style.Strong || v.Level == 2
		style.Em = style.Em || v.Level == 1
		return r.runs(v, style)
	case *ast.CodeSpan:
		style.Code = true
		return []api.GuideRun{withText(style, userguide.Plain(v, r.src))}, nil
	case *ast.Link:
		return r.link(v, style)
	case *ast.AutoLink:
		style.Href = string(v.URL(r.src))
		return []api.GuideRun{withText(style, style.Href)}, nil
	case *ast.RawHTML:
		return nil, r.raw(v)
	}
	return nil, fmt.Errorf("a %s in a paragraph: the guide does not use it", n.Kind())
}

// raw is <kbd> and </kbd>, a key Badge's ends; any other HTML is refused.
func (r *reader) raw(h *ast.RawHTML) error {
	seg := h.Segments.At(0)
	switch tag := string(seg.Value(r.src)); tag {
	case "<kbd>":
		r.key = true
	case "</kbd>":
		r.key = false
	default:
		return fmt.Errorf("HTML %q: write it in Markdown", tag)
	}
	return nil
}

// link is a link to the web, to a section of this article, or to another by its file name.
func (r *reader) link(l *ast.Link, style api.GuideRun) ([]api.GuideRun, error) {
	dest := string(l.Destination)
	file, anchor, external, err := userguide.LinkTo(dest)
	switch {
	case err != nil:
		return nil, err
	case external && strings.HasPrefix(dest, "#"):
		style.Article, style.Section = r.id, strings.TrimPrefix(dest, "#")
	case external:
		style.Href = dest
	default:
		id, err := r.links(file)
		if err != nil {
			return nil, err
		}
		style.Article, style.Section = id, anchor
		if id == "" {
			style.Section = ""
		}
	}
	return r.runs(l, style)
}

func withText(style api.GuideRun, text string) api.GuideRun {
	style.Text = text
	style.Marks = []api.GuideSpan{}
	return style
}

// appendRun adds a run, joined to the last where both are set alike.
func appendRun(runs []api.GuideRun, next api.GuideRun) []api.GuideRun {
	if n := len(runs); n > 0 && alike(runs[n-1], next) {
		runs[n-1].Text += next.Text
		return runs
	}
	return append(runs, next)
}

func alike(a, b api.GuideRun) bool {
	return a.Strong == b.Strong && a.Em == b.Em && a.Code == b.Code && a.Key == b.Key &&
		a.Article == b.Article && a.Section == b.Section && a.Href == b.Href
}

// trimRuns takes the spaces off a paragraph's ends, and drops a run left empty.
func trimRuns(runs []api.GuideRun) []api.GuideRun {
	if len(runs) == 0 {
		return []api.GuideRun{}
	}
	runs[0].Text = strings.TrimLeft(runs[0].Text, " ")
	last := len(runs) - 1
	runs[last].Text = strings.TrimRight(runs[last].Text, " ")
	out := runs[:0]
	for _, run := range runs {
		if run.Text != "" {
			out = append(out, run)
		}
	}
	return out
}

// rows reads a keys block ("Ctrl Z: Undo"), props ("Label: value", a value in backticks set in mono) or facts
// ("label | value | note") a line each.
func rows(kind string, lines []string) []api.GuideRow {
	out := make([]api.GuideRow, 0, len(lines))
	for _, line := range lines {
		row := api.GuideRow{Keys: []string{}}
		switch kind {
		case api.GuideKeys:
			keys, what, _ := strings.Cut(line, ":")
			row.Keys, row.Value = userguide.KeyKeys(strings.TrimSpace(keys)), strings.TrimSpace(what)
		case api.GuideProps:
			label, value, _ := strings.Cut(line, ":")
			row.Label, row.Value = strings.TrimSpace(label), strings.TrimSpace(value)
			if v := row.Value; len(v) > 1 && strings.HasPrefix(v, "`") && strings.HasSuffix(v, "`") {
				row.Value, row.Mono = v[1:len(v)-1], true
			}
		default:
			parts := append(strings.SplitN(line, "|", 3), "", "")
			row.Label, row.Value, row.Note = strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), strings.TrimSpace(parts[2])
		}
		out = append(out, row)
	}
	return out
}
