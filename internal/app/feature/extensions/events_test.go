package extensions

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/base"
	"reflib/internal/extensions"
	"reflib/internal/extensions/exttest"

	c "reflib/internal/contracts"
)

// listened is the rig's fake added, granted its events and switched on,
// its batches sent every every, and the library watched.
func (r *rig) listened(t *testing.T, every time.Duration) (*exttest.Fake, string, *Watched) {
	t.Helper()
	f, id := r.added(t)
	must(t, r.x.Grant(tctx, id, []string{extensions.PermEventsFiles, extensions.PermEventsTags}))
	must(t, r.x.Switch(tctx, id, true))
	r.x.ev.mu.Lock()
	r.x.ev.every = every
	r.x.ev.mu.Unlock()
	w := Watch(r.lib)
	w.Use(r.x)
	return f, id, w
}

// sentEvents are the events the fake got, in order.
func sentEvents(f *exttest.Fake) []eventRequest {
	var out []eventRequest
	for _, req := range f.Requests() {
		if !strings.HasPrefix(req.Path, "/hooks/") || !isEvent(strings.TrimPrefix(req.Path, "/hooks/")) {
			continue
		}
		var env struct {
			Data eventRequest `json:"data"`
		}
		if json.Unmarshal(req.Body, &env) == nil {
			out = append(out, env.Data)
		}
	}
	return out
}

// isEvent says whether hook is an event's, not a command's.
func isEvent(hook string) bool {
	return (strings.HasPrefix(hook, "files.") && hook != extensions.HookFilesCommand) || strings.Contains(hook, "tags.") || strings.HasPrefix(hook, "vocabulary.")
}

// waitEvents waits until the fake got n events.
func waitEvents(t *testing.T, f *exttest.Fake, n int) []eventRequest {
	t.Helper()
	apptest.Eventually(t, "the events", func() bool { return len(sentEvents(f)) >= n })
	return sentEvents(f)
}

// A tag made and confirmed on files is sent as vocabulary.changed, then
// tags.changed, in order with seq 1 and 2, by the owner, with the names.
func TestEventsAreBatchedInOrderWithSeq(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	f, _, w := r.listened(t, 20*time.Millisecond)
	dir := filepath.Join(t.TempDir(), "lib")
	must(t, w.UpsertScan(tctx, dir, []c.ScanEntry{{Name: "a.png", Size: 1}, {Name: "b.png", Size: 2}}))
	d, err := r.lib.DirByPath(tctx, dir)
	must(t, err)
	ids, err := r.lib.QueryIDs(tctx, c.Query{Dirs: []c.DirID{d.ID}})
	must(t, err)
	step, err := r.lib.NewStep(tctx, base.StepOf("tag", len(ids)))
	must(t, err)
	tag, err := w.PutTag(tctx, step, c.Tag{Type: c.TagGeneral, Name: "sleeping"})
	must(t, err)
	must(t, w.SetState(tctx, step, ids, tag, c.TagConfirmed))
	got := waitEvents(t, f, 2)
	if got[0].Event != extensions.EventVocabularyChanged || got[0].Seq != 1 || got[0].By != byOwner || len(got[0].Changes) != 1 {
		t.Errorf("first %+v", got[0])
	}
	tags := got[1]
	if tags.Event != extensions.EventTagsChanged || tags.Seq != 2 || tags.Reset || len(tags.Changes) != 2 {
		t.Fatalf("second %+v", tags)
	}
	ch, _ := tags.Changes[0].(map[string]any)
	if added, _ := ch["added"].([]any); len(added) != 1 || added[0] != "sleeping" {
		t.Errorf("the change %+v", ch)
	}
}

// A batch dropped after its retries leaves a gap in seq, and the next
// batch of its event is a reset.
func TestADroppedBatchMakesTheNextAReset(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.x.Backoff = []time.Duration{time.Millisecond}
	f, _, _ := r.listened(t, 300*time.Millisecond) // the reset waits while the script changes
	f.Script(extensions.EventTagsChanged, exttest.Script{Status: 500})
	r.x.Tell(tctx, []Change{{Event: extensions.EventTagsChanged, Ref: 1, Path: `C:\lib\a.png`, Added: []string{"cat"}}})
	waitEvents(t, f, 2) // the call and its retry
	f.Script(extensions.EventTagsChanged, exttest.Script{Status: 204})
	apptest.Eventually(t, "the reset", func() bool {
		got := sentEvents(f)
		last := got[len(got)-1]
		return last.Seq == 2 && last.Reset && last.Changes == nil
	})
}

// The loop guard: a change made by the extension's own writes (its reply,
// or rl during its call) is not sent back to it; the owner's is.
func TestTheLoopGuardLeavesOutItsOwnWrites(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	f, id, _ := r.listened(t, 20*time.Millisecond)
	own := base.AsExtension(tctx, id, "call-1")
	r.x.Tell(own, []Change{{Event: extensions.EventTagsChanged, Ref: 1, Path: `C:\lib\a.png`, Added: []string{"own"}}})
	r.x.Tell(FromRL(tctx), []Change{{Event: extensions.EventTagsChanged, Ref: 2, Path: `C:\lib\b.png`, Added: []string{"rl"}}})
	waitEvents(t, f, 1)
	time.Sleep(100 * time.Millisecond) // a batch of its own would have come
	got := sentEvents(f)
	if len(got) != 1 || got[0].By != byRL || len(got[0].Changes) != 1 {
		t.Errorf("events %+v", got)
	}
}

// The scope: a file outside it is never named; a move out of it is a
// removal, one into it an addition.
func TestTheScopeDecidesWhatIsNamed(t *testing.T) {
	t.Parallel()
	l := &listener{scope: []string{`C:\lib`}}
	cases := []struct {
		ch   Change
		want string
	}{
		{Change{Event: extensions.EventFilesAdded, Path: `C:\lib\a.png`}, extensions.EventFilesAdded},
		{Change{Event: extensions.EventFilesAdded, Path: `C:\library\a.png`}, ""},
		{Change{Event: extensions.EventFilesMoved, From: `C:\lib\a.png`, Path: `D:\a.png`}, extensions.EventFilesRemoved},
		{Change{Event: extensions.EventFilesMoved, From: `D:\a.png`, Path: `C:\LIB\x\a.png`}, extensions.EventFilesAdded},
		{Change{Event: extensions.EventFilesMoved, From: `D:\a.png`, Path: `D:\b.png`}, ""},
		{Change{Event: extensions.EventVocabularyChanged, Kind: VocabularyMade, Tag: "cat"}, extensions.EventVocabularyChanged},
	}
	for _, tc := range cases {
		got := l.scoped(tc.ch)
		if (tc.want == "") != (len(got) == 0) || (len(got) == 1 && got[0].Event != tc.want) {
			t.Errorf("%+v: %+v", tc.ch, got)
		}
	}
}

// More than 2,000 changes waiting fold into one reset per event.
func TestTooManyChangesFoldIntoAReset(t *testing.T) {
	t.Parallel()
	h := newHub(nil, "", time.Hour)
	for i := range eventCap + 1 {
		h.add(extensions.EventTagsChanged, byOwner, "", tagsChange{Ref: c.FileID(i + 1)})
	}
	h.add(extensions.EventFilesAdded, byScan, "", fileChange{Ref: 1})
	if len(h.queue) != 2 || !h.queue[0].reset || h.queue[0].event != extensions.EventTagsChanged || h.queue[1].reset {
		t.Errorf("queue %+v", h.queue)
	}
	h.close()
}

// The loop guard over a command's replies: the tags its reply writes (and
// the tag it makes) are not sent back to the extension, the owner's later
// write is.
func TestACommandsOwnWritesAreNotSentBack(t *testing.T) {
	t.Parallel()
	r, f, id, files := replyRig(t)
	must(t, r.x.Grant(tctx, id, []string{extensions.PermCommand, extensions.PermSources, "tags.add", extensions.PermEventsTags}))
	r.x.ev.mu.Lock()
	r.x.ev.every = 20 * time.Millisecond
	r.x.ev.mu.Unlock()
	w := Watch(r.lib)
	w.Use(r.x)
	r.x.store = w
	reply(f, `{"tags":{"add":[{"refs":`+refsJSON(files)+`,"names":["dead link"]}]}}`)
	run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: id, Command: "walk", Folder: 1})
	must(t, err)
	if ran := r.ranOf(t, run); ran.Written.Added != len(files) {
		t.Fatalf("ran %+v", ran)
	}
	step, err := r.lib.NewStep(tctx, base.StepOf("tag", 1))
	must(t, err)
	tag, err := w.PutTag(tctx, step, c.Tag{Type: c.TagGeneral, Name: "owner"})
	must(t, err)
	must(t, w.SetState(tctx, step, files[:1], tag, c.TagConfirmed))
	apptest.Eventually(t, "the owner's tags", func() bool {
		return slices.ContainsFunc(sentEvents(f), func(e eventRequest) bool { return e.Event == extensions.EventTagsChanged })
	})
	time.Sleep(100 * time.Millisecond) // a batch of the extension's own would have come
	for _, e := range sentEvents(f) {
		raw, err := json.Marshal(e.Changes)
		must(t, err)
		if e.By != byOwner || strings.Contains(string(raw), "dead link") {
			t.Errorf("sent back: %+v", e)
		}
	}
}
