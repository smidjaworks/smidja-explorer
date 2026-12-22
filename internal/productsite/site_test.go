package productsite

import (
	"bytes"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"reflib/internal/userguide"
)

func sources(t *testing.T) Sources {
	t.Helper()
	src, err := readSources()
	if err != nil {
		t.Fatal(err)
	}
	return src
}

// readSources are the site's sources in this checkout.
func readSources() (Sources, error) {
	root := filepath.Join("..", "..")
	mark, err := os.ReadFile(filepath.Join(root, "design", "icons", "07-loupe-pixel.svg"))
	if err != nil {
		return Sources{}, err
	}
	return Sources{
		Site:       os.DirFS(filepath.Join(root, "site")),
		Guide:      os.DirFS(filepath.Join(root, "docs", "guide")),
		UI:         os.DirFS(filepath.Join(root, "frontend", "src", "ui")),
		Extensions: os.DirFS(filepath.Join(root, "design", "extensions-page")),
		Mark:       mark,
	}, nil
}

// built is the site built once for every test that reads it; no test
// changes what it holds.
var built = sync.OnceValues(func() (Files, error) {
	src, err := readSources()
	if err != nil {
		return nil, err
	}
	return Build(src)
})

func build(t *testing.T) Files {
	t.Helper()
	files, err := built()
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestBuildMakesEveryPageInBothLanguages(t *testing.T) {
	t.Parallel()
	files := build(t)
	src := sources(t)
	o := readOutline(t, src.Guide)
	pages := []string{"", "screenshots/", "features/", "download/", "privacy/", "credits/", "guide/"}
	for _, f := range userguide.Written(src.Guide, o) {
		pages = append(pages, "guide/"+f+"/")
	}
	for _, lang := range Langs {
		for _, p := range pages {
			if _, ok := files[langRoot(lang)+p+"index.html"]; !ok {
				t.Errorf("no page %s%sindex.html", langRoot(lang), p)
			}
		}
		if _, ok := files[langRoot(lang)+"guide/search.json"]; !ok {
			t.Errorf("no search index for %s", lang)
		}
	}
}

// The home page links to the app's code and to the extensions' own site, in both languages (board 259).
func TestFooterLinksToGitHub(t *testing.T) {
	t.Parallel()
	files := build(t)
	want := []string{
		`href="https://github.com/smidjaworks/smidja-explorer"`,
		`href="https://smidjaworks.github.io/smidja-explorer-extensions/"`,
	}
	for _, lang := range Langs {
		page := string(files[langRoot(lang)+"index.html"])
		for _, w := range want {
			if !strings.Contains(page, w) {
				t.Errorf("%s home page: no %s", lang, w)
			}
		}
		// The extensions' site twice: the Extensions band's button and the footer.
		if n := strings.Count(page, want[1]); n != 2 {
			t.Errorf("%s home page: the extensions' site linked %d times, want 2", lang, n)
		}
	}
}

// The article on writing an extension is one click away: the home page's Build your own and every page's footer
// lead to it, in both languages (board 260).
func TestWritingAnExtensionIsLinked(t *testing.T) {
	t.Parallel()
	files := build(t)
	for _, lang := range Langs {
		for page, want := range map[string]int{"": 2, "download/": 1} {
			html := string(files[langRoot(lang)+page+"index.html"])
			if n := strings.Count(html, `guide/writing-extensions/"`); n != want {
				t.Errorf("%s page %q: the article linked %d times, want %d", lang, page, n, want)
			}
		}
	}
}

var linkAttr = regexp.MustCompile(`(?:href|src)="([^"]*)"`)

// Every link of every page leads to a file of the site, and an anchor to an id on that page: the site is
// relative throughout, so it works under any address.
func TestEveryLinkResolves(t *testing.T) {
	t.Parallel()
	files := build(t)
	for name, data := range files {
		if !strings.HasSuffix(name, ".html") {
			continue
		}
		for _, m := range linkAttr.FindAllSubmatch(data, -1) {
			checkLink(t, files, name, string(m[1]))
		}
	}
}

func checkLink(t *testing.T, files Files, from, link string) {
	t.Helper()
	if strings.HasPrefix(link, "https://") || strings.HasPrefix(link, "data:") {
		return
	}
	if strings.HasPrefix(link, "http:") || strings.HasPrefix(link, "/") {
		t.Errorf("%s: link %q is not relative or not secure", from, link)
		return
	}
	target, anchor, _ := strings.Cut(link, "#")
	file := from
	if target != "" {
		file = path.Join(path.Dir(from), target)
		if strings.HasSuffix(target, "/") || target == "." || strings.HasSuffix(target, "..") {
			file = path.Join(file, "index.html")
		}
	}
	data, ok := files[file]
	if !ok {
		t.Errorf("%s: link %q leads to %s, which the site does not have", from, link, file)
		return
	}
	if anchor != "" && !bytes.Contains(data, []byte(`id="`+anchor+`"`)) {
		t.Errorf("%s: link %q: %s has no id %q", from, link, file, anchor)
	}
}

func readOutline(t *testing.T, guide fs.FS) userguide.Outline {
	t.Helper()
	src, err := fs.ReadFile(guide, "outline.md")
	if err != nil {
		t.Fatal(err)
	}
	o, err := userguide.ReadOutline(src)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

var (
	h2      = regexp.MustCompile(`(?m)^## `)
	picture = regexp.MustCompile(`!\[[^\]]*\]\(\.\./img/([a-z]+)/([^)]+)\)`)
)

// Every article written in English is in Czech too (docs/guide/style.md): the same file, id, sections and
// pictures, translated from the English as it is now.
func TestGuideArticlesInBothLanguages(t *testing.T) {
	t.Parallel()
	guide := sources(t).Guide
	o := readOutline(t, guide)
	written := userguide.Written(guide, o)
	if len(written) == 0 {
		t.Fatal("no article written")
	}
	for _, f := range written {
		en, err := userguide.ReadArticle(guide, "en", f)
		if err != nil {
			t.Fatal(err)
		}
		cs, err := userguide.ReadArticle(guide, "cs", f)
		if err != nil {
			t.Errorf("%s: no Czech article: %v", f, err)
			continue
		}
		checkPair(t, f, en, cs)
	}
}

func checkPair(t *testing.T, f string, en, cs userguide.Article) {
	t.Helper()
	for _, a := range []userguide.Article{en, cs} {
		if a.Front.ID != "guide."+f {
			t.Errorf("%s/%s.md: id %q, want guide.%s", a.Lang, f, a.Front.ID, f)
		}
		if a.Front.Title == "" || a.Front.Lead == "" || a.Front.Minutes == 0 {
			t.Errorf("%s/%s.md: the header lacks a title, a lead or the minutes", a.Lang, f)
		}
	}
	if cs.Front.TranslatedFrom != userguide.BodyHash(en.Body) {
		t.Errorf("cs/%s.md: translatedFrom is not the English body's SHA-256 %s: translate it again", f, userguide.BodyHash(en.Body))
	}
	if a, b := len(h2.FindAll(en.Body, -1)), len(h2.FindAll(cs.Body, -1)); a != b {
		t.Errorf("%s: %d sections in English, %d in Czech", f, a, b)
	}
	enPics, csPics := picture.FindAllSubmatch(en.Body, -1), picture.FindAllSubmatch(cs.Body, -1)
	if len(enPics) != len(csPics) {
		t.Errorf("%s: %d pictures in English, %d in Czech", f, len(enPics), len(csPics))
	}
	for i := range min(len(enPics), len(csPics)) {
		if string(enPics[i][1]) != "en" || string(csPics[i][1]) != "cs" || string(enPics[i][2]) != string(csPics[i][2]) {
			t.Errorf("%s: picture %d is not the same file in each language's own folder", f, i+1)
		}
	}
}

// The outline marks an article written exactly when its file is there, and each article's chapter is the
// outline's, as the site's text names it.
func TestOutlineAndChaptersInStep(t *testing.T) {
	t.Parallel()
	src := sources(t)
	o := readOutline(t, src.Guide)
	outline, _ := fs.ReadFile(src.Guide, "outline.md")
	written := userguide.Written(src.Guide, o)
	for _, c := range o.Chapters {
		for _, f := range c.Files {
			marked := bytes.Contains(outline, []byte("(`"+f+"`, written)"))
			if marked != slices.Contains(written, f) {
				t.Errorf("outline.md: %s is marked written %v, its file there %v", f, marked, !marked)
			}
		}
	}
	for _, lang := range Langs {
		text := readText(t, src.Site, lang)
		for _, f := range written {
			a, err := userguide.ReadArticle(src.Guide, lang, f)
			if err != nil {
				continue
			}
			if want := chapterTitle(text, o.ChapterOf(f)); a.Front.Chapter != want {
				t.Errorf("%s/%s.md: chapter %q, the site calls it %q", lang, f, a.Front.Chapter, want)
			}
		}
	}
}

func readText(t *testing.T, site fs.FS, lang string) *Text {
	t.Helper()
	var text Text
	if err := readJSON(site, "text/"+lang+".json", &text); err != nil {
		t.Fatal(err)
	}
	return &text
}

// The site's text says the same things in each language: the outline's chapters in its order, the same
// screenshots and features, every sentence filled in.
func TestTextInStep(t *testing.T) {
	t.Parallel()
	src := sources(t)
	o := readOutline(t, src.Guide)
	en, cs := readText(t, src.Site, "en"), readText(t, src.Site, "cs")
	for _, text := range []*Text{en, cs} {
		if len(text.Chapters) != len(o.Chapters) {
			t.Fatalf("%s: %d chapters, the outline has %d", text.Lang, len(text.Chapters), len(o.Chapters))
		}
		for i, c := range o.Chapters {
			if text.Chapters[i].Key != c.Key || text.Chapters[i].Title == "" || text.Chapters[i].Lead == "" {
				t.Errorf("%s: chapter %d is %q, the outline's is %q", text.Lang, i+1, text.Chapters[i].Key, c.Key)
			}
		}
		for _, s := range text.Shots.Items {
			if _, err := fs.Stat(src.Site, "img/en/"+s.File); err != nil {
				t.Errorf("%s: screenshot %s is not in site/img/en", text.Lang, s.File)
			}
		}
	}
	if len(en.Shots.Items) != len(cs.Shots.Items) || len(en.Home.Features) != len(cs.Home.Features) || len(en.Home.Facts) != len(cs.Home.Facts) ||
		len(en.Home.Show) != len(cs.Home.Show) {
		t.Error("the English and Czech text have different numbers of screenshots, features, facts or screens in the showcase")
	}
	for i := range min(len(en.Home.Show), len(cs.Home.Show)) {
		if en.Home.Show[i].Shot != cs.Home.Show[i].Shot || en.Home.Show[i].Icon != cs.Home.Show[i].Icon {
			t.Errorf("showcase %d: not the same screen in English and Czech", i+1)
		}
	}
	for i := range min(len(en.Shots.Items), len(cs.Shots.Items)) {
		if en.Shots.Items[i].File != cs.Shots.Items[i].File {
			t.Errorf("screenshot %d: %s in English, %s in Czech", i+1, en.Shots.Items[i].File, cs.Shots.Items[i].File)
		}
	}
}

var shapeAttr = regexp.MustCompile(`(cx|cy|r|d)="([^"]*)"`)

// The site's icons are the design system's: each shape's values are in frontend/src/ui/Icon.tsx.
func TestIconsAreTheDesignSystems(t *testing.T) {
	t.Parallel()
	src, err := fs.ReadFile(sources(t).UI, "Icon.tsx")
	if err != nil {
		t.Fatal(err)
	}
	for name, parts := range icons {
		for _, part := range parts {
			for _, m := range shapeAttr.FindAllStringSubmatch(part, -1) {
				want := m[1] + `: "` + m[2] + `"`
				if m[1] != "d" {
					want = m[1] + ": " + m[2]
				}
				if !strings.Contains(string(src), want) {
					t.Errorf("icon %s: %s is not in Icon.tsx", name, want)
				}
			}
		}
	}
}

// The features' tiles (board 240) in each language: each its scene, the search's answers those of the demo library,
// and no picture to open where there is no screenshot of the screen the words are about.
func TestFeatureTiles(t *testing.T) {
	t.Parallel()
	files := build(t)
	for _, lang := range Langs {
		page := string(files[langRoot(lang)+"index.html"])
		for _, want := range []string{
			`data-scene="browse"`, `data-scene="review"`, `data-scene="search"`, `data-scene="copies"`,
			`data-query="horse" data-finds="0 4 5 6 7"`, `data-query="horse -race" data-finds="0 5 6"`,
			`style="--site-x: 350; --site-y: `,
		} {
			if !strings.Contains(page, want) {
				t.Errorf("%s home: no %s", lang, want)
			}
		}
		if n := strings.Count(page, `class="site-tile__shot"`); n != 3 {
			t.Errorf("%s home: %d tiles with a screenshot, want 3", lang, n)
		}
		if n := strings.Count(page, `class="ap-btn site-playing" hidden`); n != 2 {
			t.Errorf("%s home: %d buttons that pause, hidden without script, want the tiles' and the search's", lang, n)
		}
	}
}

// The words in the scenes are the app's own: each is a text of the interface, its counts filled in.
func TestScenesSpeakAsTheApp(t *testing.T) {
	t.Parallel()
	src := sources(t)
	for _, lang := range Langs {
		ui, err := os.ReadFile("../../frontend/src/i18n/" + lang + ".ts")
		if err != nil {
			t.Fatal(err)
		}
		text := readText(t, src.Site, lang)
		s := text.Home.Scenes
		named := strings.NewReplacer("{name}", s.Review.Tag, "{count}", "3").Replace(string(ui))
		for _, want := range []string{
			`"` + s.Browse.Files + `"`, `"` + s.Browse.Size + `"`, `"` + s.Review.Confirm + " {count}", `"` + s.Review.Reject + " {count}",
			`"` + s.Review.Undo + `"`, `"` + s.Copies.Kept + `"`, `"` + s.Copies.Goes + `"`, strings.ReplaceAll(s.Search.Found.Other, "{n}", "{count}"),
		} {
			if !strings.Contains(string(ui), want) {
				t.Errorf("%s: the app does not say %s", lang, want)
			}
		}
		if !strings.Contains(named, s.Review.Done) {
			t.Errorf("%s: the app's toast does not say %s", lang, s.Review.Done)
		}
	}
}

// The v2 home page (board 185) in each language: the showcase, the wall, the search to try, and each
// in the state the page has without script (board 186, D4): the tabs and the demo's field hidden, nothing
// a Reveal hides.
func TestHomeV2(t *testing.T) {
	t.Parallel()
	files := build(t)
	for _, lang := range Langs {
		page := string(files[langRoot(lang)+"index.html"])
		for _, want := range []string{
			`<div class="ap-showcase" data-showcase>`, `role="tablist"`, `class="ap-tilewall"`,
			`<div class="ap-trydemo" data-demo`,
			`<form class="ap-field" role="search" hidden>`, `<script type="application/json" id="site-demo">`,
		} {
			if !strings.Contains(page, want) {
				t.Errorf("%s home: no %s", lang, want)
			}
		}
		if n := strings.Count(page, `class="ap-trydemo__cell"`); n != 24 {
			t.Errorf("%s home: %d pictures to try, want 24", lang, n)
		}
		if strings.Contains(page, "site-count") {
			t.Errorf("%s home: a counted number; the site says large libraries, not a size", lang)
		}
		if strings.Contains(page, "is-armed") {
			t.Errorf("%s home: a Reveal is hidden without script", lang)
		}
	}
}

// The articles for authors draw the Extensions pages' blocks with design/extensions-page's own scripts (board 204):
// each place its fence names, blocks.js before the script that fills it, and the scripts only where a page has one.
func TestExtensionPagesDrawnByTheirScripts(t *testing.T) {
	t.Parallel()
	files := build(t)
	for _, lang := range Langs {
		for page, want := range map[string][]string{
			"extension-blocks": {`data-catalogue`, `data-demo-place`, `assets/extensions/blocks.js`, `assets/extensions/page.js`},
			"extension-ideas":  {`data-counts`, `data-cases`, `data-not`, `assets/extensions/use-cases.js`},
		} {
			html := string(files[langRoot(lang)+"guide/"+page+"/index.html"])
			for _, w := range want {
				if !strings.Contains(html, w) {
					t.Errorf("%s %s: no %s", lang, page, w)
				}
			}
			if strings.Index(html, "blocks.js") > strings.Index(html, want[len(want)-1]) {
				t.Errorf("%s %s: blocks.js after the script that needs it", lang, page)
			}
		}
		if strings.Contains(string(files[langRoot(lang)+"guide/extensions/index.html"]), "assets/extensions/") {
			t.Errorf("%s: the owner's article loads the extension scripts", lang)
		}
	}
}

// Every Planned and Won't do row of the Features page names a line that docs/plan.md still has, so the page
// cannot run ahead of the plan; the build holds the rest of features.json (board 202, D8).
func TestFeaturesHeldToThePlan(t *testing.T) {
	t.Parallel()
	plan, err := os.ReadFile(filepath.Join("..", "..", "docs", "plan.md"))
	if err != nil {
		t.Fatal(err)
	}
	var l FeatureList
	if err := readJSON(sources(t).Site, "features.json", &l); err != nil {
		t.Fatal(err)
	}
	rows := slices.Concat(l.NotDoing, l.Systems)
	for _, g := range l.Groups {
		rows = append(rows, g.Rows...)
	}
	for _, r := range rows {
		if r.Plan != "" && !bytes.Contains(plan, []byte(r.Plan)) {
			t.Errorf("features.json: %q names %q, which docs/plan.md does not have", r.En.Name, r.Plan)
		}
	}
}

// TestFeaturesMarkdownInStep holds docs/features.md to site/features.json; wails3 task site:features writes it.
func TestFeaturesMarkdownInStep(t *testing.T) {
	want, err := FeaturesMarkdown(sources(t))
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(FeaturesMarkdownPath)))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s is behind site/features.json: run wails3 task site:features", FeaturesMarkdownPath)
	}
}
