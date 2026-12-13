package canvas

import (
	"strings"
	"testing"
)

const tokens = ":root{--panel:#fff}"

// The tokens and the app's lines come before anything of the component's.
func TestDocumentPutsTheAppFirst(t *testing.T) {
	cases := map[string]string{
		"head":    "<!doctype html><html lang=\"en\"><head><meta charset=\"utf-8\"><style>body{color:red}</style></head><body></body></html>",
		"HEAD":    "<!DOCTYPE html><HTML><HEAD data-x=\"1\"><script>own()</script></HEAD></HTML>",
		"html":    "<!doctype html><html><body><script>own()</script></body></html>",
		"doctype": "<!doctype html><p>hello</p><script>own()</script>",
		"none":    "<p>hello</p><script>own()</script>",
		"header":  "<header>not a head</header><script>own()</script>",
	}
	for name, html := range cases {
		got := string(Document([]byte(html), tokens))
		style, app := strings.Index(got, tokens), strings.Index(got, "data-smidja=\"app\"")
		own := strings.Index(got, "own()")
		if own < 0 {
			own = strings.Index(got, "body{color:red}")
		}
		if style < 0 || app < style || own < app {
			t.Errorf("%s: the tokens at %d, the app's lines at %d, the component's at %d: %s", name, style, app, own, got)
		}
		if strings.ReplaceAll(strings.ReplaceAll(got, "<style data-smidja=\"tokens\">"+tokens+"</style>", ""), "<script data-smidja=\"app\">"+appLines+"</script>", "") != html {
			t.Errorf("%s: the document itself was changed: %s", name, got)
		}
	}
	if got := string(Document([]byte(cases["head"]), tokens)); !strings.Contains(got, "<head><style data-smidja") {
		t.Errorf("not right after <head>: %s", got)
	}
}

// The app's lines keep Escape and the theme the app's, and end no element
// early; tokens that would are left out.
func TestTheAppsLines(t *testing.T) {
	for _, want := range []string{`e.key==="Escape"`, "stopImmediatePropagation", `{type:"escape"}`, "e.source===p", "data-theme"} {
		if !strings.Contains(appLines, want) {
			t.Errorf("the app's lines lack %s", want)
		}
	}
	if strings.Contains(strings.ToLower(appLines), "</script") {
		t.Error("the app's lines end their own element")
	}
	got := string(Document([]byte("<head></head>"), "a{}</STYLE><script>alert(1)</script>"))
	if strings.Contains(got, "alert(1)") {
		t.Errorf("tokens that end their element were put in: %s", got)
	}
}
