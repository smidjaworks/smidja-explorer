package libtest

import (
	"errors"
	"slices"
	"testing"
	"time"

	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// scanOne lists one file into a folder, with what a probe read of it when
// md5 is not empty, and returns its ID.
func scanOne(t *testing.T, l Store, dir, name string, size int64, md5 string) c.FileID {
	t.Helper()
	testkit.Must(t, l.UpsertScan(ctx, p(dir), []c.ScanEntry{entry(name, size, t0)}))
	d, err := l.DirByPath(ctx, p(dir))
	testkit.Must(t, err)
	for _, id := range query(t, l, c.Query{Dirs: []c.DirID{d.ID}, ShowHidden: true}) {
		if f := fileOf(t, l, id); f.Name == name {
			if md5 != "" {
				testkit.Must(t, l.SetProbe(ctx, id, c.ProbeInfo{Width: 4, Height: 3, MD5: md5}))
			}
			return id
		}
	}
	t.Fatalf("%s/%s has no row", dir, name)
	return 0
}

// gone marks files missing, as a listing that no longer finds them does.
func gone(t *testing.T, l Store, ids ...c.FileID) {
	t.Helper()
	testkit.Must(t, l.MarkMissing(ctx, ids))
}

func claim(t *testing.T, l Store, id c.FileID) []c.FileID {
	t.Helper()
	twins, err := l.ClaimNew(ctx, id)
	testkit.Must(t, err)
	out := []c.FileID{}
	for _, f := range twins {
		out = append(out, f.ID)
	}
	return out
}

// A new file is matched once, against missing files of its size and MD5.
func testClaimNewFindsTheMissingTwins(t *testing.T, l Store) {
	old := scanOne(t, l, "/lib/old", "a.png", 10, "m1")
	testkit.Same(t, "a file with no missing twin", claim(t, l, old), nil)
	other := scanOne(t, l, "/lib/old", "b.png", 11, "m1") // another size
	onDisk := scanOne(t, l, "/lib/old", "c.png", 10, "m1")
	testkit.Same(t, "a twin on disk", claim(t, l, onDisk), nil)
	gone(t, l, old, other)
	moved := scanOne(t, l, "/lib/new", "a.png", 10, "m1")
	testkit.Same(t, "the twins", claim(t, l, moved), []c.FileID{old})
	testkit.Same(t, "claimed twice", claim(t, l, moved), nil)
	testkit.Same(t, "a file that was not new", claim(t, l, onDisk), nil)

	unread := scanOne(t, l, "/lib/new", "u.png", 10, "")
	testkit.Same(t, "a file without an MD5", claim(t, l, unread), nil)
	testkit.Must(t, l.SetProbe(ctx, unread, c.ProbeInfo{MD5: "m1"}))
	testkit.Same(t, "the claim once its MD5 is read", claim(t, l, unread), []c.FileID{old})
	testkit.Same(t, "its mark went with that claim", claim(t, l, unread), nil)

	// A file whose content changed at its path is not new.
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/old"), []c.ScanEntry{entry("c.png", 10, t0.Add(time.Hour))}))
	testkit.Must(t, l.SetProbe(ctx, onDisk, c.ProbeInfo{MD5: "m1"}))
	testkit.Same(t, "a changed file", claim(t, l, onDisk), nil)
	if _, err := l.ClaimNew(ctx, 9999); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown file: %v", err)
	}
}

// userData is what a test stores on a file.
type userData struct {
	tags   map[c.TagID]c.TagState
	source c.SourceID
}

// keep gives a file a note, a turn, an origin, a batch, evidence, a pin
// and a tag of each state, as the owner and the pipeline would.
func keep(t *testing.T, l Store, id c.FileID, tags []c.TagID) userData {
	t.Helper()
	testkit.Must(t, l.SetNote(ctx, 0, id, "hands study"))
	testkit.Must(t, l.SetTurn(ctx, id, 1))
	testkit.Must(t, setOrigin(l, id, c.Origin{HostURL: "https://i.pximg.net/1.png"}))
	src, err := l.PutSource(ctx, c.Source{Site: "pixiv", PostURL: "https://pixiv.net/1"})
	testkit.Must(t, err)
	testkit.Must(t, l.LinkSource(ctx, id, src))
	_, err = l.CreateBatch(ctx, c.Batch{Site: "pixiv", Label: "kept"}, []c.FileID{id})
	testkit.Must(t, err)
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{{File: id, Producer: c.ProducerMetadata, Kind: c.EvidenceMetadata, Payload: []byte(`{"old":1}`)}}))
	path := pathOf(t, l, id)
	addPin(t, l, c.PinFile, path, 0)
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{id}, tags[0], c.TagConfirmed))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{id}, tags[1], c.TagRejected))
	return userData{tags: map[c.TagID]c.TagState{tags[0]: c.TagConfirmed, tags[1]: c.TagRejected}, source: src}
}

func makeTags(t *testing.T, l Store, names ...string) []c.TagID {
	t.Helper()
	var out []c.TagID
	for _, n := range names {
		id, err := l.PutTag(ctx, 0, c.Tag{Type: c.TagGeneral, Name: n})
		testkit.Must(t, err)
		out = append(out, id)
	}
	return out
}

// The missing row takes the new file's place and everything stored for
// both; the new file's row goes.
func testAttachFileKeepsEverything(t *testing.T, l Store) {
	tags := makeTags(t, l, "hands", "blurry", "new")
	old := scanOne(t, l, "/lib/old", "a.png", 10, "m1")
	kept := keep(t, l, old, tags)
	gone(t, l, old)
	moved := scanOne(t, l, "/lib/new", "renamed.png", 10, "m1")
	testkit.Must(t, l.SetNote(ctx, 0, moved, "seen again"))
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{moved}, tags[1], c.TagConfirmed)) // stronger than rejected
	testkit.Must(t, l.SetState(ctx, 0, []c.FileID{moved}, tags[2], c.TagConfirmed))
	testkit.Must(t, l.PutEvidence(ctx, []c.Evidence{
		{File: moved, Producer: c.ProducerMetadata, Kind: c.EvidenceMetadata, Payload: []byte(`{"new":1}`)},
		{File: moved, Producer: c.ProducerFilename, Kind: c.EvidenceMetadata, Payload: []byte(`{}`)},
	}))
	testkit.Must(t, l.Ensure(ctx, []c.Job{{File: moved, Kind: c.JobThumbnail}}, false))
	newPath := pathOf(t, l, moved)

	testkit.Must(t, l.AttachFile(ctx, moved, old))
	checkAttached(t, l, old, moved, newPath)
	checkFolded(t, l, old, kept, tags)
	checkAttachErrors(t, l, old)
}

// checkAttached checks the row stands at the new path, on disk, and the
// new file's row is gone.
func checkAttached(t *testing.T, l Store, row, moved c.FileID, path string) {
	t.Helper()
	if got := pathOf(t, l, row); got != path {
		t.Errorf("the row is at %s, want %s", got, path)
	}
	f := fileOf(t, l, row)
	if f.Missing || f.MD5 != "m1" || f.Width != 4 || !f.Probed {
		t.Errorf("the row after the attach: %+v", f)
	}
	if files, err := l.Files(ctx, []c.FileID{moved}); err != nil || len(files) != 0 {
		t.Errorf("the new file's row is still there: %v %v", files, err)
	}
	testkit.Same(t, "missing files", query(t, l, c.Query{Missing: true}), nil)
	testkit.Same(t, "files", query(t, l, c.Query{}), []c.FileID{row})
	if pins := pinPaths(t, l); len(pins) != 1 || pins[0] != path {
		t.Errorf("the pin is at %v, want %s", pins, path)
	}
}

// checkFolded checks what both files had is on the row.
func checkFolded(t *testing.T, l Store, row c.FileID, kept userData, tags []c.TagID) {
	t.Helper()
	f := fileOf(t, l, row)
	if f.Note != "hands study\n\nseen again" || f.Turn != 1 {
		t.Errorf("note %q, turn %d", f.Note, f.Turn)
	}
	want := map[c.TagID]c.TagState{tags[0]: c.TagConfirmed, tags[1]: c.TagConfirmed, tags[2]: c.TagConfirmed}
	if got := states(t, l, row); !mapsEqual(got, want) {
		t.Errorf("tags %v, want %v", got, want)
	}
	srcs, err := l.SourcesOf(ctx, row)
	testkit.Must(t, err)
	if len(srcs) != 1 || srcs[0].ID != kept.source {
		t.Errorf("sources %v", srcs)
	}
	if o, ok, err := l.OriginOf(ctx, row); err != nil || !ok || o.HostURL == "" {
		t.Errorf("origin %v %v %v", o, ok, err)
	}
	ev, err := l.EvidenceFor(ctx, row)
	testkit.Must(t, err)
	if len(ev) != 2 || !slices.ContainsFunc(ev, func(e c.Evidence) bool { return string(e.Payload) == `{"old":1}` }) {
		t.Errorf("evidence %v: the row's own and the new file's other one", ev)
	}
	batches, err := l.Batches(ctx)
	testkit.Must(t, err)
	if len(batches) != 1 || batches[0].FileCount != 1 {
		t.Errorf("batches %v", batches)
	}
	if js := jobs(t, l); len(js) != 1 || js[0].File != row {
		t.Errorf("jobs %v: the new file's job, on the row", js)
	}
}

func mapsEqual[K comparable, V comparable](a, b map[K]V) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}

// checkAttachErrors checks an attach onto a row on disk, of an unknown
// file, and of a file onto itself.
func checkAttachErrors(t *testing.T, l Store, row c.FileID) {
	t.Helper()
	other := scanOne(t, l, "/lib/new", "x.png", 10, "m1")
	if err := l.AttachFile(ctx, other, row); !errors.Is(err, c.ErrNotMissing) {
		t.Errorf("onto a row on disk: %v", err)
	}
	if err := l.AttachFile(ctx, 9999, row); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown file: %v", err)
	}
	gone(t, l, row)
	if err := l.AttachFile(ctx, row, row); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("onto itself: %v", err)
	}
}

// A tie is listed with the candidates still missing until the owner
// chooses one, or none.
func testIdentityChoicesAreListedAndResolved(t *testing.T, l Store) {
	a := scanOne(t, l, "/lib/one", "a.png", 10, "m1")
	b := scanOne(t, l, "/lib/two", "a.png", 10, "m1")
	cc := scanOne(t, l, "/lib/three", "a.png", 10, "m1")
	gone(t, l, a, b, cc)
	found := scanOne(t, l, "/lib/new", "a.png", 10, "m1")
	other := scanOne(t, l, "/lib/new", "b.png", 10, "m1")
	testkit.Must(t, l.AddIdentityChoice(ctx, found, []c.FileID{a, b, cc}))
	testkit.Must(t, l.AddIdentityChoice(ctx, other, []c.FileID{a, b}))
	if err := l.AddIdentityChoice(ctx, 9999, []c.FileID{a}); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("a choice of an unknown file: %v", err)
	}
	_, err := l.RemoveMissing(ctx, []c.FileID{cc})
	testkit.Must(t, err)
	checkChoices(t, l, []c.IdentityChoice{{File: found, Candidates: []c.FileID{a, b}}, {File: other, Candidates: []c.FileID{a, b}}})

	if err := l.ResolveIdentityChoice(ctx, found, cc); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("a candidate that was removed: %v", err)
	}
	testkit.Must(t, l.ResolveIdentityChoice(ctx, found, b))
	if f := fileOf(t, l, b); f.Missing || f.Dir != fileOf(t, l, other).Dir {
		t.Errorf("the row chosen: %+v", f)
	}
	checkChoices(t, l, []c.IdentityChoice{{File: other, Candidates: []c.FileID{a}}})
	testkit.Must(t, l.ResolveIdentityChoice(ctx, other, 0))
	checkChoices(t, l, nil)
	if f := fileOf(t, l, other); f.Missing {
		t.Errorf("a file that took no row: %+v", f)
	}
	if err := l.ResolveIdentityChoice(ctx, other, 0); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("a choice made already: %v", err)
	}
}

func checkChoices(t *testing.T, l Store, want []c.IdentityChoice) {
	t.Helper()
	got, err := l.IdentityChoices(ctx)
	testkit.Must(t, err)
	if len(got) != len(want) {
		t.Fatalf("choices %v, want %v", got, want)
	}
	for i := range got {
		if got[i].File != want[i].File || !slices.Equal(got[i].Candidates, want[i].Candidates) {
			t.Errorf("choice %d: %v, want %v", i, got[i], want[i])
		}
	}
}

// Every row one marking finds gone gets the same missing time, a later
// marking a later one; a row already missing keeps its time, and a listing
// that finds the file again clears it (ADR 0043).
func testMissingAtIsOneTimePerMarking(t *testing.T, l Store) {
	now := t0
	l.SetClock(func() time.Time { now = now.Add(time.Millisecond); return now }) // later on every reading
	a, b := scanOne(t, l, "/lib/x", "a.png", 10, ""), scanOne(t, l, "/lib/x", "b.png", 11, "")
	inSub, other := scanOne(t, l, "/lib/x/sub", "c.png", 12, ""), scanOne(t, l, "/lib/y", "d.png", 13, "")
	sub, err := l.DirByPath(ctx, p("/lib/x/sub"))
	testkit.Must(t, err)
	missingAt := func(id c.FileID) time.Time { return fileOf(t, l, id).MissingAt }
	if !missingAt(a).IsZero() {
		t.Fatalf("a file on disk is missing since %v", missingAt(a))
	}
	testkit.Must(t, l.MarkGone(ctx, []c.DirID{sub.ID}, []c.FileID{a, b}))
	first := missingAt(a)
	if first.IsZero() || !missingAt(b).Equal(first) || !missingAt(inSub).Equal(first) {
		t.Errorf("one marking: %v, %v, %v", first, missingAt(b), missingAt(inSub))
	}
	gone(t, l, other)
	if !missingAt(other).After(first) {
		t.Errorf("a later marking: %v, not after %v", missingAt(other), first)
	}
	gone(t, l, a)
	testkit.Must(t, l.MarkDirsMissing(ctx, []c.DirID{sub.ID}))
	if !missingAt(a).Equal(first) || !missingAt(inSub).Equal(first) {
		t.Errorf("marked again: %v, %v, want %v", missingAt(a), missingAt(inSub), first)
	}
	testkit.Must(t, l.UpsertScan(ctx, p("/lib/x"), []c.ScanEntry{entry("a.png", 10, t0)}))
	if f := fileOf(t, l, a); f.Missing || !f.MissingAt.IsZero() {
		t.Errorf("found again: missing %v since %v", f.Missing, f.MissingAt)
	}
	gone(t, l, a)
	if !missingAt(a).After(missingAt(other)) {
		t.Errorf("gone again: %v, not after %v", missingAt(a), missingAt(other))
	}
}
