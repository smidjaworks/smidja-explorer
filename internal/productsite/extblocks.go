package productsite

import (
	"slices"
	"strings"

	"github.com/yuin/goldmark/ast"
)

// extensionFiles are design/extensions-page's files the guide's articles for authors use: the block renderer the
// published Extensions pages share, the catalogue and the sample played back, the ideas, and their stylesheet.
var extensionFiles = []string{"blocks.js", pageScript, casesScript, "page.css"}

// pageScript draws the catalogue of blocks and the sample played back; casesScript the ideas.
const (
	pageScript  = "page.js"
	casesScript = "use-cases.js"
)

// extensionFence is a block of an article drawn by design/extensions-page's scripts: the place the script fills
// and the script that fills it, after blocks.js.
type extensionFence struct {
	script string
	html   func(nav NavText) string
}

// extensionFences are the blocks an article for authors may hold, each an empty place its script fills; without
// script, a line says that the examples need it.
var extensionFences = map[string]extensionFence{
	"extension-blocks": {script: pageScript, html: func(nav NavText) string {
		return `<div class="xp" data-catalogue>` + noScript(nav) + `</div>` + "\n"
	}},
	"extension-playback": {script: pageScript, html: func(nav NavText) string {
		return `<div class="xp"><div class="xp-demo" data-demo><div class="xp-demo__pic"><div class="xp-demo__img">` + playbackPicture +
			`</div><span class="site-muted">sleeping-cat.jpg</span></div><div class="xp-place" data-demo-place>` + noScript(nav) + `</div></div>` +
			`<div class="xp-wire">` + wireSnippet(`data-wire-label`, `data-wire-request`) + wireSnippet("", `data-wire-reply`) + `</div></div>` + "\n"
	}},
	"extension-ideas": {script: casesScript, html: func(nav NavText) string {
		return `<div class="xp"><div data-counts>` + noScript(nav) + `</div><div data-overview></div></div>` + "\n"
	}},
	"extension-cases": {script: casesScript, html: func(NavText) string {
		return `<div class="xp" data-cases></div>` + "\n"
	}},
	"extension-not": {script: casesScript, html: func(NavText) string {
		return `<div class="xp"><div class="xp-table"><table class="stack"><thead><tr><th>Asked for</th><th>Why not</th><th>Instead</th></tr></thead>` +
			`<tbody data-not></tbody></table></div></div>` + "\n"
	}},
}

// playbackPicture is the sample's picture in the viewer, drawn from the tokens' thumbnail colours as the Extensions
// page draws it.
const playbackPicture = `<svg viewBox="0 0 400 300" aria-hidden="true"><rect width="400" height="300" fill="var(--thumb-cool)"/>` +
	`<ellipse cx="220" cy="190" rx="120" ry="70" fill="var(--thumb-warm)"/><circle cx="130" cy="150" r="46" fill="var(--thumb-warm)"/>` +
	`<path d="M100 115l8-34 20 26M150 108l18-30 4 36" fill="var(--thumb-warm)"/></svg>`

func noScript(nav NavText) string {
	return `<noscript><p class="site-muted">` + esc(nav.Script) + `</p></noscript>`
}

// wireSnippet is a Snippet the sample's playback writes a request or a reply into; its label is the script's.
func wireSnippet(labelAttr, textAttr string) string {
	label := ""
	if labelAttr != "" {
		label = `<span class="ap-snippet__label" ` + labelAttr + `></span>`
	}
	return `<div class="ap-snippet">` + label + `<div class="ap-snippet__well"><pre class="ap-snippet__text" tabindex="0" ` + textAttr +
		`></pre></div></div>`
}

// jsonSnippet draws a json block as a Snippet, its lines as written: JSON keeps its indentation.
func jsonSnippet(f *ast.FencedCodeBlock, src []byte) string {
	var b strings.Builder
	for i := 0; i < f.Lines().Len(); i++ {
		line := f.Lines().At(i)
		b.Write(line.Value(src))
	}
	return `<div class="ap-snippet"><div class="ap-snippet__well"><pre class="ap-snippet__text" tabindex="0">` +
		esc(strings.TrimRight(b.String(), "\n")) + `</pre></div></div>` + "\n"
}

// scriptsFor lists the scripts a page's extension blocks need, blocks.js first, each once.
func scriptsFor(fences []string) []string {
	if len(fences) == 0 {
		return nil
	}
	out := []string{"blocks.js"}
	for _, name := range fences {
		s := extensionFences[name].script
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}
