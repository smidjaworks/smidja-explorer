package blocks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func FuzzCheck(f *testing.F) {
	views, _ := filepath.Glob(filepath.Join("..", "testdata", "use-cases", "*.view.json"))
	for _, path := range views {
		if b, err := os.ReadFile(path); err == nil {
			f.Add(b)
		}
	}
	f.Add(view(`{"type":"section","id":"s","title":"S","blocks":[{"type":"card","blocks":[{"type":"text","markdown":true,"text":"**a** [b](https://c)"}]}]}`))
	f.Add(view(notice(0), notice(1), notice(2), notice(3), `{"type":"globe"}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		for _, place := range []string{PlaceTab, PlaceSettings} {
			v, _, err := Check(b, testEnv(place))
			if err != nil {
				return
			}
			if n := countBlocks(v.Blocks); n > MaxBlocks {
				t.Fatalf("%d blocks", n)
			}
			if _, err := json.Marshal(v); err != nil {
				t.Fatal(err)
			}
		}
	})
}

// countBlocks counts the blocks and those in groups.
func countBlocks(bs []Block) int {
	n := len(bs)
	for _, b := range bs {
		switch v := b.(type) {
		case *Section:
			n += countBlocks(v.Blocks)
		case *Card:
			n += countBlocks(v.Blocks)
		}
	}
	return n
}

func FuzzMarkdown(f *testing.F) {
	f.Add("Found on **pixiv**.\n- The best match is `91 %`.\n- [See the post](https://www.pixiv.net/artworks/9789035)")
	f.Add("*a **b _c [d](http://e)_** f*\n1) x\n\n![i](j)")
	f.Fuzz(func(t *testing.T, s string) {
		var walk func([]Node, int)
		walk = func(ns []Node, depth int) {
			if depth > maxInline+3 {
				t.Fatalf("nested %d deep", depth)
			}
			for _, n := range ns {
				if n.Kind == NodeLink && !isWebLink(n.Href) {
					t.Fatalf("a link to %q", n.Href)
				}
				walk(n.Children, depth+1)
			}
		}
		walk(Markdown(s), 0)
	})
}

func TestTheIconsAreTheInterfaces(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "frontend", "src", "ui", "Icon.tsx"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	start := strings.Index(src, "const ICONS = {")
	end := strings.Index(src, "} satisfies Record")
	if start < 0 || end < start {
		t.Fatal("no ICONS in Icon.tsx")
	}
	var names []string
	for _, line := range strings.Split(src[start:end], "\n") {
		if !strings.HasPrefix(line, "  ") || strings.HasPrefix(line, "   ") || strings.HasPrefix(line, "  //") {
			continue
		}
		if name, _, ok := strings.Cut(strings.TrimSpace(line), ":"); ok {
			names = append(names, strings.Trim(name, `"`))
		}
	}
	if len(names) != len(icons) {
		t.Errorf("Icon.tsx has %d icons, icons.go %d", len(names), len(icons))
	}
	for _, n := range names {
		if !isIcon(n) {
			t.Errorf("icons.go lacks %q", n)
		}
	}
}
