package extensions

import (
	"os"
	"path/filepath"
	"testing"
)

// A path with a part ending in a dot or a space is not written: Windows
// drops them, so it would land on its twin.
func TestUnpackRefusesATrailingDotOrSpace(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"run.exe.", "run.exe ", "lib./a.js", "lib /a.js"} {
		data := t.TempDir()
		files := map[string][]byte{"extension.json": []byte("{}"), name: []byte("x")}
		if _, err := unpack(data, "test", "1.0.0", "", files); err == nil {
			t.Errorf("%q unpacked", name)
		}
	}
	dir, err := unpack(t.TempDir(), "test", "1.0.0", "", map[string][]byte{"lib/a.js": []byte("x")})
	must(t, err)
	if _, err := os.Stat(filepath.Join(dir, "lib", "a.js")); err != nil {
		t.Errorf("a good path: %v", err)
	}
}
