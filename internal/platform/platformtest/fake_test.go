package platformtest

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"reflib/internal/contracts"
)

// testCtx names an actor: the fakes refuse a call without one.
var testCtx = contracts.WithActor(context.Background(), contracts.Actor{By: "test", Action: "a1-1"})

// Both fakes refuse a call whose context names no actor, and record the
// actor of the others (ADR 0050 §12).
func TestFakesRefuseNoActor(t *testing.T) {
	dir := t.TempDir()
	mem := NewFakeFiles()
	mem.AddRoot(dir)
	for name, files := range map[string]contracts.Files{"Fake": NewFake(), "FakeFiles": mem} {
		if _, err := files.List(context.Background(), dir); !errors.Is(err, ErrNoActor) {
			t.Errorf("%s: List without an actor: %v", name, err)
		}
		if err := files.MakeDir(context.Background(), filepath.Join(dir, name)); !errors.Is(err, ErrNoActor) {
			t.Errorf("%s: MakeDir without an actor: %v", name, err)
		}
		if _, err := files.List(testCtx, dir); err != nil {
			t.Errorf("%s: List with an actor: %v", name, err)
		}
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: HandOver without an actor went on", name)
				}
			}()
			files.HandOver(context.Background(), filepath.Join(dir, "a.png"))
		}()
	}
}
