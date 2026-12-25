package extensions

import (
	"context"
	"encoding/json"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/job"
	"reflib/internal/extensions"
	"reflib/internal/extensions/call"
	"reflib/internal/extensions/exttest"

	c "reflib/internal/contracts"
)

// findRig is the rig with the fake serving Find source online, granted
// what is given, on; three files in the library, the second held back by the
// never-send rules; and the files whose sources were read again.
type findRig struct {
	*rig
	fake   *exttest.Fake
	id     string
	files  []c.FileID
	mu     sync.Mutex
	reread []c.FileID
	watch  *lineWatch // what the background lines did (newBackgroundRig)
}

func newFindRig(t *testing.T, granted ...string) *findRig {
	t.Helper()
	r := newRig(t)
	r.x.b.Jobs = job.NewJobBoard(r.lib)
	m := manifest()
	m.Permissions = append(m.Permissions, extensions.PermMD5, extensions.PermThumbnail)
	en := func(s string) extensions.Localised { return extensions.Localised{Text: map[string]string{"en": s}} }
	m.Commands = []extensions.Command{{ID: "find", Scope: extensions.ScopeFiles, Label: en("Find source online"), Max: 2, Hook: extensions.HookSourceFind}}
	fake, address := r.served(t, m)
	e, err := r.x.AddAddress(tctx, address)
	must(t, err)
	must(t, r.x.Grant(tctx, e.ID, granted))
	must(t, r.x.Switch(tctx, e.ID, true))
	fr := &findRig{rig: r, fake: fake, id: e.ID, files: libraryFiles(t, r)}
	held := fr.files[1]
	r.x.Give = func(_ context.Context, _ []c.DirID, g extensions.Grant, ids []c.FileID) ([]extensions.GivenFile, error) {
		out := []extensions.GivenFile{}
		for _, id := range ids {
			if id == held {
				out = append(out, extensions.GivenFile{Ref: int64(id), Kind: "image", Held: true})
				continue
			}
			f := extensions.GivenFile{
				Ref: int64(id), Path: "Refs/a.png", Name: "a.png", Folder: "Refs", Kind: "image", Size: 1,
				MD5: "9e107d9d372bb6826bd81d3542a419d6", Thumbnail: &extensions.Picture{MIME: "image/webp", Width: 1, Height: 1, Data: []byte{1}},
			}
			out = append(out, extensions.Give(f, g))
		}
		return out, nil
	}
	r.x.Reread = func(_ context.Context, files []c.FileID) {
		fr.mu.Lock()
		defer fr.mu.Unlock()
		fr.reread = append(fr.reread, files...)
	}
	return fr
}

// libraryFiles are three files in a library folder of the rig's library.
func libraryFiles(t *testing.T, r *rig) []c.FileID {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "Refs")
	at := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	must(t, r.lib.UpsertScan(tctx, dir, []c.ScanEntry{
		{Name: "a.png", Size: 1, ModifiedAt: at}, {Name: "b.png", Size: 1, ModifiedAt: at}, {Name: "c.png", Size: 1, ModifiedAt: at},
	}))
	d, err := r.lib.EnsureDir(tctx, dir)
	must(t, err)
	ids, err := r.lib.QueryIDs(tctx, c.Query{Dirs: []c.DirID{d.ID}, Order: []c.SortBy{{Key: c.SortName, Ascending: true}}})
	must(t, err)
	return ids
}

// Find source online is listed with its hook; run on two files it asks
// the tool about the one not held back, with the parts granted alone;
// the claims are kept, written as the extension's evidence, given to Sent,
// and the file's sources read again.
func TestFindSourceKeepsTheClaims(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, extensions.PermClaim, extensions.PermMD5)
	got, err := r.x.Commands(tctx)
	must(t, err)
	if len(got) != 1 || got[0].ID != "find" || got[0].Hook != extensions.HookSourceFind {
		t.Fatalf("commands %+v", got)
	}
	asked, held := r.files[0], r.files[1]
	run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: r.id, Command: "find", Files: []int64{int64(asked), int64(held)}})
	must(t, err)
	ran := r.ranOf(t, run)
	if ran.State != api.ExtensionRunDone || ran.Done != 2 || ran.Calls != 2 || ran.Files != 1 || ran.Written.Claims != 1 {
		t.Fatalf("ran %+v", ran)
	}
	checkKept(t, r, asked, held)
	checkSent(t, r, asked, held)
	if !slices.Equal(r.reread, []c.FileID{asked}) {
		t.Errorf("read again %v", r.reread)
	}
	if lines := r.log.Latest(); len(lines) == 0 || lines[0].Hook != extensions.HookSourceFind || lines[0].Files != 1 {
		t.Errorf("call log %+v", lines)
	}
}

// failsFor has the fake answer s about the files of bad, and its default
// about the others: the script is set as each file is given.
func (r *findRig) failsFor(s exttest.Script, bad ...c.FileID) {
	give := r.x.Give
	r.x.Give = func(ctx context.Context, scope []c.DirID, g extensions.Grant, ids []c.FileID) ([]extensions.GivenFile, error) {
		now := exttest.Script{}
		if slices.ContainsFunc(ids, func(id c.FileID) bool { return slices.Contains(bad, id) }) {
			now = s
		}
		r.fake.Script(extensions.HookSourceFind, now)
		return give(ctx, scope, g, ids)
	}
}

// A file the tool fails at is passed over and counted, the ones after it
// still asked about; failing at every file, or saying it is unavailable, the
// run failed.
func TestAFailureOfOneFileDoesNotEndTheRun(t *testing.T) {
	t.Parallel()
	junk := exttest.Script{Reply: []byte(`{"protocol":1,"ok":{"claims":"none"}}`)}
	away := exttest.Script{Reply: []byte(`{"protocol":1,"error":{"code":"unavailable","message":"The site is down."}}`)}
	for name, tc := range map[string]struct {
		script exttest.Script
		both   bool
		want   api.ExtensionRan
		asked  int
	}{
		"one file":    {junk, false, api.ExtensionRan{State: api.ExtensionRunDone, Done: 2, Failed: 1, Written: api.ExtensionWritten{Claims: 1}}, 2},
		"every file":  {junk, true, api.ExtensionRan{State: api.ExtensionRunFailed, Done: 2, Failed: 2, Failure: string(call.KindInvalid)}, 2},
		"unavailable": {away, false, api.ExtensionRan{State: api.ExtensionRunFailed, Failure: string(call.KindError)}, 1},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newFindRig(t, extensions.PermCommand, extensions.PermClaim)
			first, second := r.files[0], r.files[2]
			bad := []c.FileID{first}
			if tc.both {
				bad = append(bad, second)
			}
			r.failsFor(tc.script, bad...)
			run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: r.id, Command: "find", Files: []int64{int64(first), int64(second)}})
			must(t, err)
			ran := r.ranOf(t, run)
			if ran.State != tc.want.State || ran.Done != tc.want.Done || ran.Failed != tc.want.Failed ||
				ran.Failure != tc.want.Failure || ran.Written.Claims != tc.want.Written.Claims {
				t.Errorf("ran %+v, want %+v", ran, tc.want)
			}
			if n := len(findRequests(r)); n != tc.asked {
				t.Errorf("%d files asked about, want %d", n, tc.asked)
			}
		})
	}
}

// checkKept: the result of asked is kept with the version that answered,
// its evidence written, and the sources read it as an extra claim; held
// has none.
func checkKept(t *testing.T, r *findRig, asked, held c.FileID) {
	t.Helper()
	results, err := r.lib.ExtensionResultsFor(tctx, []c.FileID{asked, held})
	must(t, err)
	if len(results) != 1 || len(results[asked]) != 1 || results[asked][0].Version != "1.0.0" {
		t.Fatalf("results %+v", results)
	}
	var rep extensions.SourceFindReply
	must(t, json.Unmarshal(results[asked][0].Payload, &rep))
	if len(rep.Claims) != 1 || rep.Claims[0].PostURL != "https://example.org/post/1" {
		t.Errorf("kept %+v", rep)
	}
	ev, err := r.lib.EvidenceOf(tctx, c.ProducerExtension, []c.FileID{asked})
	must(t, err)
	if len(ev[asked]) != 1 || ev[asked][0].Model != r.id+"@1.0.0" {
		t.Errorf("evidence %+v", ev)
	}
	extra, err := r.x.Extra(tctx, []c.FileID{asked, held})
	must(t, err)
	if len(extra) != 1 || len(extra[asked]) != 1 || extra[asked][0].Claims[0].Artist != "generated" {
		t.Errorf("extra %+v", extra)
	}
}

// checkSent: Sent says what asked was given (no thumbnail: not granted);
// held was not sent.
func checkSent(t *testing.T, r *findRig, asked, held c.FileID) {
	t.Helper()
	sent, err := r.lib.SentFor(tctx, asked)
	must(t, err)
	if len(sent) != 1 || sent[0].Producer != c.ProducerExtension || sent[0].Host != r.id || sent[0].What != "facts,md5" {
		t.Errorf("sent %+v", sent)
	}
	if sent, _ := r.lib.SentFor(tctx, held); len(sent) != 0 {
		t.Errorf("a file held back was sent: %+v", sent)
	}
}

// Without sources.claim Find source online is refused, naming it; removed
// with what it found, its evidence goes and the files are read again.
func TestFindSourceDeniedAndForgotten(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand)
	_, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: r.id, Command: "find", Files: []int64{int64(r.files[0])}})
	if reason(err) != api.ReasonExtensionDenied || apptest.Value(err, "permission") != extensions.PermClaim {
		t.Fatalf("not granted sources.claim: %v", err)
	}
	must(t, r.x.Grant(tctx, r.id, []string{extensions.PermCommand, extensions.PermClaim}))
	run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: r.id, Command: "find", Files: []int64{int64(r.files[0])}})
	must(t, err)
	r.ranOf(t, run)
	must(t, r.x.Remove(tctx, r.id, true))
	ev, err := r.lib.EvidenceOf(tctx, c.ProducerExtension, r.files)
	must(t, err)
	if len(ev) != 0 || len(r.reread) != 2 {
		t.Errorf("after Remove: evidence %+v, read again %v", ev, r.reread)
	}
}

func TestCheckClaims(t *testing.T) {
	t.Parallel()
	in := []extensions.Claim{
		{Site: "pixiv", Confidence: 0.5},
		{PostURL: "javascript:alert(1)", Confidence: 0.5},
		{Artist: "a", Confidence: 2},
		{Confidence: 0.5, Names: []extensions.ClaimName{{Name: " "}}},
	}
	for range 30 {
		in = append(in, extensions.Claim{PostURL: "https://www.pixiv.net/artworks/1", Confidence: 0.1})
	}
	out := checkClaims(in)
	if len(out) != mostClaims || out[0].Site != "pixiv" {
		t.Errorf("checked %+v", out)
	}
	cl := claimOf(extensions.Claim{
		PostURL: "https://www.pixiv.net/artworks/1", Artist: "ink", Confidence: 0.6,
		Names: []extensions.ClaimName{{Name: "Saber", Role: "character"}},
	})
	if cl.Site != "pixiv" || len(cl.Names) != 2 || cl.Names[0].Kind != c.TagArtist || cl.Names[1].Kind != c.TagCharacter {
		t.Errorf("claim %+v", cl)
	}
}
