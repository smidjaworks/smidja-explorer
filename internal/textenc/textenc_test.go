package textenc

import (
	"testing"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/unicode"
)

func TestDecodeReadsWhateverItWasSavedIn(t *testing.T) {
	t.Parallel()
	const czech, japan = "kůň, žluťoučký", "初音ミク"
	for name, tt := range map[string]struct {
		enc  encoding.Encoding
		text string
		hint Hint
	}{
		"UTF-8":                       {unicode.UTF8, czech, Hint{}},
		"UTF-8 with its mark":         {unicode.UTF8BOM, czech, Hint{}},
		"UTF-16 with its mark":        {unicode.UTF16(unicode.BigEndian, unicode.UseBOM), czech, Hint{}},
		"UTF-16 without it":           {unicode.UTF16(unicode.LittleEndian, unicode.IgnoreBOM), czech, Hint{}},
		"by the letters":              {charmap.Windows1250, "Žižka šel", Hint{App: "en"}},
		"by the app's language":       {charmap.Windows1250, "kůň tu byl", Hint{App: "cs"}},
		"by the language in the name": {japanese.ShiftJIS, japan, Hint{Named: "ja", App: "cs"}},
		"Western European otherwise":  {charmap.Windows1252, "café", Hint{App: "en"}},
	} {
		data, err := tt.enc.NewEncoder().Bytes([]byte(tt.text))
		if err != nil {
			t.Fatal(name, err)
		}
		if got := Decode(data, tt.hint); got != tt.text {
			t.Errorf("%s: %q, want %q", name, got, tt.text)
		}
	}
	if got, want := Decode([]byte(czech+" \xe1"), Hint{App: "cs"}), czech+" \uFFFD"; got != want {
		t.Errorf("a damaged byte: %q, want %q", got, want)
	}
}
