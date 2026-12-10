package site

import (
	"strings"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/util"
)

// blocks draws the parts of a page that are the design system's components: Callout, Figure, KeyHints,
// PropertyList, Facts, Snippet, key Badges, the download block and the extension blocks. goldmark draws the rest.
type blocks struct {
	r Resolver
}

// RegisterFuncs takes over the kinds of node the design system draws.
func (b *blocks) RegisterFuncs(reg renderer.NodeRendererFuncRegisterer) {
	reg.Register(ast.KindBlockquote, b.callout)
	reg.Register(ast.KindParagraph, b.paragraph)
	reg.Register(ast.KindFencedCodeBlock, b.fence)
	reg.Register(ast.KindRawHTML, b.raw)
}

// The callouts' tones, and the name the download block, page and icon share.
const (
	toneNote    = "note"
	toneTip     = "tip"
	toneCaution = "caution"
	download    = "download"
)

var calloutIcon = map[string]string{toneNote: "info", toneTip: "sparkle", toneCaution: "alert"}

func (b *blocks) callout(w util.BufWriter, _ []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		_, _ = w.WriteString("</div></div></aside>\n")
		return ast.WalkContinue, nil
	}
	toneV, _ := n.AttributeString("tone")
	titleV, _ := n.AttributeString("title")
	tone, title := string(asBytes(toneV)), string(asBytes(titleV))
	label := map[string]string{toneNote: b.r.Nav.Note, toneTip: b.r.Nav.Tip, toneCaution: b.r.Nav.Caution}[tone]
	_, _ = w.WriteString(`<aside class="ap-callout ap-callout--` + tone + `" role="note">` + string(Icon(calloutIcon[tone], 16)) +
		`<div class="ap-callout__text"><span class="ap-callout__label">` + esc(label) + `</span>`)
	if title != "" {
		_, _ = w.WriteString(`<span class="ap-callout__title">` + esc(title) + `</span>`)
	}
	_, _ = w.WriteString(`<div class="ap-callout__body">`)
	return ast.WalkContinue, nil
}

// paragraph draws a paragraph, or a Figure where the paragraph is a picture alone: the picture whole, its alt
// text as the caption, the picture a link to itself so it can be seen at full size.
func (b *blocks) paragraph(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if _, ok := n.AttributeString("figure"); !ok {
		if entering {
			_, _ = w.WriteString("<p>")
		} else {
			_, _ = w.WriteString("</p>\n")
		}
		return ast.WalkContinue, nil
	}
	if !entering {
		return ast.WalkContinue, nil
	}
	img, _ := n.FirstChild().(*ast.Image)
	alt := plain(img, src)
	wv, _ := img.AttributeString("width")
	hv, _ := img.AttributeString("height")
	src2 := esc(string(img.Destination))
	_, _ = w.WriteString(`<figure class="ap-figure"><a class="ap-figure__frame site-shot" href="` + src2 + `" data-caption="` + esc(alt) + `">` +
		`<img src="` + src2 + `" alt="` + esc(alt) + `" width="` + string(asBytes(wv)) + `" height="` + string(asBytes(hv)) + `" loading="lazy"></a>` +
		`<figcaption class="ap-figure__caption">` + esc(alt) + `</figcaption></figure>` + "\n")
	return ast.WalkSkipChildren, nil
}

func (b *blocks) raw(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkSkipChildren, nil
	}
	r, _ := n.(*ast.RawHTML)
	seg := r.Segments.At(0)
	if string(seg.Value(src)) == "<kbd>" {
		_, _ = w.WriteString(`<kbd class="ap-badge ap-badge--key">`)
	} else {
		_, _ = w.WriteString(`</kbd>`)
	}
	return ast.WalkSkipChildren, nil
}

func (b *blocks) fence(w util.BufWriter, src []byte, n ast.Node, entering bool) (ast.WalkStatus, error) {
	if !entering {
		return ast.WalkSkipChildren, nil
	}
	f, _ := n.(*ast.FencedCodeBlock)
	lang := string(f.Language(src))
	if x, ok := extensionFences[lang]; ok {
		_, _ = w.WriteString(x.html(b.r.Nav))
		return ast.WalkSkipChildren, nil
	}
	if lang == "json" {
		_, _ = w.WriteString(jsonSnippet(f, src))
		return ast.WalkSkipChildren, nil
	}
	var lines []string
	for i := 0; i < f.Lines().Len(); i++ {
		line := f.Lines().At(i)
		if s := strings.TrimSpace(string(line.Value(src))); s != "" {
			lines = append(lines, s)
		}
	}
	switch lang {
	case "keys":
		_, _ = w.WriteString(keyHints(lines))
	case "props":
		_, _ = w.WriteString(propertyList(lines))
	case "facts":
		_, _ = w.WriteString(facts(lines))
	case download:
		_, _ = w.WriteString(string(b.r.Download()))
	default:
		_, _ = w.WriteString("<pre><code>" + esc(strings.Join(lines, "\n")) + "</code></pre>\n")
	}
	return ast.WalkSkipChildren, nil
}

// KeyKeys splits the keys of a keys block's line: by " / " where a key's name has a space in it (Czech's
// "Šipka nahoru / Šipka dolů"), else by spaces ("Up Down").
func KeyKeys(s string) []string {
	if strings.Contains(s, " / ") {
		return strings.Split(s, " / ")
	}
	return strings.Fields(s)
}

func keyHints(lines []string) string {
	var b strings.Builder
	b.WriteString(`<ul class="ap-keys ap-keys--column">`)
	for _, line := range lines {
		keys, what, _ := strings.Cut(line, ":")
		b.WriteString(`<li class="ap-keys__item"><span class="ap-keys__keys">`)
		for _, k := range KeyKeys(strings.TrimSpace(keys)) {
			b.WriteString(`<kbd class="ap-badge ap-badge--key">` + esc(k) + `</kbd>`)
		}
		b.WriteString(`</span><span>` + esc(strings.TrimSpace(what)) + `</span></li>`)
	}
	b.WriteString("</ul>\n")
	return b.String()
}

func propertyList(lines []string) string {
	var b strings.Builder
	b.WriteString(`<dl class="ap-props">`)
	for _, line := range lines {
		label, value, _ := strings.Cut(line, ":")
		value = strings.TrimSpace(value)
		class := "ap-props__value"
		// A value in backticks is typed as written (search syntax): PropertyList's mono.
		if len(value) > 1 && strings.HasPrefix(value, "`") && strings.HasSuffix(value, "`") {
			value, class = value[1:len(value)-1], class+" ap-mono"
		}
		b.WriteString(`<div class="ap-props__row"><dt>` + esc(strings.TrimSpace(label)) + `</dt><dd><span class="` + class + `">` +
			esc(value) + `</span></dd></div>`)
	}
	b.WriteString("</dl>\n")
	return b.String()
}

// facts draws a facts block: "label | value | note" a line. Facts with a note are sentences, so the block is
// Facts' rows (one fact a row) in place of its boxes side by side.
func facts(lines []string) string {
	class := "ap-facts"
	for _, line := range lines {
		if strings.Count(line, "|") >= 2 {
			class += " ap-facts--rows"
			break
		}
	}
	var b strings.Builder
	b.WriteString(`<dl class="` + class + `">`)
	for _, line := range lines {
		parts := strings.SplitN(line, "|", 3)
		for len(parts) < 3 {
			parts = append(parts, "")
		}
		b.WriteString(`<div class="ap-fact"><dt>` + esc(strings.TrimSpace(parts[0])) + `</dt><dd>` + esc(strings.TrimSpace(parts[1])) + `</dd>`)
		if note := strings.TrimSpace(parts[2]); note != "" {
			b.WriteString(`<dd class="ap-fact__note">` + esc(note) + `</dd>`)
		}
		b.WriteString(`</div>`)
	}
	b.WriteString("</dl>\n")
	return b.String()
}
