package extensions

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/job"
	"reflib/internal/extensions"
	"reflib/internal/extensions/exttest"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// commandManifest is the fake's manifest with a command of each scope, a
// folder's of two files a call, and one that asks first.
func commandManifest() extensions.Manifest {
	m := manifest()
	m.Permissions = append(m.Permissions, extensions.PermSources, "tags.add")
	m.Tags = []extensions.DeclaredTag{{Name: "dead link", Kind: "meta"}}
	en := func(s string) extensions.Localised { return extensions.Localised{Text: map[string]string{"en": s}} }
	m.Commands = []extensions.Command{
		{ID: "count", Scope: extensions.ScopeFiles, Label: en("Count"), Max: 3},
		{ID: "walk", Scope: extensions.ScopeFolder, Label: en("Walk"), Max: 2},
		{ID: "hello", Scope: extensions.ScopeApp, Label: en("Hello")},
		{ID: "ask", Scope: extensions.ScopeFiles, Label: en("Ask"), Ask: json.RawMessage(`{"type":"form","id":"f","fields":[{"name":"n","kind":"text","label":"N"}]}`)},
	}
	return m
}

// commandRig is the rig with the command fake added, granted and on, a
// Queue board, and files given as their refs.
func commandRig(t *testing.T) (*rig, *exttest.Fake, string) {
	t.Helper()
	r := newRig(t)
	r.x.b.Jobs = job.NewJobBoard(r.lib)
	f, address := r.served(t, commandManifest())
	e, err := r.x.AddAddress(tctx, address)
	must(t, err)
	must(t, r.x.Grant(tctx, e.ID, []string{extensions.PermCommand, extensions.PermSources, "tags.add"}))
	must(t, r.x.Switch(tctx, e.ID, true))
	r.x.Give = func(_ context.Context, _ []c.DirID, g extensions.Grant, ids []c.FileID) ([]extensions.GivenFile, error) {
		out := []extensions.GivenFile{}
		for _, id := range ids {
			out = append(out, extensions.Give(extensions.GivenFile{Ref: int64(id), Path: "Refs/f.png", Name: "f.png", Folder: "Refs", Kind: "image", Size: 1}, g))
		}
		return out, nil
	}
	r.x.FolderFiles = func(context.Context, []c.DirID, c.DirID) (extensions.Folder, []c.FileID, error) {
		return extensions.Folder{Path: "Refs", Name: "Refs", Files: 5}, []c.FileID{1, 2, 3, 4, 5}, nil
	}
	return r, f, e.ID
}

// ranOf waits for the run's end and gives how it ended.
func (r *rig) ranOf(t *testing.T, run string) api.ExtensionRan {
	t.Helper()
	var out api.ExtensionRan
	apptest.EventuallyWithin(t, slow, "the run's end", func() bool {
		for _, ev := range r.events.All(api.EvExtensionRan) {
			if ran, ok := ev.(api.ExtensionRan); ok && ran.Run == run {
				out = ran
				return true
			}
		}
		return false
	})
	return out
}

// commandRequests are the files.command requests the fake got.
func commandRequests(t *testing.T, f *exttest.Fake) []extensions.Request[extensions.FilesCommandRequest] {
	t.Helper()
	var out []extensions.Request[extensions.FilesCommandRequest]
	for _, req := range f.Requests() {
		if req.Path == "/hooks/"+extensions.HookFilesCommand {
			var got extensions.Request[extensions.FilesCommandRequest]
			must(t, json.Unmarshal(req.Body, &got))
			out = append(out, got)
		}
	}
	return out
}

// The feed lists an extension's files.command commands while it is on
// and granted ui.command, and goes with it.
func TestTheCommandsComeAndGoWithTheExtension(t *testing.T) {
	t.Parallel()
	r, _, id := commandRig(t)
	got, err := r.x.Commands(tctx)
	must(t, err)
	ids := []string{}
	for _, e := range got {
		ids = append(ids, e.ID)
	}
	if !slices.Equal(ids, []string{"count", "walk", "hello", "ask"}) || got[0].Label["en"] != "Count" || got[0].Max != 3 ||
		got[1].Max != 2 || got[2].Max != extensions.BatchDefault || !got[3].Asks || got[0].Extension != id {
		t.Fatalf("commands %+v", got)
	}
	must(t, r.x.Switch(tctx, id, false))
	if got, _ := r.x.Commands(tctx); len(got) != 0 {
		t.Errorf("commands of an extension off: %+v", got)
	}
}

// A selection is one call with its files; past max it is refused, and a
// command that asks first waits for the forms.
func TestACommandOnASelectionIsOneCall(t *testing.T) {
	t.Parallel()
	r, f, id := commandRig(t)
	_, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: id, Command: "count", Files: []int64{1, 2, 3, 4}})
	if reason(err) != api.ReasonExtensionTooMany || apptest.Value(err, "max") != "3" {
		t.Errorf("four files to a command of three: %v", err)
	}
	if _, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: id, Command: "ask", Files: []int64{1}}); reason(err) != api.ReasonExtensionNeedsNewer {
		t.Errorf("a command that asks: %v", err)
	}
	run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: id, Command: "count", Files: []int64{1, 2, 2}, Search: "cat"})
	must(t, err)
	ran := r.ranOf(t, run)
	reqs := commandRequests(t, f)
	if ran.State != api.ExtensionRunDone || ran.Toast != "Done." || ran.Calls != 1 || len(reqs) != 1 {
		t.Fatalf("ran %+v, %d requests", ran, len(reqs))
	}
	d := reqs[0].Data
	if d.Scope != "files" || len(d.Files) != 2 || d.Batch != nil || d.Search != "cat" {
		t.Errorf("request %+v", d)
	}
}

// A folder goes in batches of the command's max, one call after another,
// each with the folder and the same run; the Queue's line counts them.
func TestAFolderGoesInBatches(t *testing.T) {
	t.Parallel()
	r, f, id := commandRig(t)
	run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: id, Command: "walk", Folder: 7})
	must(t, err)
	if ran := r.ranOf(t, run); ran.State != api.ExtensionRunDone || ran.Done != 3 || ran.Files != 5 {
		t.Fatalf("ran %+v", ran)
	}
	reqs := commandRequests(t, f)
	if len(reqs) != 3 {
		t.Fatalf("%d calls", len(reqs))
	}
	for i, req := range reqs {
		b := req.Data.Batch
		if b == nil || b.Run != run || b.Index != i+1 || b.Count != 3 || req.Data.Folder == nil || req.Data.Folder.Path != "Refs" {
			t.Errorf("call %d: %+v", i, req.Data)
		}
	}
	if len(reqs[2].Data.Files) != 1 || reqs[2].Data.Files[0].Ref != 5 {
		t.Errorf("the last batch %+v", reqs[2].Data.Files)
	}
	line := r.x.b.Jobs.Line(api.JobExtension, runKey(id, "walk")).Snapshot()
	if line.Done != 3 || line.Total != 3 || line.State != api.JobIdle {
		t.Errorf("line %+v", line)
	}
}

// The tool's streamed progress is on the run's line while it runs.
func TestACommandsProgressIsOnItsLine(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	r, f, id := commandRig(t)
	f.Script(extensions.HookFilesCommand, exttest.Script{
		Progress: []extensions.ProgressState{{Done: 1, Total: 3, Text: "1 of 3"}, {Done: 2, Total: 3, Text: "2 of 3"}, {Done: 3, Total: 3, Text: "3 of 3"}},
		Every:    300 * time.Millisecond,
	})
	run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: id, Command: "hello"})
	must(t, err)
	line := r.x.b.Jobs.Line(api.JobExtension, runKey(id, "hello"))
	apptest.EventuallyWithin(t, slow, "the tool's progress", func() bool {
		now := line.Snapshot().Now
		return now.Code == api.NowExtension && now.Count == 3 && now.Path != ""
	})
	r.ranOf(t, run)
}

// Cancel ends the call under way; nothing more is sent, and another run of
// the same command is refused while one runs.
func TestCancelStopsARun(t *testing.T) {
	t.Parallel()
	r, f, id := commandRig(t)
	f.Script(extensions.HookFilesCommand, exttest.Script{Delay: slow})
	run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: id, Command: "walk", Folder: 7})
	must(t, err)
	apptest.EventuallyWithin(t, slow, "the first call", func() bool { return len(commandRequests(t, f)) == 1 })
	if _, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: id, Command: "walk", Folder: 7}); reason(err) != api.ReasonExtensionCommandRunning {
		t.Errorf("a second run at once: %v", err)
	}
	must(t, r.x.CancelCommand(id, "walk"))
	ran := r.ranOf(t, run)
	if ran.State != api.ExtensionRunCancelled || ran.Done != 0 || len(commandRequests(t, f)) != 1 {
		t.Errorf("ran %+v after %d calls", ran, len(commandRequests(t, f)))
	}
}
