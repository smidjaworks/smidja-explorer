package tagkey

import "testing"

func TestAlias(t *testing.T) {
	cases := map[string]string{
		"Rim_Light":      "rim light",
		"  #Rim  light ": "rim light",
		"ＡＢＣ１２３":         "abc123",
		"ﾐｸ":             "ミク",
		"みく":             "みく",
		"hatsune__miku":  "hatsune miku",
		"":               "",
		"#":              "",
	}
	for in, want := range cases {
		if got := Alias(in); got != want {
			t.Errorf("Alias(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFoldKeepsUnderscores(t *testing.T) {
	if got := Fold("Ｒim_Light"); got != "rim_light" {
		t.Errorf("Fold = %q", got)
	}
}
