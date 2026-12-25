package guidetab

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	guidefiles "reflib/docs/guide"
	"reflib/internal/api"
)

var built = New(guidefiles.Files)

func TestEveryArticleReadsInBothLanguages(t *testing.T) {
	t.Parallel()
	if err := built.Check(); err != nil {
		t.Fatal(err)
	}
	en, _ := built.Contents("en")
	cs, _ := built.Contents("cs")
	if len(en.Chapters) == 0 || len(en.Chapters) != len(cs.Chapters) {
		t.Fatalf("chapters: %d in English, %d in Czech", len(en.Chapters), len(cs.Chapters))
	}
	for i, ch := range en.Chapters {
		if len(ch.Articles) != len(cs.Chapters[i].Articles) || ch.Title == cs.Chapters[i].Title {
			t.Errorf("chapter %q is not the same chapter in Czech, in its language", ch.Title)
		}
	}
}

// Every link between articles names one the guide has, and so does every article ID the UI names (F1, Learn
// more, the Help menu): a renamed article fails here, in both languages (board 139, D7).
func TestEveryLinkNamesAnArticle(t *testing.T) {
	t.Parallel()
	for _, l := range Langs {
		b, _ := built.book(l)
		for _, a := range b.articles {
			walk(a.Blocks, func(r api.GuideRun) {
				if _, ok := b.byID[r.Article]; r.Article != "" && !ok {
					t.Errorf("%s %s links %q", l, a.ID, r.Article)
				}
			})
		}
		for _, id := range uiIDs(t) {
			if _, ok := b.byID[id]; !ok {
				t.Errorf("the UI names %s, which the %s guide does not have", id, l)
			}
		}
	}
}

var uiID = regexp.MustCompile(`"(guide\.[a-z0-9-]+)"`)

// uiIDs are the article IDs the UI names, all in frontend/src/guidelinks.ts.
func uiIDs(t *testing.T) []string {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "frontend", "src", "guidelinks.ts"))
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, m := range uiID.FindAllStringSubmatch(string(src), -1) {
		ids = append(ids, m[1])
	}
	if len(ids) == 0 {
		t.Fatal("the UI names no article")
	}
	return ids
}

func walk(bs []api.GuideBlock, f func(api.GuideRun)) {
	for _, b := range bs {
		for _, r := range b.Runs {
			f(r)
		}
		walk(b.Blocks, f)
		for _, it := range b.Items {
			walk(it.Blocks, f)
		}
	}
}

func TestSearchRanksAndMarks(t *testing.T) {
	t.Parallel()
	hits, err := built.Search("en", "ctrl+z")
	if err != nil || len(hits) == 0 || hits[0].ID != "guide.undo" {
		t.Fatalf("ctrl+z: %v %v, want Undo first", hits, err)
	}
	a, ok, _ := built.Article("en", "guide.undo", "ctrl+z")
	if !ok || a.Matches != hits[0].Matches || a.Matches == 0 {
		t.Errorf("Undo: %d marks, the search counted %d", a.Matches, hits[0].Matches)
	}
	cs, _ := built.Search("cs", "kos")
	if len(cs) == 0 || cs[0].ID != "guide.deleting" {
		t.Errorf("kos in Czech: %v, want Mazání a koš first", cs)
	}
	for _, typed := range []string{"tag tags", "undo undo", "view viewer"} {
		if hits, _ := built.Search("en", typed); len(hits) == 0 {
			t.Errorf("%s: nothing, want the articles that hold both words", typed)
		}
	}
	if none, _ := built.Search("en", "gallery-dl"); len(none) != 0 {
		t.Errorf("gallery-dl: %v, want nothing", none)
	}
}

func TestArticleNotThere(t *testing.T) {
	t.Parallel()
	if _, ok, err := built.Article("cs", "guide.nothing", ""); ok || err != nil {
		t.Errorf("an unknown ID: %v %v", ok, err)
	}
}
