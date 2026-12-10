package blocks

import (
	"encoding/json"
	"testing"
)

func TestTheMarkdownSubset(t *testing.T) {
	cases := map[string]string{
		"Found on **pixiv**.":    `[{"kind":"paragraph","children":[{"kind":"text","text":"Found on "},{"kind":"strong","children":[{"kind":"text","text":"pixiv"}]},{"kind":"text","text":"."}]}]`,
		"a *b* _c_ `d*e`":        `[{"kind":"paragraph","children":[{"kind":"text","text":"a "},{"kind":"em","children":[{"kind":"text","text":"b"}]},{"kind":"text","text":" "},{"kind":"em","children":[{"kind":"text","text":"c"}]},{"kind":"text","text":" "},{"kind":"code","text":"d*e"}]}]`,
		"one\ntwo\n\nthree":      `[{"kind":"paragraph","children":[{"kind":"text","text":"one two"}]},{"kind":"paragraph","children":[{"kind":"text","text":"three"}]}]`,
		"- a\n- b\n  more\n3. c": `[{"kind":"bullets","children":[{"kind":"item","children":[{"kind":"text","text":"a"}]},{"kind":"item","children":[{"kind":"text","text":"b more"}]}]},{"kind":"numbers","start":3,"children":[{"kind":"item","children":[{"kind":"text","text":"c"}]}]}]`,
		"[See](https://x.org/a) [no](javascript:x) [**b** [c](http://y)](http://z)":  `[{"kind":"paragraph","children":[{"kind":"link","href":"https://x.org/a","children":[{"kind":"text","text":"See"}]},{"kind":"text","text":" [no](javascript:x) "},{"kind":"link","href":"http://y","children":[{"kind":"strong","children":[{"kind":"text","text":"b"}]},{"kind":"text","text":" [c"}]},{"kind":"text","text":"](http://z)"}]}]`,
		"# Not a heading\n![pic](https://x/p.png) <b>x</b> snake_case_name \\*no\\*": `[{"kind":"paragraph","children":[{"kind":"text","text":"# Not a heading ![pic](https://x/p.png) \u003cb\u003ex\u003c/b\u003e snake_case_name *no*"}]}]`,
	}
	for in, want := range cases {
		b, err := json.Marshal(Markdown(in))
		if err != nil {
			t.Fatal(err)
		}
		if string(b) != want {
			t.Errorf("%q:\n got %s\nwant %s", in, b, want)
		}
	}
}
