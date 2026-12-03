package models

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// The runtime pack: archives fetched, their files taken out and checked,
// the archives abandoned, and every file checked before load_runtime.

var (
	testDLL     = bytes.Repeat([]byte("dll "), 500)
	testLicence = []byte("MIT licence text\n")
)

// testArchive is a zip holding a DLL and a licence, and the pack entry
// that takes them out.
func testArchive(t *testing.T, url string) ([]byte, CatalogueEntry) {
	t.Helper()
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	for name, data := range map[string][]byte{"lib/x.dll": testDLL, "LICENSE": testLicence, "other.txt": []byte("left in")} {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write(data)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	zipped := b.Bytes()
	e := CatalogueEntry{
		ID: "test-pack", Kind: KindRuntime, Name: "Test pack", Roles: []c.ModelRole{c.RoleRuntime}, Version: "9.9.9",
		Files: []File{{Name: "pack.zip", URL: url + "/pack.zip", Size: int64(len(zipped)), SHA256: sha(zipped), Extract: []Extract{
			{From: "lib/x.dll", To: "x.dll", Size: int64(len(testDLL)), SHA256: sha(testDLL)},
			{From: "LICENSE", To: "licences/MIT.txt", Size: int64(len(testLicence)), SHA256: sha(testLicence)},
		}}},
		Licences: []LicencePart{{Part: "ort", SPDX: "MIT", Text: "licences/MIT.txt", SHA256: sha(testLicence)}},
		Verified: "downloaded",
	}
	return zipped, e
}

// packTest is the test pack installed.
func packTest(t *testing.T) (dl, c.LoadRuntimeParams) {
	t.Helper()
	m, plat, lib := newTestManager(t)
	s, url := serve(t, nil)
	zipped, e := testArchive(t, url)
	s.body = zipped
	offer(m, e)
	d := dl{m: m, plat: plat, lib: lib, srv: s, url: url, e: e}
	d.download(t)
	settle(t, m)
	p, ok := m.RuntimeParams(context.Background())
	if !ok {
		t.Fatalf("no pack ready: %+v", rowOf(t, lib, e.ID))
	}
	return d, p
}

func TestThePacksFilesAreTakenOutAndItsArchiveAbandoned(t *testing.T) {
	d, p := packTest(t)
	if p.Dir != filepath.Join(d.m.rootPath(context.Background()), "runtime", "9.9.9") {
		t.Fatalf("dir %s", p.Dir)
	}
	for _, name := range []string{"x.dll", "licences/MIT.txt", packRecord, manifestName} {
		if !fileExists(filepath.Join(p.Dir, filepath.FromSlash(name))) {
			t.Errorf("%s is missing", name)
		}
	}
	for _, name := range []string{"other.txt", "download/pack.zip", "download/pack.zip.part"} {
		if fileExists(filepath.Join(p.Dir, filepath.FromSlash(name))) {
			t.Errorf("%s was kept", name)
		}
	}
	if err := d.m.VerifyPack(p); err != nil {
		t.Fatal(err)
	}
}

func TestAChangedPackFileFailsThePackBeforeItLoads(t *testing.T) {
	d, p := packTest(t)
	dll := filepath.Join(p.Dir, "x.dll")
	if err := os.WriteFile(dll, bytes.Repeat([]byte("bad "), 500), 0o644); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(time.Minute)
	_ = os.Chtimes(dll, later, later)
	if err := d.m.VerifyPack(p); err == nil {
		t.Fatal("a changed DLL passed")
	}
	row := rowOf(t, d.lib, d.e.ID)
	if row.State != c.ModelFailed || row.StateDetail != "pack_file:x.dll" {
		t.Fatalf("state %s %q", row.State, row.StateDetail)
	}
	if _, ok := d.m.RuntimeParams(context.Background()); ok {
		t.Fatal("a failed pack is still offered to the worker")
	}
}

func TestAMissingPackFileFailsThePack(t *testing.T) {
	d, p := packTest(t)
	if err := d.plat.Rename(c.Acting(context.Background(), "test", ""), filepath.Join(p.Dir, "x.dll"), filepath.Join(t.TempDir(), "x.dll")); err != nil {
		t.Fatal(err)
	}
	if err := d.m.VerifyPack(p); err == nil || rowOf(t, d.lib, d.e.ID).State != c.ModelFailed {
		t.Fatal("a pack without its DLL passed")
	}
}

// An archive of other bytes already at its name below download/ is in the
// way, not a wrong download (review MW-2).
func TestAPackArchiveInTheWayIsSaidSo(t *testing.T) {
	m, plat, lib := newTestManager(t)
	s, url := serve(t, nil)
	zipped, e := testArchive(t, url)
	s.body = zipped
	offer(m, e)
	dir := filepath.Join(m.rootPath(context.Background()), "runtime", "9.9.9")
	path := writeFile(t, dir, archiveDir+"/pack.zip", "the owner's own")
	d := dl{m: m, plat: plat, lib: lib, srv: s, url: url, e: e}
	d.download(t)
	settle(t, m)
	row := rowOf(t, lib, e.ID)
	if row.State != c.ModelFailed || row.StateDetail != DetailInTheWay+":"+archiveDir+"/pack.zip" {
		t.Fatalf("state %s %q", row.State, row.StateDetail)
	}
	if data, _ := os.ReadFile(path); string(data) != "the owner's own" {
		t.Fatal("the archive in the way was changed")
	}
}

// A file of the pack found right is recorded at once, while another is
// still missing, so the next room check does not hash it again (review
// MW-7).
func TestAPackFileFoundRightIsRecordedAtOnce(t *testing.T) {
	_, e := testArchive(t, "https://example.test")
	dir := t.TempDir()
	writeFile(t, dir, "x.dll", string(testDLL))
	if extracted(e.Files[0], dir) {
		t.Fatal("extracted with the licence missing")
	}
	rec := readRecord(dir)
	if got := rec["x.dll"]; got.SHA256 != sha(testDLL) || got.Size != int64(len(testDLL)) {
		t.Errorf("the DLL's record: %+v", got)
	}
	if _, ok := rec["licences/MIT.txt"]; ok {
		t.Error("a missing file was recorded")
	}
	if want := e.Files[0].Size + extractSize(e.Files[0]); remaining(e, dir) != want {
		t.Errorf("remaining %d, want %d", remaining(e, dir), want)
	}
}
