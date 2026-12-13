package canvas

import (
	"bytes"
	"regexp"
)

// MaxInline is the most an inline document may be (core/canvas.md §1).
const MaxInline = 1 << 20

// appLines are the app's own lines in a component's document, run before
// anything of the component's. They do two things the frame cannot do from
// outside a closed frame: Escape is the app's (board 199, rule 4: it is
// told to the app's page, which takes the focus back, and never reaches
// the component), and the theme the app's page names ("light" or "dark",
// first in the address, then by the bridge's theme message) is put on the
// root element, where the tokens read it. The parent is kept in a closure,
// so the component cannot point the lines elsewhere.
const appLines = `(function(){var p=window.parent,r=document.documentElement;` +
	`function th(m){r.setAttribute("data-theme",m==="dark"?"graphite":"paper")}` +
	`var q=/[?&]theme=(light|dark)(&|$)/.exec(location.search);if(q)th(q[1]);` +
	`addEventListener("keydown",function(e){if(e.key==="Escape"){e.stopImmediatePropagation();e.preventDefault();p.postMessage({type:"escape"},"*")}},true);` +
	`addEventListener("message",function(e){if(e.source===p&&e.data&&e.data.type==="theme")th(e.data.mode)},true)})();`

// headForms find where a document's head starts, the best first: after
// <head>, else after <html>, else after the doctype.
var headForms = []*regexp.Regexp{
	regexp.MustCompile(`(?i)<head(\s[^>]*)?>`),
	regexp.MustCompile(`(?i)<html(\s[^>]*)?>`),
	regexp.MustCompile(`(?i)<!doctype[^>]*>`),
}

// styleEnd is what would end the tokens' element early.
var styleEnd = regexp.MustCompile(`(?i)</style`)

// Document is a component's entry as the frame is handed it: the design
// system's tokens (tokens, a stylesheet) and the app's lines first, then
// the document as its author wrote it. They go right after <head> (or
// <html>, or the doctype; at the very start of a document with none), so
// the component's own styles come after the tokens and may use them or
// not. The tokens are the app's own file, never the extension's text: a
// "</style" in them would end the element, so one is refused by leaving
// the tokens out.
func Document(html []byte, tokens string) []byte {
	var first bytes.Buffer
	if tokens != "" && !styleEnd.MatchString(tokens) {
		first.WriteString("<style data-smidja=\"tokens\">")
		first.WriteString(tokens)
		first.WriteString("</style>")
	}
	first.WriteString("<script data-smidja=\"app\">")
	first.WriteString(appLines)
	first.WriteString("</script>")
	at := 0
	if loc := headAt(html); loc >= 0 {
		at = loc
	}
	out := make([]byte, 0, len(html)+first.Len())
	out = append(out, html[:at]...)
	out = append(out, first.Bytes()...)
	return append(out, html[at:]...)
}

// headAt is the place right after the first <head>, else the first <html>,
// else the doctype, within the document's first 4 KiB; -1 for none.
func headAt(html []byte) int {
	start := html[:min(len(html), 4<<10)]
	for _, form := range headForms {
		if m := form.FindIndex(start); m != nil {
			return m[1]
		}
	}
	return -1
}
