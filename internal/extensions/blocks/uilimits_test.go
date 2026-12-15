package blocks

import (
	"os"
	"testing"

	"reflib/internal/testkit"
)

// The UI checks a form and a component's place by the limits Go reads a
// view with.
func TestTheUIHasTheBlocksLimits(t *testing.T) {
	t.Parallel()
	const dir = "../../../frontend/src/ui/blocks/"
	for _, l := range []struct {
		file, name string
		want       int64
	}{
		{"formvalues.ts", "MOST_TAGS", MaxTags},
		{"bridge.ts", "MIN_HEIGHT", minCanvasTop},
		{"bridge.ts", "MAX_HEIGHT", maxCanvasTop},
	} {
		b, err := os.ReadFile(dir + l.file)
		if err != nil {
			t.Fatal(err)
		}
		if got := testkit.TSConst(t, string(b), l.name); got != l.want {
			t.Errorf("%s %s is %d, Go's is %d", l.file, l.name, got, l.want)
		}
	}
}
