package extensions

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/base"
	"reflib/internal/extensions"
	"reflib/internal/extensions/exttest"
	"reflib/internal/library/memlib"
	"reflib/internal/testkit"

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

// waitEvents waits until the fake got n events, as long as a slow call:
// this machine's loopback traffic is inspected and may stall a while.
func waitEvents(t *testing.T, f *exttest.Fake, n int) []eventRequest {
	t.Helper()
	apptest.EventuallyWithin(t, slow, "the events", func() bool { return len(sentEvents(f)) >= n })
	return sentEvents(f)
}

// A tag made and confirmed on files is sent as vocabulary.changed, then
// tags.changed, in order with seq 1 and 2, by the owner, with the names.
func TestEventsAreBatchedInOrderWithSeq(t *testing.T) {
	testkit.Windows(t)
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

// A file's event names it by its library path, from the library folder
// down under its name, as a given file and smidja --json do; the path on
// disk decides the scope only and is never sent.
func TestAFileEventNamesTheLibraryPath(t *testing.T) {
	t.Parallel()
	roots := []c.Dir{{Path: filepath.Join("lib", "Refs"), Name: "Refs"}}
	shown := func(path string) string { return c.LibraryPath(roots, path) }
	at := func(names ...string) string { return filepath.Join(append([]string{"lib", "Refs"}, names...)...) }
	cases := []struct {
		ch   Change
		want string
	}{
		{Change{Event: extensions.EventFilesAdded, Ref: 1, Path: at("anatomy", "a.png")}, `{"ref":1,"path":"Refs/anatomy/a.png"}`},
		{Change{Event: extensions.EventFilesChanged, Ref: 1, Path: at("a.png")}, `{"ref":1,"path":"Refs/a.png"}`},
		{Change{Event: extensions.EventFilesMoved, Ref: 1, From: at("a.png"), Path: at("cats", "b.png")}, `{"ref":1,"from":"Refs/a.png","to":"Refs/cats/b.png"}`},
		{Change{Event: extensions.EventFilesRemoved, Ref: 1, Path: at("a.png"), Trashed: true}, `{"ref":1,"path":"Refs/a.png","trashed":true}`},
	}
	for _, tc := range cases {
		got, err := json.Marshal(payload(tc.ch, shown))
		if err != nil || string(got) != tc.want {
			t.Errorf("%s: %s, %v; want %s", tc.ch.Event, got, err, tc.want)
		}
	}
}

// A new file in a library folder is sent as files.added with its library
// path, read from the library's folders.
func TestANewFileIsSentByItsLibraryPath(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	r := newRig(t)
	f, _, _ := r.listened(t, 20*time.Millisecond)
	dir := filepath.Join(t.TempDir(), "Refs")
	must(t, r.lib.UpsertScan(tctx, dir, []c.ScanEntry{{Name: "x.png", Size: 1}}))
	d, err := r.lib.DirByPath(tctx, dir)
	must(t, err)
	must(t, r.lib.SetLibrary(tctx, d.ID, true))
	r.x.Tell(tctx, []Change{{Event: extensions.EventFilesAdded, Ref: 7, Path: filepath.Join(d.Path, "anatomy", "a.png")}})
	got := waitEvents(t, f, 1)
	ch, _ := got[0].Changes[0].(map[string]any)
	if got[0].Event != extensions.EventFilesAdded || ch["path"] != "Refs/anatomy/a.png" {
		t.Errorf("sent %+v", got[0])
	}
}

// A batch dropped after its retries leaves a gap in seq, and the next
// batch of its event is a reset. The fake fails every call, so the first
// reset it is sent comes after the dropped batch whatever the timing.
func TestADroppedBatchMakesTheNextAReset(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	r := newRig(t)
	f, _, _ := r.listened(t, 20*time.Millisecond)
	f.Script(extensions.EventTagsChanged, exttest.Script{Status: 500})
	r.x.Tell(tctx, []Change{{Event: extensions.EventTagsChanged, Ref: 1, Path: `C:\lib\a.png`, Added: []TagNamed{{1, "cat"}}}})
	apptest.EventuallyWithin(t, slow, "the reset", func() bool {
		return slices.ContainsFunc(sentEvents(f), func(e eventRequest) bool { return e.Reset })
	})
	got := sentEvents(f)
	first := slices.IndexFunc(got, func(e eventRequest) bool { return e.Reset })
	if first != 2 || got[0].Seq != 1 || got[1].Seq != 1 || len(got[0].Changes) != 1 {
		t.Fatalf("before the reset %+v", got[:first])
	}
	if reset := got[first]; reset.Seq != 2 || reset.Changes != nil {
		t.Errorf("the reset %+v", reset)
	}
}

// The loop guard: a change made by the extension's own writes (its reply,
// or smidja during its call) is not sent back to it; the owner's is.
func TestTheLoopGuardLeavesOutItsOwnWrites(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	r := newRig(t)
	f, id, _ := r.listened(t, 20*time.Millisecond)
	own := base.AsExtension(tctx, id, "call-1")
	r.x.Tell(own, []Change{{Event: extensions.EventTagsChanged, Ref: 1, Path: `C:\lib\a.png`, Added: []TagNamed{{1, "own"}}}})
	r.x.Tell(FromCLI(tctx), []Change{{Event: extensions.EventTagsChanged, Ref: 2, Path: `C:\lib\b.png`, Added: []TagNamed{{1, "hands"}}}})
	// The owner's change after them: sent in order, it comes after any
	// batch of its own would have.
	r.x.Tell(tctx, []Change{{Event: extensions.EventTagsChanged, Ref: 3, Path: `C:\lib\c.png`, Added: []TagNamed{{1, "owner"}}}})
	got := waitEvents(t, f, 2)
	if len(got) != 2 || got[0].By != byCLI || len(got[0].Changes) != 1 || got[1].By != byOwner {
		t.Errorf("events %+v", got)
	}
}

// The scope: a file outside it is never named; a move out of it is a
// removal, one into it an addition.
func TestTheScopeDecidesWhatIsNamed(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	see := sight{dirs: []string{`C:\lib`}}
	cases := []struct {
		ch   Change
		want string
	}{
		{Change{Event: extensions.EventFilesAdded, Path: `C:\lib\a.png`}, extensions.EventFilesAdded},
		{Change{Event: extensions.EventFilesAdded, Path: `C:\library\a.png`}, ""},
		{Change{Event: extensions.EventFilesMoved, From: `C:\lib\a.png`, Path: `D:\a.png`}, extensions.EventFilesRemoved},
		{Change{Event: extensions.EventFilesMoved, From: `D:\a.png`, Path: `C:\LIB\x\a.png`}, extensions.EventFilesAdded},
		{Change{Event: extensions.EventFilesMoved, From: `D:\a.png`, Path: `D:\b.png`}, ""},
		{Change{Event: extensions.EventVocabularyChanged, Kind: VocabularyMade, Tag: TagNamed{1, "cat"}}, extensions.EventVocabularyChanged},
	}
	for _, tc := range cases {
		got, ok := see.of(tc.ch)
		if (tc.want == "") == ok || (ok && got.Event != tc.want) {
			t.Errorf("%+v: %+v", tc.ch, got)
		}
	}
}

// More than 2,000 changes waiting fold into one reset per event.
func TestTooManyChangesFoldIntoAReset(t *testing.T) {
	t.Parallel()
	h := newHub(nil, "", time.Hour)
	for i := range eventCap + 1 {
		h.add(Change{Event: extensions.EventTagsChanged}, byOwner, "", tagsChange{Ref: c.FileID(i + 1)})
	}
	h.add(Change{Event: extensions.EventFilesAdded}, byScan, "", fileChange{Ref: 1})
	if len(h.queue) != 2 || !h.queue[0].reset || h.queue[0].event != extensions.EventTagsChanged || h.queue[1].reset {
		t.Errorf("queue %+v", h.queue)
	}
	h.close()
}

// The loop guard over a command's replies: the tags its reply writes (and
// the tag it makes) are not sent back to the extension, the owner's later
// write is.
func TestACommandsOwnWritesAreNotSentBack(t *testing.T) {
	testkit.Windows(t)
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
	apptest.EventuallyWithin(t, slow, "the owner's tags", func() bool {
		return slices.ContainsFunc(sentEvents(f), func(e eventRequest) bool { return e.Event == extensions.EventTagsChanged })
	})
	// The owner's write came after the run's: in order, a batch of the
	// extension's own would have come before it.
	for _, e := range sentEvents(f) {
		raw, err := json.Marshal(e.Changes)
		must(t, err)
		if e.By != byOwner || strings.Contains(string(raw), "dead link") {
			t.Errorf("sent back: %+v", e)
		}
	}
}

// After the quit nothing is told and no tool starts: a write then reads
// no extension, and Launch refuses.
func TestNothingIsToldAfterTheQuit(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	_, id, _ := r.listened(t, 20*time.Millisecond)
	tools := r.x.UseTools()
	if !r.x.Listening(tctx, extensions.EventTagsChanged) {
		t.Fatal("not listening before the quit")
	}
	r.x.Job().Stop()
	r.x.changed(nil) // a change of the extensions after the quit
	if r.x.Listening(tctx, extensions.EventTagsChanged) {
		t.Error("listening after the quit")
	}
	r.x.Tell(tctx, []Change{{Event: extensions.EventTagsChanged, Ref: 1, Path: `C:\lib\a.png`, Added: []TagNamed{{1, "late"}}}})
	r.x.ev.mu.Lock()
	n := len(r.x.ev.all)
	r.x.ev.mu.Unlock()
	if n != 0 {
		t.Errorf("%d listeners built after the quit", n)
	}
	e, err := r.lib.Extension(tctx, id)
	must(t, err)
	if _, err := tools.Launch(tctx, e); reason(err) != api.ReasonExtensionOff {
		t.Errorf("a launch after the quit: %v", err)
	}
}

// countingLib counts the reads of the whole vocabulary.
type countingLib struct {
	*memlib.Library
	whole atomic.Int32
}

func (l *countingLib) Tags(ctx context.Context, t c.TagType) ([]c.Tag, error) {
	l.whole.Add(1)
	return l.Library.Tags(ctx, t)
}

// A tag write reads only the tags and files it changed, never the whole
// vocabulary; a tag made again is no change, one renamed is.
func TestATagWriteReadsOnlyWhatItChanged(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	f, _, _ := r.listened(t, 20*time.Millisecond)
	lib := &countingLib{Library: r.lib}
	w := Watch(lib)
	w.Use(r.x)
	dir := filepath.Join(t.TempDir(), "lib")
	must(t, w.UpsertScan(tctx, dir, []c.ScanEntry{{Name: "a.png", Size: 1}}))
	d, err := r.lib.DirByPath(tctx, dir)
	must(t, err)
	ids, err := r.lib.QueryIDs(tctx, c.Query{Dirs: []c.DirID{d.ID}})
	must(t, err)
	step, err := r.lib.NewStep(tctx, base.StepOf("tag", 1))
	must(t, err)
	tag, err := w.PutTag(tctx, step, c.Tag{Type: c.TagGeneral, Name: "cat"})
	must(t, err)
	_, err = w.PutTag(tctx, step, c.Tag{Type: c.TagGeneral, Name: "Cat"}) // made again: no change
	must(t, err)
	must(t, w.SetState(tctx, step, ids, tag, c.TagConfirmed))
	_, err = w.PutTag(tctx, step, c.Tag{ID: tag, Type: c.TagGeneral, Name: "kitten"})
	must(t, err)
	got := waitEvents(t, f, 3)
	if n := lib.whole.Load(); n != 0 {
		t.Errorf("the whole vocabulary read %d times", n)
	}
	if p := w.paths(tctx, ids); p[ids[0]] != filepath.Join(dir, "a.png") {
		t.Errorf("paths %v", p)
	}
	made, tags, renamed := got[0], got[1], got[2]
	if made.Event != extensions.EventVocabularyChanged || len(made.Changes) != 1 || tags.Event != extensions.EventTagsChanged || len(tags.Changes) != 1 {
		t.Fatalf("events %+v", got)
	}
	ch, _ := tags.Changes[0].(map[string]any)
	if added, _ := ch["added"].([]any); len(added) != 1 || added[0] != "cat" {
		t.Errorf("the tags' change %+v", ch)
	}
	if ch, _ := renamed.Changes[0].(map[string]any); ch["kind"] != VocabularyRenamed || ch["to"] != "kitten" {
		t.Errorf("the rename %+v", renamed)
	}
}

// twinLib finds a twin for every file claimed.
type twinLib struct{ *memlib.Library }

func (twinLib) ClaimNew(context.Context, c.FileID) ([]c.File, error) { return []c.File{{ID: 99}}, nil }

// A new file kept for its MD5 is let go when it may be a file that went,
// and when it is removed.
func TestNewFilesAreNotKeptForever(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	w := Watch(twinLib{r.lib})
	w.keepFresh(1)
	w.keepFresh(2)
	_, err := w.ClaimNew(tctx, 1)
	must(t, err)
	must(t, w.MarkMissing(tctx, []c.FileID{2}))
	if len(w.fresh) != 0 {
		t.Errorf("kept %v", w.fresh)
	}
}

// A listener whose call is refused before it is sent (its runtime gone)
// drops what waits: its runtime is not checked again at every flush.
func TestARefusedEventCallDropsWhatWaits(t *testing.T) {
	t.Parallel()
	r, id := newToolRig(t, exeRun())
	must(t, r.x.Grant(tctx, id, []string{extensions.PermEventsTags}))
	r.x.ev.mu.Lock()
	r.x.ev.every = 10 * time.Millisecond
	r.x.ev.mu.Unlock()
	r.plat.mu.Lock()
	r.plat.missing = true
	r.plat.mu.Unlock()
	r.x.Tell(tctx, []Change{{Event: extensions.EventTagsChanged, Ref: 1, Path: `C:\lib\a.png`, Added: []TagNamed{{1, "cat"}}}})
	needs := func() bool {
		var reach string
		r.x.with(id, func(h *held) { reach = h.reach })
		return reach == api.ExtensionNeedsRuntime
	}
	apptest.EventuallyWithin(t, slow, "the runtime refused", needs)
	looked := r.plat.looks()
	// Nothing waits and no flush is due: none will look for the runtime.
	apptest.EventuallyWithin(t, slow, "the hubs quiet", func() bool { return hubsQuiet(r.x) })
	if again := r.plat.looks(); again != looked {
		t.Errorf("the runtime looked for %d times more after the refusal", again-looked)
	}
}

// hubsQuiet says whether no hub of x has a change waiting or a flush due
// or running.
func hubsQuiet(x *Extensions) bool {
	x.ev.mu.Lock()
	hubs := make([]*hub, 0, len(x.ev.all))
	for _, l := range x.ev.all {
		hubs = append(hubs, l.hub)
	}
	x.ev.mu.Unlock()
	for _, h := range hubs {
		h.mu.Lock()
		busy := len(h.queue) > 0 || h.timer != nil || h.sending
		h.mu.Unlock()
		if busy {
			return false
		}
	}
	return true
}

// Flushes that fail in a row wait longer, doubling up to a minute; one
// that works waits as before.
func TestFailedFlushesBackOff(t *testing.T) {
	t.Parallel()
	h := newHub(nil, "", time.Second)
	for failed, want := range map[int]time.Duration{0: time.Second, 1: 2 * time.Second, 3: 8 * time.Second, 6: time.Minute, 1000: time.Minute} {
		h.failed = failed
		if got := h.wait(); got != want {
			t.Errorf("after %d failures: %v, want %v", failed, got, want)
		}
	}
	h.close()
}

// A flush under way when the hub closes leaves nothing to send: no timer
// is armed again.
func TestAClosedHubIsNotArmedAgain(t *testing.T) {
	t.Parallel()
	h := newHub(nil, "", time.Hour)
	h.add(Change{Event: extensions.EventTagsChanged}, byOwner, "", tagsChange{Ref: 1})
	h.close()
	h.mu.Lock()
	h.queue = []*batch{{event: extensions.EventTagsChanged}}
	h.schedule()
	armed := h.timer != nil
	h.mu.Unlock()
	if armed {
		t.Error("a closed hub armed its timer")
	}
}
