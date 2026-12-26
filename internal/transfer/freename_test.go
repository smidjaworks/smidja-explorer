package transfer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/platform/platformtest"
)

func TestFreeNameCountsFromTwo(t *testing.T) {
	t.Parallel()
	ctx := c.WithActor(context.Background(), c.Actor{By: c.ByRename})
	dir := t.TempDir()
	files := platformtest.NewFake()
	path := filepath.Join(dir, "a.png")
	if got, err := FreeName(ctx, files, path, MaxFreeName); err != nil || got != path {
		t.Fatalf("a free name: %q, %v", got, err)
	}
	for _, name := range []string{"a.png", "a (2).png"} {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := FreeName(ctx, files, path, MaxFreeName); err != nil || got != filepath.Join(dir, "a (3).png") {
		t.Errorf("taken twice: %q, %v", got, err)
	}
	if _, err := FreeName(ctx, files, path, 2); !errors.Is(err, c.ErrNameTaken) {
		t.Errorf("past the limit: %v", err)
	}
	folder := filepath.Join(dir, "b.png")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if got, err := FreeName(ctx, files, folder, MaxFreeName); err != nil || got != filepath.Join(dir, "b (2).png") {
		t.Errorf("a file whose name a folder has: %q, %v", got, err)
	}
}
