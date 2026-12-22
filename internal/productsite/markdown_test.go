package productsite

import (
	"errors"
	"strings"
	"testing"

	"reflib/internal/userguide"
)

func resolver() Resolver {
	return Resolver{
		Nav: NavText{Note: "Note", Tip: "Tip", Caution: "Caution", Related: "Related"},
		Article: func(file string) (string, bool, error) {
			switch file {
			case "written":
				return "../written/", true, nil
			case "planned":
				return "", false, nil
			}
			return "", false, errors.New("not in the outline")
		},
		Picture: func(dest string) (Picture, error) {
			return Picture{Src: "../../guide/" + strings.TrimPrefix(dest, "../"), Width: 1440, Height: 900}, nil
		},
	}
}

func TestRenderDrawsTheDesignSystemsParts(t *testing.T) {
	src := "# Title\n\nWords.\n\n## A task\n\nPress <kbd>A</kbd>.\n\n![The tab.](../img/en/tab.png)\n\n" +
		"> **Caution: your answers stay**\n> Undo it.\n\n```keys\nUp Down: Move\nŠipka nahoru / Šipka dolů: Pohyb\n```\n\n" +
		"## Related\n\n- [Written](written.md#x)\n- [Planned](planned.md)\n"
	out, err := Render([]byte(src), resolver())
	if err != nil {
		t.Fatal(err)
	}
	html := string(out.HTML)
	for _, want := range []string{
		`<kbd class="ap-badge ap-badge--key">A</kbd>`,
		`<figure class="ap-figure">`, `width="1440"`, `<figcaption class="ap-figure__caption">The tab.</figcaption>`,
		`ap-callout--caution`, `<span class="ap-callout__title">Your answers stay</span>`,
		`<kbd class="ap-badge ap-badge--key">Šipka nahoru</kbd>`,
		`<h2 id="a-task">`, `<h2 id="related">Related</h2>`, `href="../written/#x"`, `<li>Planned</li>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("no %s in\n%s", want, html)
		}
	}
	if strings.Contains(html, "<h1") || out.Title != "Title" {
		t.Errorf("the h1 is the Article's title, not in the body: %q", out.Title)
	}
	if len(out.Sections) != 3 || out.Sections[1].ID != "a-task" || !strings.Contains(out.Sections[1].Text, "Press A") {
		t.Errorf("sections %+v", out.Sections)
	}
}

func TestRenderRefusesWhatTheGuideDoesNotUse(t *testing.T) {
	for name, src := range map[string]string{
		"html block":    "<div>x</div>\n",
		"other html":    "A <b>b</b>.\n",
		"plain quote":   "> Just a quote.\n",
		"unknown kind":  "> **Warning**\n> x\n",
		"unknown link":  "[x](elsewhere.md)\n",
		"path link":     "[x](../en/written.md)\n",
		"unknown block": "```go\nx\n```\n",
		"download here": "```download\n```\n",
		"two sections":  "## A\n\n## A\n",
	} {
		if _, err := Render([]byte(src), resolver()); err == nil {
			t.Errorf("%s: rendered", name)
		}
	}
}

func TestSlug(t *testing.T) {
	for in, want := range map[string]string{
		"Where the suggestions are": "where-the-suggestions-are",
		"Kde návrhy najdete":        "kde-navrhy-najdete",
		"Step 2: the film!":         "step-2-the-film",
	} {
		if got := userguide.Slug(in); got != want {
			t.Errorf("Slug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPlural(t *testing.T) {
	p := Plural{One: "{n} minuta", Few: "{n} minuty", Other: "{n} minut"}
	for n, want := range map[int]string{1: "1 minuta", 3: "3 minuty", 5: "5 minut"} {
		if got := plural(p, "cs", n); got != want {
			t.Errorf("plural(%d) = %q, want %q", n, got, want)
		}
	}
	if got := plural(p, "en", 3); got != "3 minut" {
		t.Errorf("English takes one and other only: %q", got)
	}
}

func TestFactsWithNotesAreRows(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"```facts\nFiles | 14\n```\n", `<dl class="ap-facts">`},
		{"```facts\nUpdates | When you ask | What is sent\n```\n", `<dl class="ap-facts ap-facts--rows">`},
	} {
		out, err := Render([]byte(c.src), resolver())
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(out.HTML), c.want) {
			t.Errorf("%q: no %s in %s", c.src, c.want, out.HTML)
		}
	}
}

func TestAPropertyInBackticksIsMono(t *testing.T) {
	out, err := Render([]byte("```props\nBoth words: `golden armor`\nFrom: a site\n```\n"), resolver())
	if err != nil {
		t.Fatal(err)
	}
	html := string(out.HTML)
	for _, want := range []string{`<span class="ap-props__value ap-mono">golden armor</span>`, `<span class="ap-props__value">a site</span>`} {
		if !strings.Contains(html, want) {
			t.Errorf("no %s in %s", want, html)
		}
	}
}

// A json block keeps its indentation, as a Snippet.
func TestJSONBlockKeepsIndentation(t *testing.T) {
	out, err := Render([]byte("# T\n\n```json\n{\n  \"a\": 1\n}\n```\n"), Resolver{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out.HTML), "{\n  &#34;a&#34;: 1\n}") && !strings.Contains(string(out.HTML), "{\n  &quot;a&quot;: 1\n}") {
		t.Errorf("json block: %s", out.HTML)
	}
}
