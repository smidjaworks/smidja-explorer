package undo

import (
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/platform/platformtest"
)

// Undo makes the folders a move back needs one at a time through the
// gateway, keeping those there and refusing a file in the way.
func TestMakeDirsMakesTheMissingChain(t *testing.T) {
	t.Parallel()
	ctx := tctx
	base := t.TempDir()
	files := platformtest.NewFake()
	deep := filepath.Join(base, "a", "b", "c")
	must(t, makeDirs(ctx, files, deep))
	if info, err := os.Stat(deep); err != nil || !info.IsDir() {
		t.Fatalf("the chain: %v", err)
	}
	must(t, makeDirs(ctx, files, deep)) // there already
	in := filepath.Join(base, "a", "file")
	must(t, os.WriteFile(in, []byte("x"), 0o644))
	if err := makeDirs(ctx, files, filepath.Join(in, "d")); err == nil {
		t.Error("a folder was made below a file")
	}
}
