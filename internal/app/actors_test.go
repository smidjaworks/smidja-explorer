package app

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	c "reflib/internal/contracts"
)

// tctx names an actor, as every caller does: the fakes refuse a call of
// Files without one (ADR 0050 §8).
var tctx = c.WithActor(context.Background(), c.Actor{By: "test", Action: "a0-1"})

// exists reports whether something is at path, read straight from the disk.
func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// free says nothing is at path.
func free(path string) bool {
	_, err := os.Lstat(path)
	return errors.Is(err, fs.ErrNotExist)
}

// A rename names its actor on every call of Files, writes its step line
// under that action, and its undo names its own and writes the line of
// the step it turned (ADR 0050 §1, §3).
func TestARenameAndItsUndoNameTheirActors(t *testing.T) {
	core, plat, root := newCore(t)
	type line struct {
		actor c.Actor
		step  int64
	}
	var steps []line
	core.StepLine = func(ctx context.Context, step int64) error {
		a, _ := c.ActorOf(ctx)
		steps = append(steps, line{a, step})
		return nil
	}
	o := openRoot(t, core, root)
	if _, err := NewFileOpsService(core).Rename(o.rows[0].ID, "pose.jpg"); err != nil {
		t.Fatal(err)
	}
	if _, err := NewUndoService(core).Undo(); err != nil {
		t.Fatal(err)
	}
	if len(steps) != 2 || steps[0].actor.By != c.ByRename || steps[1].actor.By != c.ByUndo ||
		steps[0].step != steps[1].step || steps[0].actor.Action == steps[1].actor.Action {
		t.Fatalf("the step lines: %+v", steps)
	}
	renames := 0
	for _, call := range plat.Calls {
		if call.Op != "rename" {
			continue
		}
		renames++
		want := steps[renames-1].actor
		if call.Actor != want {
			t.Errorf("rename %d by %+v, want %+v", renames, call.Actor, want)
		}
	}
	if renames != 2 || !exists(filepath.Join(root, "a.png")) {
		t.Errorf("%d renames; a.png back: %v", renames, exists(filepath.Join(root, "a.png")))
	}
}

// writeReplace writes only inside the data folder.
func TestWriteReplaceStaysInTheDataFolder(t *testing.T) {
	data := t.TempDir()
	other := t.TempDir()
	if err := writeReplace(data, filepath.Join(data, "x.json"), []byte("{}")); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		filepath.Join(other, "x.json"), data, filepath.Join(data, "..", "y.json"), "x.json", filepath.Join(data+"-not", "x.json"),
	} {
		if err := writeReplace(data, path, []byte("{}")); !errors.Is(err, errOutsideDataFolder) {
			t.Errorf("%s: %v", path, err)
		}
	}
	if err := writeReplace("", filepath.Join(other, "x.json"), nil); !errors.Is(err, errOutsideDataFolder) {
		t.Errorf("no data folder: %v", err)
	}
	if entries, _ := os.ReadDir(other); len(entries) != 0 {
		t.Errorf("written outside: %v", entries)
	}
}

// The scratches an export left when the app ended in the middle of it go at
// the start; nothing else does, a name of the owner's like the app's among
// them (ADR 0033).
func TestStaleScratchesGoAtTheStart(t *testing.T) {
	data := t.TempDir()
	for _, name := range []string{"reflib-export-123.scratch", "reflib-export-9.scratch", "library.db", "export.jsonl", "export-1.scratch", "reflib-export-mine.scratch"} {
		if err := os.WriteFile(filepath.Join(data, name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	DropStaleScratch(data)
	entries, err := os.ReadDir(data)
	if err != nil {
		t.Fatal(err)
	}
	var left []string
	for _, e := range entries {
		left = append(left, e.Name())
	}
	if strings.Join(left, " ") != "export-1.scratch export.jsonl library.db reflib-export-mine.scratch" {
		t.Errorf("left: %v", left)
	}
}
