package sources

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/text/encoding/charmap"

	"reflib/internal/platform/platformtest"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// A sidecar an older tool saved in the encoding of its language gives the
// tags as they were written, read by the app's language.
func TestASidecarThatIsNotUnicodeKeepsItsLetters(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	for name, text := range map[string]string{"a.txt": "kůň, řeka", "b.json": `{"tags":["kůň","řeka"]}`} {
		data, err := charmap.Windows1250.NewEncoder().Bytes([]byte(text))
		testkit.Must(t, err)
		testkit.Must(t, os.WriteFile(filepath.Join(dir, name), data, 0o600))
	}
	ctx := c.WithActor(t.Context(), c.Actor{By: "test", Action: "a1-1"})
	p := Reader{Files: platformtest.NewFake(), Language: func() string { return "cs" }}.NewPass()
	for _, picture := range []string{"a.png", "b.png"} {
		got := p.Sidecars(ctx, filepath.Join(dir, picture))
		if len(got) != 1 || len(got[0].Tags) != 2 || got[0].Tags[0].Text != "kůň" || got[0].Tags[1].Text != "řeka" {
			t.Errorf("%s: %+v", picture, got)
		}
	}
}
