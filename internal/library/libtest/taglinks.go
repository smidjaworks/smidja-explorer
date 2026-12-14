package libtest

import (
	"errors"
	"reflect"
	"testing"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// A tag's links (ADR 0036, board 111).

func links(t *testing.T, l Store, tags []c.TagID) map[c.TagID][]c.TagLink {
	t.Helper()
	got, err := l.TagLinks(ctx, tags)
	testkit.Must(t, err)
	return got
}

func testTagLinksKeepTheOwnersOrder(t *testing.T, l Store) {
	rim, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "rim light"})
	dusk, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "dusk"})
	testkit.Must(t, l.SetTagLinks(ctx, 0, rim, []c.TagLink{
		{URL: " https://b.example/guide ", Title: " A guide "}, {URL: "http://a.example/"}, {URL: "https://b.example/guide", Title: "again"},
	}))
	want := []c.TagLink{{URL: "https://b.example/guide", Title: "A guide"}, {URL: "http://a.example/"}}
	if got := links(t, l, nil); !reflect.DeepEqual(got, map[c.TagID][]c.TagLink{rim: want}) {
		t.Errorf("every tag's links: %+v; want rim's, trimmed, the second guide left out", got)
	}
	if got := links(t, l, []c.TagID{dusk}); len(got) != 0 {
		t.Errorf("a tag without links: %+v", got)
	}
	if got := links(t, l, []c.TagID{}); len(got) != 0 {
		t.Errorf("no tags asked: %+v", got)
	}
	for _, bad := range [][]c.TagLink{{{URL: "file:///C:/notes.txt"}}, {{URL: "https://"}}, {{URL: "javascript:alert(1)"}}, elevenLinks()} {
		if err := l.SetTagLinks(ctx, 0, rim, bad); !errors.Is(err, c.ErrBadTagLink) {
			t.Errorf("links %+v: %v; want ErrBadTagLink", bad, err)
		}
	}
	if got := links(t, l, []c.TagID{rim}); !reflect.DeepEqual(got[rim], want) {
		t.Errorf("a refused change wrote %+v", got[rim])
	}
	if err := l.SetTagLinks(ctx, 0, 999, nil); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("links of an unknown tag: %v; want ErrNoRow", err)
	}
	testkit.Must(t, l.SetTagLinks(ctx, 0, rim, []c.TagLink{{URL: "http://a.example/", Title: "A"}}))
	if got := links(t, l, nil); !reflect.DeepEqual(got[rim], []c.TagLink{{URL: "http://a.example/", Title: "A"}}) {
		t.Errorf("after a shorter list: %+v", got[rim])
	}
	testkit.Must(t, l.SetTagLinks(ctx, 0, rim, nil))
	if got := links(t, l, nil); len(got) != 0 {
		t.Errorf("after none: %+v", got)
	}
}

// elevenLinks is one link more than a tag keeps.
func elevenLinks() []c.TagLink {
	out := make([]c.TagLink, c.MaxTagLinks+1)
	for i := range out {
		out[i] = c.TagLink{URL: "https://example.com/" + string(rune('a'+i))}
	}
	return out
}

func testTagLinksFollowAMergeAndADelete(t *testing.T, l Store) {
	from, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "backlight"})
	into, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "rim light"})
	gone, _ := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: "gone"})
	testkit.Must(t, l.SetTagLinks(ctx, 0, from, []c.TagLink{{URL: "https://a.example/", Title: "from's"}, {URL: "https://c.example/"}}))
	testkit.Must(t, l.SetTagLinks(ctx, 0, into, []c.TagLink{{URL: "https://b.example/"}, {URL: "https://a.example/", Title: "into's"}}))
	testkit.Must(t, l.SetTagLinks(ctx, 0, gone, []c.TagLink{{URL: "https://d.example/"}}))
	testkit.Must(t, l.MergeTags(ctx, 0, from, into))
	want := []c.TagLink{{URL: "https://b.example/"}, {URL: "https://a.example/", Title: "into's"}, {URL: "https://c.example/"}}
	testkit.Must(t, l.DeleteTag(ctx, 0, gone))
	if got := links(t, l, nil); !reflect.DeepEqual(got, map[c.TagID][]c.TagLink{into: want}) {
		t.Errorf("after the merge and the delete: %+v; want into's, then from's new one", got)
	}
}
