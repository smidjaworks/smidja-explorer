package extensions

import (
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/platform/platformtest"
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

// A folder's sum is each file's SHA-256 and path, hashed again; each file
// streamed through the hash.
func TestAFolderIsHashedFileByFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	must(t, os.MkdirAll(filepath.Join(dir, "lib"), 0o755))
	must(t, os.WriteFile(filepath.Join(dir, "a.js"), []byte("x"), 0o644))
	must(t, os.WriteFile(filepath.Join(dir, "lib", "b.js"), []byte("yy"), 0o644))
	got, err := folderSum(tctx, platformtest.NewFake(), dir)
	must(t, err)
	if want := sum([]byte(sum([]byte("x")) + "  a.js\n" + sum([]byte("yy")) + "  lib/b.js\n")); got != want {
		t.Errorf("sum %s, want %s", got, want)
	}
}
