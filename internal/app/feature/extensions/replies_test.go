package extensions

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/extensions"
	"reflib/internal/extensions/call"
	"reflib/internal/extensions/exttest"

	c "reflib/internal/contracts"
)

// replyRig is the command rig over five files of the library, a folder
// command giving them two a call.
func replyRig(t *testing.T) (*rig, *exttest.Fake, string, []c.FileID) {
	t.Helper()
	r, f, id := commandRig(t)
	dir := filepath.Join(t.TempDir(), "Refs")
	entries := []c.ScanEntry{}
	for _, n := range []string{"a", "b", "c", "d", "e"} {
		entries = append(entries, c.ScanEntry{Name: n + ".png", Kind: c.KindImage, Size: 1})
	}
	must(t, r.lib.UpsertScan(tctx, dir, entries))
	d, err := r.lib.DirByPath(tctx, dir)
	must(t, err)
	files := apptest.IDsIn(t, r.lib, d.ID)
	r.x.FolderFiles = func(context.Context, []c.DirID, c.DirID) (extensions.Folder, []c.FileID, error) {
		return extensions.Folder{Path: "Refs", Name: "Refs", Files: len(files)}, files, nil
	}
	return r, f, id, files
}

// reply scripts the fake's files.command to answer ok.
func reply(f *exttest.Fake, ok string) {
	f.Script(extensions.HookFilesCommand, exttest.Script{Reply: []byte(`{"protocol":1,"ok":` + ok + `}`)})
}

// refsJSON are files as a JSON list of refs.
func refsJSON(files []c.FileID) string {
	parts := make([]string, len(files))
	for i, f := range files {
		parts[i] = itoa(int(f))
	}
	return "[" + strings.Join(parts, ",") + "]"
}

// tagged are the files a tag of name is confirmed on, and whether the
// library has the tag.
func tagged(t *testing.T, r *rig, name string, files []c.FileID) ([]c.FileID, bool) {
	t.Helper()
	tags, err := r.lib.Tags(tctx, "")
	must(t, err)
	i := slices.IndexFunc(tags, func(tag c.Tag) bool { return tag.Name == name })
	if i < 0 {
		return nil, false
	}
	on, err := r.lib.TagsOf(tctx, files)
	must(t, err)
	var out []c.FileID
	for _, f := range files {
		if slices.Contains(on[f], tags[i].ID) {
			out = append(out, f)
		}
	}
	return out, true
}

// A folder's batches write their tags as one step of undo named after the
// extension and the command; a declared tag is made on first use with its
// kind, a batch may tag only its own files, and undo takes it all away,
// the tag made included.
func TestAFoldersTagsAreOneStepOfUndo(t *testing.T) {
	t.Parallel()
	r, f, id, files := replyRig(t)
	reply(f, `{"tags":{"add":[{"refs":`+refsJSON(files)+`,"names":["dead link"]}]},"toast":{"text":"5 dead links"}}`)
	run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: id, Command: "walk", Folder: 1})
	must(t, err)
	ran := r.ranOf(t, run)
	w := ran.Written
	if ran.State != api.ExtensionRunDone || w.Added != 5 || w.Files != 5 || w.Step == 0 || !slices.Equal(w.Made, []string{"dead link"}) {
		t.Fatalf("ran %+v", ran)
	}
	if len(ran.Refused) != 1 || ran.Refused[0].Why != api.RefusedNotGiven || ran.Refused[0].Count != 10 || ran.Toast != "5 dead links" {
		t.Errorf("refused %+v, toast %q", ran.Refused, ran.Toast)
	}
	on, ok := tagged(t, r, "dead link", files)
	if !ok || len(on) != 5 {
		t.Fatalf("tagged %v", on)
	}
	steps, err := r.lib.Steps(tctx, 10)
	must(t, err)
	if len(steps) != 1 || steps[0].Action != stepAction || steps[0].Args["command"] != "Walk" {
		t.Fatalf("steps %+v", steps)
	}
	tags, err := r.lib.Tags(tctx, "meta")
	must(t, err)
	if len(tags) != 2 { // the built-in NSFW and the one made
		t.Errorf("meta tags %+v", tags)
	}
	_, err = r.lib.UndoStep(tctx, c.StepID(w.Step))
	must(t, err)
	if on, ok := tagged(t, r, "dead link", files); ok {
		t.Errorf("after undo, the tag made is still there, on %v", on)
	}
}

// A write not granted (tags.remove, claims) is refused with denied, logged,
// and not made; a name
// the library lacks and the manifest does not declare is refused too.
func TestAWriteNotGrantedIsRefused(t *testing.T) {
	t.Parallel()
	r, f, id, files := replyRig(t)
	refs := refsJSON(files[:1])
	reply(f, `{"tags":{"add":[{"refs":`+refs+`,"names":["nowhere"]}],"remove":[{"refs":`+refs+`,"names":["dead link"]}]},`+
		`"claims":[{"ref":`+itoa(int(files[0]))+`,"claims":[{"site":"x","confidence":0.5}]}]}`)
	run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: id, Command: "count", Files: []int64{int64(files[0])}})
	must(t, err)
	ran := r.ranOf(t, run)
	whys := map[string]api.ExtensionRefusal{}
	for _, x := range ran.Refused {
		whys[x.Why+x.Permission] = x
	}
	if _, ok := whys[api.RefusedDenied+extensions.PermTagsRemove]; !ok {
		t.Errorf("tags.remove not refused: %+v", ran.Refused)
	}
	if u := whys[api.RefusedUnknownTag]; !slices.Equal(u.Names, []string{"nowhere"}) {
		t.Errorf("unknown names %+v", ran.Refused)
	}
	if _, ok := whys[api.RefusedDenied+extensions.PermClaim]; !ok {
		t.Errorf("sources.claim not refused: %+v", ran.Refused)
	}
	if ran.Written.Step != 0 || ran.Written.Claims != 0 {
		t.Errorf("written %+v", ran.Written)
	}
	if !slices.ContainsFunc(r.log.Latest(), func(l Call) bool { return l.Result == string(extensions.CodeDenied) }) {
		t.Error("the refusal is not in the call log")
	}
	sent, err := r.lib.SentFor(tctx, files[0])
	must(t, err)
	if len(sent) != 1 || sent[0].Producer != c.ProducerExtension || sent[0].Host != id || sent[0].What != "facts" { // the parts given, as recordGiven names them
		t.Errorf("sent %+v", sent)
	}
}

// A reply's claims are kept as source.find's are: checked (one past its
// naming nothing dropped), stored in one shape, read by the sources, written
// as evidence, and the file's sources read again.
func TestAReplysClaimsAreKeptAsSourceFindsAre(t *testing.T) {
	t.Parallel()
	r, f, id, files := replyRig(t)
	must(t, r.x.Grant(tctx, id, []string{extensions.PermCommand, extensions.PermSources, extensions.PermClaim}))
	var reread []c.FileID
	r.x.Reread = func(_ context.Context, ids []c.FileID) { reread = append(reread, ids...) }
	reply(f, `{"claims":[{"ref":`+itoa(int(files[0]))+`,"claims":[`+
		`{"site":"x","postURL":"https://example.org/p/1","confidence":0.5},{"confidence":0.4}]}]}`)
	run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: id, Command: "count", Files: []int64{int64(files[0])}})
	must(t, err)
	if ran := r.ranOf(t, run); ran.Written.Claims != 1 {
		t.Fatalf("ran %+v", ran)
	}
	extra, err := r.x.Extra(tctx, files[:1])
	must(t, err)
	if got := extra[files[0]]; len(got) != 1 || len(got[0].Claims) != 1 || got[0].Claims[0].PostURL != "https://example.org/p/1" {
		t.Errorf("extra %+v", extra)
	}
	ev, err := r.lib.EvidenceOf(tctx, c.ProducerExtension, files[:1])
	must(t, err)
	if len(ev[files[0]]) != 1 || !slices.Equal(reread, files[:1]) {
		t.Errorf("evidence %+v, read again %v", ev, reread)
	}
}

// A call that went out and failed is in Sent all the same: the tool got
// the files.
func TestAFailedCallIsInSent(t *testing.T) {
	t.Parallel()
	r, f, id, files := replyRig(t)
	f.Script(extensions.HookFilesCommand, exttest.Script{Status: 500})
	run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: id, Command: "count", Files: []int64{int64(files[0])}})
	must(t, err)
	if ran := r.ranOf(t, run); ran.State != api.ExtensionRunFailed {
		t.Fatalf("ran %+v", ran)
	}
	sent, err := r.lib.SentFor(tctx, files[0])
	must(t, err)
	if len(sent) != 1 || sent[0].Host != id {
		t.Errorf("sent %+v", sent)
	}
}

func TestSentIsWhenTheRequestWentOut(t *testing.T) {
	t.Parallel()
	cases := map[error]bool{
		nil: true,
		&call.Failure{Kind: call.KindError, Went: true}:   true,
		&call.Failure{Kind: call.KindRefused, Went: true}: true, // an attempt before went out
		&call.Failure{Kind: call.KindRefused}:             false,
		&call.Failure{Kind: call.KindRequestTooLarge}:     false,
		errOff("x"): false,
	}
	for err, want := range cases {
		if sent(err) != want {
			t.Errorf("sent(%v) = %v", err, !want)
		}
	}
}
