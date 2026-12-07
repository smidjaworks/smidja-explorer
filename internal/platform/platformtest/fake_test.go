package platformtest

import (
	"bytes"
	"context"
	"errors"
	"image/png"
	"path/filepath"
	"testing"

	"reflib/internal/contracts"
)

func TestFake(t *testing.T) {
	f := NewFake()
	f.DriveKinds[`Z:\`] = "network"
	f.DriveKinds[`Z:\local`] = "fixed"

	for path, want := range map[string]string{`C:\pics`: "fixed", `Z:\share`: "network", `Z:\local\x`: "fixed"} {
		if got, _ := f.DriveKind(path); got != want {
			t.Errorf("DriveKind(%s) = %s, want %s", path, got, want)
		}
	}
	if err := f.Trash(testCtx, []string{"a", "b"}); err != nil || len(f.Trashed) != 2 {
		t.Errorf("Trash: %v, %v", err, f.Trashed)
	}
	if err := f.OpenWithSystem(testCtx, `C:\pics\a.png`); err != nil || len(f.Opened) != 1 || f.Opened[0] != `C:\pics\a.png` {
		t.Errorf("Open: %v, %v", err, f.Opened)
	}
	f.Err = errors.New("refused")
	if err := f.OpenWithSystem(testCtx, "b"); err == nil || len(f.Opened) != 1 {
		t.Errorf("Open with an error set: %v, %v", err, f.Opened)
	}
	f.Err = nil
	icon, _ := f.Icon(testCtx, ".png", 16)
	if _, err := png.Decode(bytes.NewReader(icon)); err != nil {
		t.Errorf("Icon is not a PNG: %v", err)
	}
}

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
