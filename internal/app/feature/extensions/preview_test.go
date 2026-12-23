package extensions

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apptest"
	"reflib/internal/app/job"
	"reflib/internal/extensions"
	"reflib/internal/extensions/exttest"
	"reflib/internal/formats"
	"reflib/internal/previews"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// previewRig is a rig whose extension makes the pictures of .fake files:
// a.fake, b.fake and c.fake of a library folder, b.fake held back.
type previewRig struct {
	*rig
	fake  *exttest.Fake
	id    string
	files []c.FileID
	reg   *formats.Registry
	kept  *previews.Store

	mu     sync.Mutex
	made   []c.FileID
	caught int // the version last caught up with
}

// newPreviewRig is the rig of a fake serving m, added and, with granted,
// given its permissions; not switched on, the job not started.
func newPreviewRig(t *testing.T, m extensions.Manifest, granted bool) *previewRig {
	t.Helper()
	r := newRig(t)
	r.x.b.Jobs = job.NewJobBoard(r.lib)
	r.x.Timeouts[extensions.HookFilePreview] = callTime
	pr := &previewRig{rig: r, reg: formats.New()}
	dir := filepath.Join(t.TempDir(), "Refs")
	must(t, r.lib.UpsertScan(tctx, dir, []c.ScanEntry{
		{Name: "a.fake", Kind: c.KindOther, Size: 1, ModifiedAt: time.Unix(1, 0)},
		{Name: "b.fake", Kind: c.KindOther, Size: 1, ModifiedAt: time.Unix(2, 0)},
		{Name: "c.fake", Kind: c.KindOther, Size: 1, ModifiedAt: time.Unix(3, 0)},
	}))
	var err error
	pr.files, err = r.lib.QueryIDs(tctx, c.Query{Order: []c.SortBy{{Key: c.SortName, Ascending: true}}})
	must(t, err)
	pr.kept, err = previews.Open(t.TempDir())
	must(t, err)
	pr.parts()
	r.x.previews.times = findTimes{
		poll: slow, unreachable: 10 * time.Millisecond, unreachableLong: 10 * time.Millisecond,
		unavailable: 10 * time.Millisecond, retry: 10 * time.Millisecond,
	}
	var address string
	pr.fake, address = r.served(t, m)
	e, err := r.x.AddAddress(tctx, address)
	must(t, err)
	pr.id = e.ID
	if granted {
		must(t, r.x.Grant(tctx, e.ID, []string{extensions.PermPath}))
	}
	return pr
}

// parts gives the rig's extensions what the assembly would.
func (r *previewRig) parts() {
	r.x.Previews = PreviewParts{
		Formats: r.reg, Kept: r.kept,
		Files: func(ctx context.Context, _ []c.DirID, exts []string) ([]c.File, error) {
			ids, err := r.lib.QueryIDs(ctx, c.Query{Exts: exts})
			if err != nil {
				return nil, err
			}
			return r.lib.Files(ctx, ids)
		},
		Made: func(_ context.Context, f c.FileID) {
			r.mu.Lock()
			defer r.mu.Unlock()
			r.made = append(r.made, f)
		},
		CaughtUp: func(_ context.Context, _ string, _ []string, version int) error {
			r.mu.Lock()
			defer r.mu.Unlock()
			r.caught = version
			return nil
		},
	}
	held := r.files[1]
	r.x.Give = func(_ context.Context, _ []c.DirID, g extensions.Grant, ids []c.FileID) ([]extensions.GivenFile, error) {
		f := extensions.GivenFile{Ref: int64(ids[0]), Name: "x.fake", Kind: "image", Size: 1, FullPath: `C:\Refs\x.fake`}
		if ids[0] == held {
			return []extensions.GivenFile{{Ref: int64(held), Kind: "image", Held: true}}, nil
		}
		return []extensions.GivenFile{extensions.Give(f, g)}, nil
	}
}

// requests are the file.preview requests the fake got.
func (r *previewRig) requests() []exttest.Request {
	return slices.DeleteFunc(slices.Clone(r.fake.Requests()), func(q exttest.Request) bool {
		return q.Path != "/hooks/"+extensions.HookFilePreview
	})
}

// caughtUp waits until the line made what it could by version.
func (r *previewRig) caughtUp(t *testing.T, version int) {
	t.Helper()
	apptest.EventuallyWithin(t, slow, "the line caught up", func() bool {
		r.mu.Lock()
		defer r.mu.Unlock()
		return r.caught == version
	})
}

// kinds are the kinds of the rig's files.
func (r *previewRig) kinds(t *testing.T) []c.MediaKind {
	t.Helper()
	files, err := r.lib.Files(tctx, r.files)
	must(t, err)
	var out []c.MediaKind
	for _, f := range files {
		out = append(out, f.Kind)
	}
	return out
}

func same(kind c.MediaKind) []c.MediaKind { return []c.MediaKind{kind, kind, kind} }

// An extension gives its formats while it is installed and may read the
// files, on or off; the files' kinds follow, and go back when it goes,
// with its pictures.
func TestFormatsComeAndGoWithTheExtension(t *testing.T) {
	t.Parallel()
	r := newPreviewRig(t, exttest.Previewer(), false)
	must(t, r.x.LookAtFormats(tctx))
	if r.reg.Draws("x.fake") || !slices.Equal(r.kinds(t), same(c.KindOther)) {
		t.Fatal("registered without file.path")
	}
	must(t, r.x.Grant(tctx, r.id, []string{extensions.PermPath}))
	must(t, r.x.LookAtFormats(tctx))
	if r.reg.Owner("x.fake") != r.id || !slices.Equal(r.kinds(t), same(c.KindImage)) {
		t.Fatalf("owner %q, kinds %v", r.reg.Owner("x.fake"), r.kinds(t))
	}
	if given, refused := r.x.PreviewFormats(r.id); !slices.Equal(given, []string{"fake"}) || len(refused) != 0 {
		t.Errorf("given %v, refused %v", given, refused)
	}
	must(t, r.kept.Put(r.id, r.files[0], previews.Picture{Version: 1, None: previews.NoPreview}, nil))
	must(t, r.lib.Ensure(tctx, []c.Job{{File: r.files[0], Kind: c.JobThumbnail}}, false))
	jobs, err := r.lib.Take(tctx, []c.JobKind{c.JobThumbnail}, 1)
	must(t, err)
	must(t, r.lib.Fail(tctx, jobs[0].ID, c.ErrDecodeFailed))

	must(t, r.x.Remove(tctx, r.id, false))
	must(t, r.x.LookAtFormats(tctx))
	if r.reg.Draws("x.fake") || !slices.Equal(r.kinds(t), same(c.KindOther)) {
		t.Errorf("after Remove: drawn %v, kinds %v", r.reg.Draws("x.fake"), r.kinds(t))
	}
	if len(r.kept.Owners()) != 0 {
		t.Error("its pictures stayed")
	}
	failed, err := r.lib.FailedOf(tctx, c.JobThumbnail, r.files)
	must(t, err)
	if len(failed) != 0 {
		t.Errorf("still failed by what the extension said: %v", failed)
	}
}

// What went while the app was not running is made good at the start: the
// setting says which formats changed the kinds.
func TestFormatsGoneWhileTheAppWasOff(t *testing.T) {
	t.Parallel()
	r := newPreviewRig(t, exttest.Previewer(), true)
	must(t, r.x.LookAtFormats(tctx))
	_, err := r.lib.RemoveExtension(tctx, r.id, false)
	must(t, err)
	next := NewExtensions(r.x.b, r.lib)
	next.Previews = PreviewParts{Formats: formats.New(), Kept: r.kept}
	must(t, next.LookAtFormats(tctx))
	if !slices.Equal(r.kinds(t), same(c.KindOther)) {
		t.Errorf("kinds %v", r.kinds(t))
	}
}

// One of the app's formats is refused, and costs the extension no other.
func TestAnAppsFormatIsRefused(t *testing.T) {
	t.Parallel()
	m := exttest.Previewer()
	m.Previews.Formats = []string{".psd", exttest.PreviewFormat}
	r := newPreviewRig(t, m, true)
	must(t, r.x.LookAtFormats(tctx))
	given, refused := r.x.PreviewFormats(r.id)
	if !slices.Equal(given, []string{"fake"}) || len(refused) != 1 || refused[0] != (formats.Refusal{Ext: "psd", Reason: formats.ReasonBuiltIn}) {
		t.Errorf("given %v, refused %v", given, refused)
	}
}

// Switched on, each file not held back is asked about once, its picture
// kept and told; a later version of the previews asks again.
func TestThePreviewLineAsksEachFileOnce(t *testing.T) {
	t.Parallel()
	r := newPreviewRig(t, exttest.Previewer(), true)
	must(t, r.x.Switch(tctx, r.id, true))
	r.x.Job().Start()
	r.caughtUp(t, 1)
	reqs := r.requests()
	if len(reqs) != 2 {
		t.Fatalf("%d requests, want the two files not held back", len(reqs))
	}
	for _, part := range []string{`"maxSide":2560`, `"fullPath":"C:\\Refs\\x.fake"`} {
		if !bytes.Contains(reqs[0].Body, []byte(part)) {
			t.Errorf("the request lacks %s: %s", part, reqs[0].Body)
		}
	}
	for _, id := range []c.FileID{r.files[0], r.files[2]} {
		p, ok := r.kept.Of(r.id, id)
		if !ok || p.Version != 1 || p.None != "" {
			t.Fatalf("file %d: %+v, %v", id, p, ok)
		}
		if _, err := os.Stat(p.Path); err != nil {
			t.Error(err)
		}
	}
	if _, ok := r.kept.Of(r.id, r.files[1]); ok {
		t.Error("the file held back has a picture")
	}
	r.mu.Lock()
	if len(r.made) != 2 {
		t.Errorf("told of %v", r.made)
	}
	r.mu.Unlock()

	// A file changed on disk, alone, is asked about again.
	dirs, err := r.lib.Files(tctx, r.files[:1])
	must(t, err)
	dir, err := r.lib.Dir(tctx, dirs[0].Dir)
	must(t, err)
	must(t, r.lib.UpsertScan(tctx, dir.Path, []c.ScanEntry{{Name: "a.fake", Kind: c.KindImage, Size: 2, ModifiedAt: time.Unix(9, 0)}}))
	r.x.WakePreviewers()
	apptest.EventuallyWithin(t, slow, "the changed file asked again", func() bool {
		p, _ := r.kept.Of(r.id, r.files[0])
		return p.Size == 2
	})
	if n := len(r.requests()); n != 3 {
		t.Errorf("%d requests, want 3", n)
	}
}

// A pass too short for its line to be sent still ends with the UI told, so
// the counts on the extension's page are read once all is answered.
func TestTheEndOfAPreviewPassIsTold(t *testing.T) {
	t.Parallel()
	r := newPreviewRig(t, exttest.Previewer(), true)
	must(t, r.x.Switch(tctx, r.id, true))
	var atLast atomic.Int32
	emit := r.x.b.Emit
	r.x.b.Emit = func(name string, data any) {
		if name == api.EvExtensionsChanged {
			atLast.Store(int32(len(r.kept.Files(r.id))))
		}
		emit(name, data)
	}
	r.x.Job().Start()
	r.caughtUp(t, 1)
	apptest.EventuallyWithin(t, slow, "the UI told with both files answered", func() bool { return atLast.Load() == 2 })
}

// The tool's word that there is none is an answer: kept, not asked again;
// an answer that is not one passes the file over, with nothing kept.
func TestWhatThePreviewLineKeeps(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		reply extensions.FilePreviewReply
		none  previews.None
		kept  bool
	}{
		"no preview":  {extensions.FilePreviewReply{None: extensions.NoPreview}, previews.NoPreview, true},
		"unreadable":  {extensions.FilePreviewReply{None: extensions.Unreadable}, previews.Unreadable, true},
		"not a reply": {extensions.FilePreviewReply{}, "", false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := newPreviewRig(t, exttest.Previewer(), true)
			body, err := json.Marshal(exttest.OK(tc.reply))
			must(t, err)
			r.fake.Script(extensions.HookFilePreview, exttest.Script{Reply: body})
			must(t, r.x.Switch(tctx, r.id, true))
			r.x.Job().Start()
			r.caughtUp(t, 1)
			p, ok := r.kept.Of(r.id, r.files[0])
			if ok != tc.kept || p.None != tc.none {
				t.Errorf("%+v, %v", p, ok)
			}
			if n := len(r.requests()); n != 2 {
				t.Errorf("%d requests, want each file once", n)
			}
		})
	}
}

// Switched off, an extension is not asked, and what it made stays; the
// pause holds the line.
func TestThePreviewLineIsHeldAndSwitchedOff(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	r := newPreviewRig(t, exttest.Previewer(), true)
	held := &atomic.Bool{}
	held.Store(true)
	asked := make(chan struct{})
	var once sync.Once
	r.x.UsePreviewHold(func() bool {
		once.Do(func() { close(asked) })
		return held.Load()
	})
	must(t, r.x.Switch(tctx, r.id, true))
	r.x.Job().Start()
	select {
	case <-asked:
	case <-time.After(slow):
		t.Fatal("the line never looked at the pause")
	}
	if n := len(r.requests()); n != 0 {
		t.Fatalf("%d requests while held", n)
	}
	held.Store(false)
	r.caughtUp(t, 1)
	must(t, r.x.Switch(tctx, r.id, false))
	must(t, r.x.LookAtFormats(tctx))
	if _, ok := r.kept.Of(r.id, r.files[0]); !ok || r.reg.Owner("x.fake") != r.id {
		t.Error("switched off, its picture or its format went")
	}
}

// The page says how far each format is, and why one is not given; before
// the extension may read the files too.
func TestHowFarEachFormatIs(t *testing.T) {
	t.Parallel()
	m := exttest.Previewer()
	m.Previews.Formats = []string{".psd", exttest.PreviewFormat}
	r := newPreviewRig(t, m, false)
	formatsNow := func() []api.ExtensionFormat {
		t.Helper()
		e, err := r.lib.Extension(tctx, r.id)
		must(t, err)
		got, err := r.x.Formats(tctx, r.id, r.x.View(tctx, e).Formats)
		must(t, err)
		return got
	}
	psd := api.ExtensionFormat{Format: ".psd", Refused: string(formats.ReasonBuiltIn)}
	want := []api.ExtensionFormat{psd, {Format: ".fake", Files: 3}}
	if got := formatsNow(); !slices.Equal(got, want) {
		t.Errorf("before file.path: %+v", got)
	}
	must(t, r.x.Grant(tctx, r.id, []string{extensions.PermPath}))
	must(t, r.x.LookAtFormats(tctx))
	f, err := r.lib.Files(tctx, r.files)
	must(t, err)
	state := func(i, version int, none previews.None) previews.Picture {
		return previews.Picture{Size: f[i].Size, ModTime: f[i].ModifiedAt.UnixNano(), Version: version, None: none}
	}
	must(t, r.kept.Put(r.id, f[0].ID, state(0, 1, previews.NoPreview), nil))
	must(t, r.kept.Put(r.id, f[1].ID, state(1, 1, ""), []byte("\x89PNG\r\n\x1a\n")))
	must(t, r.kept.Put(r.id, f[2].ID, state(2, 7, previews.NoPreview), nil)) // another version's
	want[1].Made, want[1].None = 1, 1
	if got := formatsNow(); !slices.Equal(got, want) {
		t.Errorf("as it goes: %+v", got)
	}
}

// file.path taken back while the tool draws: its answer is not kept.
func TestAnAnswerAfterThePathWasTakenBackIsDropped(t *testing.T) {
	t.Parallel()
	r := newPreviewRig(t, exttest.Previewer(), true)
	give, taken := r.x.Give, sync.Once{}
	r.x.Give = func(ctx context.Context, scope []c.DirID, g extensions.Grant, ids []c.FileID) ([]extensions.GivenFile, error) {
		out, err := give(ctx, scope, g, ids)
		taken.Do(func() { must(t, r.x.Grant(tctx, r.id, nil)) }) // between the look at the row and the call
		return out, err
	}
	must(t, r.x.LookAtFormats(tctx))
	e, err := r.lib.Extension(tctx, r.id)
	must(t, err)
	must(t, r.x.Switch(tctx, r.id, true))
	m, err := agreedManifest(e)
	must(t, err)
	files, err := r.lib.Files(tctx, r.files[:1])
	must(t, err)
	s := &previewState{plan: linePlan{e: e, m: m}, skip: map[c.FileID]bool{}}
	must(t, r.x.askPreview(tctx, s, files[0]))
	if _, ok := r.kept.Of(r.id, r.files[0]); ok || !s.skip[r.files[0]] {
		t.Error("kept")
	}
}
