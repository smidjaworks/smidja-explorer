package app

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/app/feature/browse"
	"reflib/internal/audit"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

// The changes seen outside the app (ADR 0050 §12), from the listing to the
// file log: the app's own change is not recorded again, another
// program's is, one entry per file.
func TestTheFileLogHasWhatAnotherProgramChanged(t *testing.T) {
	t.Parallel()
	_, _, root := newCore(t)
	lg := audit.NewLog(t.TempDir())
	t.Cleanup(func() { _ = lg.Close() })
	files := audit.Wrap(platformtest.NewFake(), lg, audit.Options{})
	core := NewCore(memlib.New(), platformtest.NewFake(), files, aRun())
	core.SeenOutside = lg.Outside
	if err := NewSettingsService(core).AddLibraryDir(root); err != nil {
		t.Fatal(err)
	}
	core.Scans.Wait()
	t.Cleanup(core.Scans.Stop)
	watch := c.WithActor(tctx, c.Actor{By: c.ByWatch, Action: "w1"})

	// The app's own: a file it writes, and one it renames.
	o := openRoot(t, core, root)
	if _, err := browse.NewFileOpsService(core.Browser).Rename(o.rows[0].ID, "pose.png"); err != nil {
		t.Fatal(err)
	}
	made, err := core.Files.CreateNew(core.Owner(c.ByExport), filepath.Join(root, "export.jsonl"))
	must(t, err)
	_, _ = io.WriteString(made, "{}")
	must(t, made.Commit())
	_, err = core.Scan.ScanDir(watch, root)
	must(t, err)
	if got := outsideEntries(t, lg); len(got) != 0 {
		t.Fatalf("the app's own changes are seen as outside: %+v", got)
	}

	// Another program's: a file written beside them.
	must(t, os.WriteFile(filepath.Join(root, "new.png"), []byte("n"), 0o644))
	_, err = core.Scan.ScanDir(watch, root)
	must(t, err)
	got := outsideEntries(t, lg)
	if len(got) != 1 || got[0].Op != c.SeenAppeared || got[0].Path != filepath.Join(root, "new.png") ||
		got[0].By != c.ByOutside || got[0].Seen != c.SeenByWatch {
		t.Errorf("outside: %+v, want new.png appeared", got)
	}
}

// outsideEntries are the file log's entries of the kind outside.
func outsideEntries(t *testing.T, lg *audit.Log) []audit.Entry {
	t.Helper()
	page, err := lg.Entries(audit.Query{Kind: audit.KindOutside})
	must(t, err)
	return page.Entries
}
