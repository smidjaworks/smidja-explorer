package app

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"reflib/internal/api"
	"reflib/internal/library/memlib"
	"reflib/internal/platform/platformtest"

	c "reflib/internal/contracts"
)

// wantReason fails unless err is an API error with this reason.
func wantReason(t *testing.T, what string, err error, want string) {
	t.Helper()
	if reason(err) != want {
		t.Errorf("%s: %v, want %s", what, err, want)
	}
}

// A batch is read by its ID, named by its place in its library folder,
// and is batch_unknown once gone.
func TestSourceServiceBatchByID(t *testing.T) {
	ctx := tctx
	k := NewCore(memlib.New(), platformtest.NewFake(), platformtest.NewFake(), aRun())
	root := filepath.Join(t.TempDir(), "Refs")
	d, err := k.Lib.EnsureDir(ctx, root)
	must(t, err)
	must(t, k.Lib.SetLibrary(ctx, d.ID, true))
	armor := filepath.Join(root, "Armor")
	must(t, k.Lib.UpsertScan(ctx, armor, []c.ScanEntry{{Name: "a.png", Kind: c.KindImage, Size: 1}}))
	sub, err := k.Lib.DirByPath(ctx, armor)
	must(t, err)
	files, err := k.Lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{sub.ID}})
	must(t, err)
	id, err := k.Lib.CreateBatch(ctx, c.Batch{Site: "pixiv", Dir: sub.ID}, files)
	must(t, err)

	svc := NewSourceService(k.Origins)
	b, err := svc.Batch(int64(id))
	must(t, err)
	if b.ID != int64(id) || b.Files != 1 || b.DirPath != armor || b.Place != filepath.Join("Refs", "Armor") || b.SiteName != "Pixiv" {
		t.Errorf("batch %+v", b)
	}
	page, err := svc.Batches(0, 10)
	must(t, err)
	if len(page.Batches) != 1 || !reflect.DeepEqual(page.Batches[0], b) {
		t.Errorf("listed %+v, by ID %+v", page.Batches, b)
	}
	_, err = svc.Batch(int64(id) + 1000)
	wantReason(t, "a batch that is gone", err, api.ReasonBatchUnknown)
}

func TestPlaceOf(t *testing.T) {
	roots := []c.Dir{{Name: "Refs", Path: `D:\Refs`}, {Name: "Old", Path: `D:\Refs\Old`}}
	for path, want := range map[string]string{
		`D:\Refs\Armor`:      filepath.Join("Refs", "Armor"),
		`D:\Refs`:            "Refs",
		`D:\Refs\Old\Armor`:  filepath.Join("Old", "Armor"),
		`D:\Elsewhere\Armor`: `D:\Elsewhere\Armor`,
		`D:\RefsMore\Armor`:  `D:\RefsMore\Armor`,
		"":                   "",
	} {
		if got := placeOf(filepath.FromSlash(path), roots); got != filepath.FromSlash(want) {
			t.Errorf("placeOf(%q) = %q, want %q", path, got, want)
		}
	}
}

// OpenURL opens a web address through the platform and refuses anything
// else before the platform sees it.
func TestSourceServiceOpenURL(t *testing.T) {
	fake := platformtest.NewFake()
	svc := NewSourceService(NewCore(memlib.New(), fake, fake, aRun()).Origins)
	must(t, svc.OpenURL("https://www.pixiv.net/artworks/128450000"))
	for _, bad := range []string{"file:///C:/Windows/notepad.exe", `C:\Windows\notepad.exe`, "javascript:alert(1)", ""} {
		wantReason(t, bad, svc.OpenURL(bad), api.ReasonURLRefused)
	}
	if len(fake.URLs) != 1 || fake.URLs[0] != "https://www.pixiv.net/artworks/128450000" {
		t.Errorf("opened %v", fake.URLs)
	}
	fake.Err = errors.New("no browser")
	wantReason(t, "a refusal of the system", svc.OpenURL("https://example.com/"), api.ReasonURLOpenFailed)
}
