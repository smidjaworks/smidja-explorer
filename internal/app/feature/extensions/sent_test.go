package extensions

import (
	"bytes"
	"context"
	"testing"

	"reflib/internal/api"
	"reflib/internal/extensions"
	"reflib/internal/extensions/call"
	"reflib/internal/extensions/exttest"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// Each call says the language the window shows; English when the app does
// not say, or says one the protocol lacks.
func TestACallSaysTheAppsLanguage(t *testing.T) {
	t.Parallel()
	r, f, id := commandRig(t)
	for _, k := range []struct{ shown, want string }{{"", "en"}, {api.LanguageCzech, "cs"}, {"de", "en"}} {
		r.x.Language = nil
		if k.shown != "" {
			r.x.Language = func() string { return k.shown }
		}
		run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: id, Command: "hello"})
		must(t, err)
		r.ranOf(t, run)
		reqs := commandRequests(t, f)
		if got := reqs[len(reqs)-1].Language; got != k.want {
			t.Errorf("shown in %q: the call says %q, want %q", k.shown, got, k.want)
		}
	}
}

// heavy has each file given with a thumbnail that lets one file in a
// request and not two.
func heavy(r *rig) {
	pic := &extensions.Picture{MIME: "image/webp", Width: 1, Height: 1, Data: bytes.Repeat([]byte{1}, call.MaxRequest/2)}
	r.x.Give = func(_ context.Context, _ []c.DirID, _ extensions.Grant, ids []c.FileID) ([]extensions.GivenFile, error) {
		out := make([]extensions.GivenFile, len(ids))
		for i, id := range ids {
			out[i] = extensions.GivenFile{Ref: int64(id), Kind: "image", Thumbnail: pic}
		}
		return out, nil
	}
}

// A folder's batch too large for one request goes in smaller ones, each
// file once; the count the calls say grows with them.
func TestAFolderTooLargeForACallGoesInSmallerOnes(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	r, f, id := commandRig(t)
	heavy(r)
	run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: id, Command: "walk", Folder: 7})
	must(t, err)
	if ran := r.ranOf(t, run); ran.State != api.ExtensionRunDone || ran.Done != 5 || ran.Calls != 5 || ran.Files != 5 {
		t.Fatalf("ran %+v", ran)
	}
	reqs := commandRequests(t, f)
	if len(reqs) != 5 {
		t.Fatalf("%d calls, want 5", len(reqs))
	}
	for i, req := range reqs {
		b := req.Data.Batch
		if b == nil || b.Index != i+1 || b.Count != 5 || len(req.Data.Files) != 1 || req.Data.Files[0].Ref != int64(i+1) {
			t.Errorf("call %d: batch %+v, %d files", i, b, len(req.Data.Files))
		}
	}
}

// A selection too large for one request is refused as that: nothing sent,
// nothing in Sent or the call log, and nothing against the extension.
func TestASelectionTooLargeIsTheAppsFailure(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	r, f, id := commandRig(t)
	heavy(r)
	before := len(r.log.Latest())
	for range failuresAllowed {
		run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: id, Command: "count", Files: []int64{1, 2}})
		must(t, err)
		ran := r.ranOf(t, run)
		if ran.State != api.ExtensionRunFailed || ran.Failure != string(call.KindRequestTooLarge) || ran.Files != 0 {
			t.Fatalf("ran %+v", ran)
		}
	}
	sent, err := r.lib.SentFor(tctx, 1)
	must(t, err)
	if len(commandRequests(t, f)) != 0 || len(sent) != 0 || len(r.log.Latest()) != before {
		t.Errorf("%d requests, Sent %+v, call log %+v", len(commandRequests(t, f)), sent, r.log.Latest())
	}
	e, err := r.lib.Extension(tctx, id)
	must(t, err)
	if v := r.x.View(tctx, e); !v.On || v.Failure != "" {
		t.Errorf("the extension is held to it: on %v, failure %q", v.On, v.Failure)
	}
}

// A background source.find is not tried again with a file that may no
// longer be given: the line passes the file over, and Sent has the try
// that went out.
func TestARetryOfSourceFindStopsForAFileTakenBack(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, extensions.PermClaim, extensions.PermMD5)
	r.fake.Script(extensions.HookSourceFind, exttest.Script{Crash: true})
	r.x.MayGive = func(context.Context, []c.DirID, []c.FileID) (map[c.FileID]bool, error) { return nil, nil }
	e := mustExtension(t, r)
	run := findRun(tctx, e, r.x.manifestOf(e), reasonBackground)
	must(t, r.x.findOne(run, r.files[:1]))
	if n := len(findRequests(r)); n != 1 || run.sent != 0 || run.find.held != 1 {
		t.Errorf("%d tries, sent %d, held %d", n, run.sent, run.find.held)
	}
	sent, err := r.lib.SentFor(tctx, r.files[0])
	must(t, err)
	if len(sent) != 1 {
		t.Errorf("Sent %+v", sent)
	}
}

// Nor is a file.preview.
func TestARetryOfFilePreviewStopsForAFileTakenBack(t *testing.T) {
	t.Parallel()
	r := newPreviewRig(t, exttest.Previewer(), true)
	must(t, r.x.LookAtFormats(tctx))
	must(t, r.x.Switch(tctx, r.id, true))
	r.fake.Script(extensions.HookFilePreview, exttest.Script{Crash: true})
	r.x.MayGive = func(context.Context, []c.DirID, []c.FileID) (map[c.FileID]bool, error) { return nil, nil }
	e, err := r.lib.Extension(tctx, r.id)
	must(t, err)
	m, err := agreedManifest(e)
	must(t, err)
	files, err := r.lib.Files(tctx, r.files[:1])
	must(t, err)
	s := &previewState{plan: linePlan{e: e, m: m}, skip: map[c.FileID]bool{}}
	must(t, r.x.askPreview(tctx, s, files[0]))
	if n := len(r.requests()); n != 1 || !s.skip[r.files[0]] {
		t.Errorf("%d tries, passed over %v", n, s.skip)
	}
}

// What a retry holds may be sent while every permission it was built with
// is granted and the file may be given; an extension that is off refuses
// the retry itself.
func TestWhatARetryMayStillSend(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, extensions.PermClaim, extensions.PermMD5)
	used := grantOf(mustExtension(t, r).Granted)
	still := func(file c.FileID) bool { return r.x.stillSendable(tctx, r.id, used, file) }
	if !still(r.files[0]) || still(r.files[1]) {
		t.Error("the file free may be sent, the one held back may not")
	}
	must(t, r.x.Grant(tctx, r.id, []string{extensions.PermCommand, extensions.PermClaim}))
	if still(r.files[0]) {
		t.Error("sent again with file.md5 taken back")
	}
	must(t, r.x.Switch(tctx, r.id, false))
	if !still(r.files[0]) {
		t.Error("an extension that is off is the retry's own refusal")
	}
}
