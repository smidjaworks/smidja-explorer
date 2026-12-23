package extensions

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"reflib/internal/api"
	"reflib/internal/app/base"
	"reflib/internal/extensions"
	"reflib/internal/extensions/canvas"
	"reflib/internal/library/memlib"

	c "reflib/internal/contracts"
)

// counted runs the reply rig's selection command on files and gives what
// was written and refused.
func counted(t *testing.T, r *rig, id string, files []c.FileID) api.ExtensionRan {
	t.Helper()
	picked := make([]int64, len(files))
	for i, f := range files {
		picked[i] = int64(f)
	}
	run, err := r.x.RunCommand(tctx, api.ExtensionCommandRun{Extension: id, Command: "count", Files: picked})
	must(t, err)
	return r.ranOf(t, run)
}

// wantRefused fails unless one refusal is there, for why, of count or of
// names.
func wantRefused(t *testing.T, got []api.ExtensionRefusal, why string, count int, names ...string) {
	t.Helper()
	if len(got) != 1 || got[0].Why != why || got[0].Count != count || !slices.Equal(got[0].Names, names) {
		t.Errorf("refused %+v, want %s, %d, %v", got, why, count, names)
	}
}

// confirmed is a tag of the library, put on files.
func confirmed(t *testing.T, r *rig, kind c.TagType, name string, files ...c.FileID) c.TagID {
	t.Helper()
	step, err := r.lib.NewStep(tctx, base.StepOf("tag", len(files)))
	must(t, err)
	tag, err := r.lib.PutTag(tctx, step, c.Tag{Type: kind, Name: name})
	must(t, err)
	if len(files) > 0 {
		must(t, r.lib.SetState(tctx, step, files, tag, c.TagConfirmed))
	}
	return tag
}

// granted writes the extension's grant as it is, asked for or not.
func granted(t *testing.T, r *rig, id string, perms ...string) {
	t.Helper()
	raw, err := json.Marshal(perms)
	must(t, err)
	must(t, r.lib.SetExtensionGrant(tctx, id, raw))
}

// never has the never-send rules name tags.
func never(r *rig, tags ...c.TagID) {
	r.x.HeldBack = func(context.Context, []c.FileID) (map[c.FileID]bool, map[c.TagID]bool, error) {
		out := map[c.TagID]bool{}
		for _, tag := range tags {
			out[tag] = true
		}
		return nil, out, nil
	}
}

// A file given only as held back is not the reply's to write to, though
// nothing holds it back any more; nor is it a dialog's.
func TestAFileGivenAsHeldIsNotWrittenTo(t *testing.T) {
	t.Parallel()
	r, f, id, files := replyRig(t)
	give := r.x.Give
	r.x.Give = func(ctx context.Context, scope []c.DirID, g extensions.Grant, ids []c.FileID) ([]extensions.GivenFile, error) {
		out, err := give(ctx, scope, g, ids)
		for i := range out {
			if out[i].Ref == int64(files[1]) {
				out[i] = extensions.GivenFile{Ref: out[i].Ref, Kind: "image", Held: true}
			}
		}
		return out, err
	}
	r.x.MayGive = func(_ context.Context, _ []c.DirID, ids []c.FileID) (map[c.FileID]bool, error) {
		return map[c.FileID]bool{files[0]: true, files[1]: true}, nil
	}
	reply(f, `{"tags":{"add":[{"refs":`+refsJSON(files[:2])+`,"names":["dead link"]}]},`+
		`"view":{"id":"v","blocks":[{"type":"text","text":"Tagged"}]}}`)
	ran := counted(t, r, id, files[:2])
	if on, _ := tagged(t, r, "dead link", files); !slices.Equal(on, files[:1]) || ran.Written.Added != 1 {
		t.Errorf("tagged %v, written %+v", on, ran.Written)
	}
	wantRefused(t, ran.Refused, api.RefusedNotGiven, 1)
	d, ok := r.x.dialogs.get(ran.Dialog)
	if !ok || !d.gave(files[0]) || d.gave(files[1]) || len(d.picked()) != 2 {
		t.Errorf("the dialog %v, of %+v", ok, d)
	}
}

// A file held back while the tool worked is not written to.
func TestAFileHeldBackMeanwhileIsNotWrittenTo(t *testing.T) {
	t.Parallel()
	r, f, id, files := replyRig(t)
	r.x.MayGive = func(_ context.Context, _ []c.DirID, ids []c.FileID) (map[c.FileID]bool, error) {
		return map[c.FileID]bool{files[1]: true}, nil
	}
	reply(f, `{"tags":{"add":[{"refs":`+refsJSON(files[:2])+`,"names":["dead link"]}]}}`)
	ran := counted(t, r, id, files[:2])
	if on, _ := tagged(t, r, "dead link", files); !slices.Equal(on, files[1:2]) {
		t.Errorf("tagged %v", on)
	}
	wantRefused(t, ran.Refused, api.RefusedNotGiven, 1)
}

// A tag never sent is one the library lacks, as far as an extension can
// write: not put on, not taken off, and not made though declared.
func TestANeverSendTagIsNotWritten(t *testing.T) {
	t.Parallel()
	r, f, id, files := replyRig(t)
	granted(t, r, id, extensions.PermCommand, extensions.PermTagsAdd, extensions.PermTagsRemove)
	never(r, confirmed(t, r, c.TagMeta, "dead link", files[0])) // the manifest declares it
	for _, write := range []string{"add", "remove"} {
		reply(f, `{"tags":{"`+write+`":[{"refs":`+refsJSON(files[:2])+`,"names":["dead link"]}]}}`)
		ran := counted(t, r, id, files[:2])
		wantRefused(t, ran.Refused, api.RefusedUnknownTag, 0, "dead link")
		if on, _ := tagged(t, r, "dead link", files); !slices.Equal(on, files[:1]) || ran.Written.Step != 0 {
			t.Errorf("%s: tagged %v, written %+v", write, on, ran.Written)
		}
	}
}

// A tag never sent does not make the name of another ambiguous.
func TestANeverSendTagLeavesTheOtherOfItsName(t *testing.T) {
	t.Parallel()
	r, f, id, files := replyRig(t)
	secret := confirmed(t, r, c.TagCharacter, "cat")
	cat := confirmed(t, r, c.TagGeneral, "cat")
	never(r, secret)
	reply(f, `{"tags":{"add":[{"refs":`+refsJSON(files[:1])+`,"names":["cat"]}]}}`)
	ran := counted(t, r, id, files[:1])
	on, err := r.lib.TagsOf(tctx, files[:1])
	must(t, err)
	if !slices.Equal(on[files[0]], []c.TagID{cat}) || len(ran.Refused) != 0 {
		t.Errorf("tags %v, refused %+v; want %d alone", on, ran.Refused, cat)
	}
}

// A canvas's write goes the same way: a tag never sent is not written.
func TestABridgeDoesNotWriteANeverSendTag(t *testing.T) {
	t.Parallel()
	r := newFindRig(t, extensions.PermCommand, "ui.viewer")
	granted(t, r.rig, r.id, extensions.PermCommand, "ui.viewer", extensions.PermTagsAdd)
	never(r.rig, confirmed(t, r.rig, c.TagGeneral, "secret"))
	shown, _ := canvasPart(t, r, inlineView)
	got := bridged(t, r, shown.Shown, canvas.OpTagsAdd, []byte(`{"refs":`+refsJSON(r.files[:1])+`,"names":["secret"]}`))
	wantRefused(t, got.Refused, api.RefusedUnknownTag, 0, "secret")
	if on, _ := tagged(t, r.rig, "secret", r.files); len(on) != 0 || string(got.Value) != `{"files":0}` {
		t.Errorf("tagged %v, answered %s", on, got.Value)
	}
}

// Only the files a tag changes are written and counted; a reply that
// changes nothing makes no step of undo.
func TestOnlyWhatChangesIsWritten(t *testing.T) {
	t.Parallel()
	r, f, id, files := replyRig(t)
	granted(t, r, id, extensions.PermCommand, extensions.PermTagsAdd, extensions.PermTagsRemove)
	confirmed(t, r, c.TagGeneral, "cat", files[0])
	reply(f, `{"tags":{"add":[{"refs":`+refsJSON(files[:3])+`,"names":["cat"]}]}}`)
	ran := counted(t, r, id, files[:3])
	if w := ran.Written; w.Added != 2 || w.Files != 2 || w.Step == 0 {
		t.Fatalf("written %+v, want the two without it", w)
	}
	_, err := r.lib.UndoStep(tctx, c.StepID(ran.Written.Step))
	must(t, err)
	if on, _ := tagged(t, r, "cat", files); !slices.Equal(on, files[:1]) {
		t.Errorf("after undo on %v, want the one that had it", on)
	}
	reply(f, `{"tags":{"add":[{"refs":`+refsJSON(files[:1])+`,"names":["cat"]}],"remove":[{"refs":`+refsJSON(files[1:3])+`,"names":["cat"]}]}}`)
	if w := counted(t, r, id, files[:3]).Written; w.Added+w.Removed+w.Files != 0 || w.Step != 0 {
		t.Errorf("a reply that changes nothing wrote %+v", w)
	}
}

// noWrites is a library whose tags cannot be put on files.
type noWrites struct{ *memlib.Library }

func (noWrites) SetState(context.Context, c.StepID, []c.FileID, c.TagID, c.TagState) error {
	return errors.New("the disk is full")
}

// A write the library could not make is told, by how many files it was
// for, not lost.
func TestAWriteThatFailedIsTold(t *testing.T) {
	t.Parallel()
	r, f, id, files := replyRig(t)
	confirmed(t, r, c.TagGeneral, "cat")
	r.x.store = noWrites{r.lib}
	reply(f, `{"tags":{"add":[{"refs":`+refsJSON(files[:3])+`,"names":["cat"]}]}}`)
	ran := counted(t, r, id, files[:3])
	wantRefused(t, ran.Refused, api.RefusedFailed, 3)
	if ran.State != api.ExtensionRunDone || ran.Written.Added != 0 || ran.Written.Files != 0 {
		t.Errorf("ran %+v", ran)
	}
}
