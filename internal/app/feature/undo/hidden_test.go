package undo

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/audit"

	c "reflib/internal/contracts"
)

// hiddenRig is the undo while the folder sub is marked NSFW and hidden.
type hiddenRig struct {
	*Undoing
	root   string
	hidden c.FileID // the row of sub/c.jpg
	shown  c.FileID // the row of a.png
}

func newHiddenRig(t *testing.T) *hiddenRig {
	t.Helper()
	u, _, root := newUndoing(t)
	hideSub(t, u, root)
	_, err := u.Scan.ScanDir(tctx, root)
	must(t, err)
	r := &hiddenRig{Undoing: u, root: root}
	for path, id := range map[string]*c.FileID{"sub/c.jpg": &r.hidden, "a.png": &r.shown} {
		at, err := u.Lib.FilesAt(tctx, []string{r.at(path)})
		must(t, err)
		if len(at) != 1 {
			t.Fatalf("%s is not listed", path)
		}
		*id = at[0].ID
	}
	return r
}

// at is a path below the root.
func (r *hiddenRig) at(rel string) string { return filepath.Join(r.root, filepath.FromSlash(rel)) }

// moved keeps a step of files that went from one place to another, and
// returns it as the history reads it.
func (r *hiddenRig) moved(t *testing.T, paths ...c.PathChange) c.Step {
	t.Helper()
	id, err := r.Lib.NewStep(tctx, c.StepInfo{
		Action: "file.move", Files: len(paths), Args: map[string]string{"name": "x.png", "dest": "Refs", "count": "1"},
	})
	must(t, err)
	must(t, r.Lib.AddPaths(tctx, id, paths))
	steps, err := r.Lib.Steps(tctx, 1)
	must(t, err)
	return steps[0]
}

// A step of files on disk is told without the name of what it changed when
// that is hidden now (ADR 0079): by the file's row, wherever the file has
// gone since, or by a path the step knows. The folder it went to is told
// apart, and a count is no name.
func TestAFileStepNamesNothingHiddenNow(t *testing.T) {
	t.Parallel()
	r := newHiddenRig(t)
	for _, tc := range []struct {
		what       string
		paths      []c.PathChange
		name, dest bool // what is told
	}{
		{"nothing hidden", []c.PathChange{{Kind: c.PathFile, ID: int64(r.shown), Before: r.at("x.png"), After: r.at("a.png")}}, true, true},
		{"a file hidden since, elsewhere", []c.PathChange{{Kind: c.PathFile, ID: int64(r.hidden), Before: r.at("x.png"), After: r.at("y.png")}}, false, true},
		{"one hidden file among others", []c.PathChange{
			{Kind: c.PathFile, ID: int64(r.shown), Before: r.at("x.png"), After: r.at("a.png")},
			{Kind: c.PathFile, ID: int64(r.hidden), Before: r.at("y.png"), After: r.at("z.png")},
		}, false, true},
		{"out of a hidden folder", []c.PathChange{{Kind: c.PathFile, Before: r.at("sub/x.png"), After: r.at("x.png")}}, false, true},
		{"into a hidden folder", []c.PathChange{{Kind: c.PathFile, Before: r.at("x.png"), After: r.at("sub/x.png")}}, false, false},
		{"a folder with a hidden file's number", []c.PathChange{{Kind: c.PathDir, ID: int64(r.hidden), Before: r.at("old"), After: r.at("new")}}, true, true},
	} {
		st := r.moved(t, tc.paths...)
		out := r.StepOut(tctx, st)
		if (out.Args["name"] != "") != tc.name || (out.Args["dest"] != "") != tc.dest || out.Args["count"] != "1" {
			t.Errorf("%s: told %v; want the name %v and the folder %v", tc.what, out.Args, tc.name, tc.dest)
		}
		r.ShowNsfw(true)
		if out := r.StepOut(tctx, st); out.Args["name"] == "" || out.Args["dest"] == "" {
			t.Errorf("%s: shown again, told %v", tc.what, out.Args)
		}
		r.ShowNsfw(false)
	}
}

// unreadMarks is a library whose marks of files cannot be read.
type unreadMarks struct{ c.Library }

func (unreadMarks) NsfwOf(context.Context, []c.FileID) (map[c.FileID]c.FileNsfw, error) {
	return nil, errors.New("the disk is gone")
}

// What cannot be read is hidden: a step whose files' marks fail to read is
// told without their name.
func TestAFileStepWhoseMarksCannotBeReadIsToldWithoutItsName(t *testing.T) {
	t.Parallel()
	r := newHiddenRig(t)
	st := r.moved(t, c.PathChange{Kind: c.PathFile, ID: int64(r.shown), Before: r.at("x.png"), After: r.at("a.png")})
	r.Lib = unreadMarks{r.Lib}
	if out := r.StepOut(tctx, st); out.Args["name"] != "" {
		t.Errorf("told %v", out.Args)
	}
}

// A line of the file log is told without its paths when the file it
// changed is hidden now, though it was not where the line says: the line's
// step knows the row. Another file of the same step keeps its line.
func TestALogLineIsHiddenByTheRowOfItsStep(t *testing.T) {
	t.Parallel()
	r := newHiddenRig(t)
	logs := t.TempDir()
	r.UseFileLog(audit.NewLog(logs), nil, nil)
	st := r.moved(t,
		c.PathChange{Kind: c.PathFile, ID: int64(r.hidden), Before: r.at("one.png"), After: r.at("two.png")},
		c.PathChange{Kind: c.PathFile, ID: int64(r.shown), Before: r.at("three.png"), After: r.at("a.png")})
	at := time.Now().UnixMilli()
	line := func(seq int, from, to string) string {
		return fmt.Sprintf(`{"t":%d,"seq":%d,"phase":"begin","op":"move","from":%q,"to":%q,"by":"ui.move","action":"a1"}`+"\n", at, seq, r.at(from), r.at(to))
	}
	text := line(1, "one.png", "two.png") + line(2, "three.png", "a.png") +
		fmt.Sprintf(`{"t":%d,"seq":3,"op":"step","by":"ui.move","action":"a1","step":%d}`+"\n", at, st.ID)
	must(t, os.WriteFile(filepath.Join(logs, audit.FileName), []byte(text), 0o644))

	page, err := NewFileLogService(r.Undoing).Entries(api.FileLogQuery{})
	must(t, err)
	if len(page.Entries) != 2 {
		t.Fatalf("%d lines, want both", len(page.Entries))
	}
	for _, e := range page.Entries {
		if named := e.From != "" || e.To != ""; named != (e.Seq == 2) {
			t.Errorf("line %d of step %d: from %q to %q", e.Seq, e.Step, e.From, e.To)
		}
	}
}
