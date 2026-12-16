package userguide

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/yuin/goldmark/ast"
	"golang.org/x/text/unicode/norm"
)

// The callouts' tones (docs/guide/style.md): "> **Note**", "> **Tip**" and "> **Caution: its title**".
const (
	ToneNote    = "note"
	ToneTip     = "tip"
	ToneCaution = "caution"
)

// TakeCallout reads the tone and the title off a callout's first bold words ("> **Caution: its title**") and
// takes the words out of the quote, so what is left is the callout's body.
func TakeCallout(q *ast.Blockquote, src []byte) (tone, title string, err error) {
	p, ok := q.FirstChild().(*ast.Paragraph)
	if !ok {
		return "", "", errors.New("a quote that is not a callout")
	}
	em, ok := p.FirstChild().(*ast.Emphasis)
	if !ok || em.Level != 2 {
		return "", "", errors.New("a quote that is not a callout: start it with **Note**, **Tip** or **Caution: …**")
	}
	if tone, title = calloutTone(Plain(em, src)); tone == "" {
		return "", "", fmt.Errorf("a callout of kind %q", Plain(em, src))
	}
	p.RemoveChild(p, em)
	if first, ok := p.FirstChild().(*ast.Text); ok && len(bytes.TrimSpace(first.Segment.Value(src))) == 0 {
		p.RemoveChild(p, first)
	}
	if p.ChildCount() == 0 {
		q.RemoveChild(q, p)
	}
	return tone, title, nil
}

// calloutTone is the tone a callout's first bold words name ("Note", "Tip", "Caution: …"), with the title
// after the colon, capitalised as a heading; tone is empty for any other words.
func calloutTone(bold string) (tone, title string) {
	kind, rest, _ := strings.Cut(bold, ":")
	tone = map[string]string{"Note": ToneNote, "Tip": ToneTip, "Caution": ToneCaution}[kind]
	return tone, capital(strings.TrimSpace(rest))
}

// capital starts a callout's title with a capital, as a heading is written ("Caution: your answers…").
func capital(s string) string {
	for i, r := range s {
		return string(unicode.ToUpper(r)) + s[i+len(string(r)):]
	}
	return s
}

// LinkTo reads a link's destination in an article: an address on the web or an anchor of the same article
// (external), or another article by its file name ("views.md#sort") with its anchor. Anything else is an error.
func LinkTo(dest string) (file, anchor string, external bool, err error) {
	if strings.HasPrefix(dest, "https://") || strings.HasPrefix(dest, "#") {
		return "", "", true, nil
	}
	file, anchor, _ = strings.Cut(dest, "#")
	if !strings.HasSuffix(file, ".md") || strings.Contains(file, "/") {
		return "", "", false, fmt.Errorf("a link to %q: link an article by its file name", dest)
	}
	return strings.TrimSuffix(file, ".md"), anchor, false, nil
}

// PictureName is an article's picture, "../img/<lang>/<file>", as a path in docs/guide ("img/<lang>/<file>");
// an article shows only its own language's pictures.
func PictureName(dest, lang string) (string, error) {
	name := strings.TrimPrefix(dest, "../")
	if !strings.HasPrefix(name, "img/"+lang+"/") || strings.Contains(strings.TrimPrefix(name, "img/"), "..") {
		return "", fmt.Errorf("a picture at %q: an article shows its own language's pictures, ../img/%s/", dest, lang)
	}
	return name, nil
}

// Slug is a heading's anchor: its words in lower case without diacritics, joined by hyphens.
func Slug(words string) string {
	var b strings.Builder
	dash := false
	for _, r := range norm.NFD.String(strings.ToLower(words)) {
		switch {
		case unicode.Is(unicode.Mn, r):
		case isWordRune(r):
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

// KeyKeys splits the keys of a keys block's line: by " / " where a key's name has a space in it (Czech's
// "Šipka nahoru / Šipka dolů"), else by spaces ("Up Down").
func KeyKeys(s string) []string {
	if strings.Contains(s, " / ") {
		return strings.Split(s, " / ")
	}
	return strings.Fields(s)
}

func isWordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// Plain is a node's words as they read, its code spans' too, without the marks around them.
func Plain(n ast.Node, src []byte) string {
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
