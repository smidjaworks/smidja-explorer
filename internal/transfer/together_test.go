package transfer

import (
	"context"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// Folders and files of one name taken to one place in one go.

// both answers every clash of a transfer with Keep both and waits for its end.
func (r *rig) both(id int64) State {
	r.t.Helper()
	s := r.wait(id, func(s State) bool { return ended(s) || asking(s) })
	if asking(s) {
		testkit.Must(r.t, r.e.Answer(context.Background(), id, s.Clash.Seq, KeepBoth, true))
	}
	return r.wait(id, ended)
}

// dirsDone are the folders a transfer says it made or found, below dest.
func (r *rig) dirsDone() (made, there []string) {
	r.lib.mu.Lock()
	defer r.lib.mu.Unlock()
	for _, d := range r.lib.finished {
		if !d.Dir {
			continue
		}
		rel, _ := filepath.Rel(r.dest, d.To)
		if d.There {
			there = append(there, filepath.ToSlash(rel))
		} else {
			made = append(made, filepath.ToSlash(rel))
		}
	}
	return made, there
}

// Two folders of one name become one, by a copy and by a move: a file both
// have is asked about, and nothing is written over.
func TestTwoFoldersOfOneNameBecomeOne(t *testing.T) {
	t.Parallel()
	for _, op := range []Op{Copy, Move} {
		t.Run(string(op), func(t *testing.T) {
			t.Parallel()
			r := newRig(t)
			one, two := filepath.Join(r.src, "a", "set"), filepath.Join(r.src, "b", "set")
			r.put(filepath.Join(one, "f.png"), "one")
			r.put(filepath.Join(one, "deep", "g.png"), "deep one")
			r.put(filepath.Join(two, "f.png"), "two")
			r.put(filepath.Join(two, "deep", "g.png"), "deep two")
			r.put(filepath.Join(two, "only", "h.png"), "h")
			id := r.e.Start(Request{Op: op, Sources: []string{one, two}, Dest: r.dest})
			s := r.wait(id, asking)
			if s.Clash.Name != "g.png" || s.Clash.Dir != "deep" || s.ClashesLeft != 1 {
				t.Errorf("asked %+v, %d left", s.Clash, s.ClashesLeft)
			}
			s = r.both(id)
			if s.Phase != Finished || s.Done != 5 || s.Renamed != 2 || len(s.Failed) != 0 || s.FilesDone != s.Files || s.BytesDone != s.Bytes {
				t.Errorf("at the end: %+v", s)
			}
			if got := names(t, r.dest); got != "set set/deep set/deep/g (2).png set/deep/g.png set/f (2).png set/f.png set/only set/only/h.png" {
				t.Errorf("dest holds %s", got)
			}
			if r.read(filepath.Join(r.dest, "set", "f.png")) != "one" || r.read(filepath.Join(r.dest, "set", "f (2).png")) != "two" {
				t.Error("the files of one name are mixed up")
			}
			if got := names(t, r.src); (op == Move) != (got == "a b") {
				t.Errorf("the sources hold %s", got)
			}
			made, there := r.dirsDone()
			if !slices.Equal(made, []string{"set", "set/deep", "set/only"}) || !slices.Equal(there, []string{"set", "set/deep"}) {
				t.Errorf("made %v, found %v", made, there)
			}
		})
	}
}

// Where names ignore case, two spellings are one folder.
func TestTwoFoldersOfOneNameSpelledApart(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	r := newRig(t)
	one, two := filepath.Join(r.src, "a", "Set"), filepath.Join(r.src, "b", "set")
	r.put(filepath.Join(one, "F.png"), "one")
	r.put(filepath.Join(two, "f.png"), "two")
	s := r.both(r.e.Start(Request{Op: Move, Sources: []string{one, two}, Dest: r.dest}))
	if got := names(t, r.dest); s.Renamed != 1 || len(s.Failed) != 0 || got != "Set Set/F.png Set/f (2).png" {
		t.Errorf("dest holds %s: %+v", got, s)
	}
}

// A file and a folder of one name both arrive, whichever is first, at the
// top and in folders that become one. Folders beside a file become one too.
func TestAFileAndAFolderOfOneName(t *testing.T) {
	t.Parallel()
	for _, op := range []Op{Copy, Move} {
		for _, tc := range []struct {
			name    string
			sources []string
			want    string
		}{
			{"the file first", []string{"a/x", "b/x"}, "x x (2) x (2)/f.png"},
			{"the folder first", []string{"b/x", "a/x"}, "x x (2) x/f.png"},
			{"a file and two folders", []string{"a/x", "b/x", "c/x"}, "x x (2) x (2)/f.png x (2)/g.png"},
			{"a folder has the free name", []string{"a/x", "b/x", "d/x (2)"}, "x x (2) x (2)/h.png x (3) x (3)/f.png"},
			{"a dot in the folder's name", []string{"a/v1.2", "b/v1.2"}, "v1.2 v1.2 (2) v1.2 (2)/f.png"},
			{"a dot, the folder first", []string{"b/v1.2", "a/v1.2"}, "v1 (2).2 v1.2 v1.2/f.png"},
			{"below, the file first", []string{"a/s", "b/s"}, "s s/x s/x (2) s/x (2)/f.png"},
			{"below, the folder first", []string{"b/s", "a/s"}, "s s/x s/x (2) s/x/f.png"},
		} {
			t.Run(string(op)+" "+tc.name, func(t *testing.T) {
				t.Parallel()
				r := newRig(t)
				for _, f := range []string{"a/x", "b/x/f.png", "c/x/g.png", "d/x (2)/h.png", "a/s/x", "b/s/x/f.png", "a/v1.2", "b/v1.2/f.png"} {
					r.put(filepath.Join(r.src, filepath.FromSlash(f)), f)
				}
				var sources []string
				for _, s := range tc.sources {
					sources = append(sources, filepath.Join(r.src, filepath.FromSlash(s)))
				}
				s := r.wait(r.e.Start(Request{Op: op, Sources: sources, Dest: r.dest}), ended)
				if got := names(t, r.dest); got != tc.want || len(s.Failed) != 0 || s.Done != s.Files {
					t.Errorf("dest holds %s, want %s: %+v", got, tc.want, s)
				}
			})
		}
	}
}

// A folder of the same name inside one that goes too goes once, with it or
// before it, and nothing is said to have failed.
func TestAFolderInsideOneOfItsName(t *testing.T) {
	t.Parallel()
	for _, innerFirst := range []bool{false, true} {
		r := newRig(t)
		outer := filepath.Join(r.src, "x")
		inner := filepath.Join(outer, "x")
		r.put(filepath.Join(outer, "f.png"), "outer")
		r.put(filepath.Join(inner, "deep", "g.png"), "inner")
		sources, want := []string{outer, inner}, "x x/f.png x/x x/x/deep x/x/deep/g.png"
		if innerFirst {
			sources, want = []string{inner, outer}, "x x/deep x/deep/g.png x/f.png"
		}
		s := r.wait(r.e.Start(Request{Op: Move, Sources: sources, Dest: r.dest}), ended)
		if got := names(t, r.dest); got != want || len(s.Failed) != 0 || s.Done != 2 || names(t, r.src) != "" {
			t.Errorf("inner first %v: dest holds %s, the source %s: %+v", innerFirst, got, names(t, r.src), s)
		}
	}
}

// A folder that comes to be between the plan and its making is one that was
// there: what the making itself says decides.
func TestAFolderMadeMeanwhileWasThere(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	set := filepath.Join(r.src, "set")
	r.put(filepath.Join(set, "f.png"), "f")
	r.e = New(&meanwhile{Files: r.disk, at: filepath.Join(r.dest, "set")}, c.NewRun(time.Now()), r.lib, func(State) {})
	t.Cleanup(r.e.Close)
	r.wait(r.e.Start(Request{Op: Copy, Sources: []string{set}, Dest: r.dest}), ended)
	if made, there := r.dirsDone(); len(made) != 0 || !slices.Equal(there, []string{"set"}) {
		t.Errorf("made %v, found %v", made, there)
	}
}

// meanwhile makes the folder at at itself just before the app does.
type meanwhile struct {
	c.Files
	at string
}

func (m *meanwhile) MakeDir(ctx context.Context, path string) error {
	if path == m.at {
		if err := m.Files.MakeDir(ctx, path); err != nil {
			return err
		}
	}
	return m.Files.MakeDir(ctx, path)
}
