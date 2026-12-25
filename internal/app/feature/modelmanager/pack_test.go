package modelmanager

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/models"
	"reflib/internal/models/fetch"
	"reflib/internal/testkit"
)

// The runtime pack: archives fetched, their files taken out and checked,
// the archives abandoned, and every file checked before load_runtime.

var (
	testDLL     = bytes.Repeat([]byte("dll "), 500)
	testLicence = []byte("MIT licence text\n")
)

// testArchive is a zip holding a DLL and a licence, and the pack entry
// that takes them out.
func testArchive(t *testing.T, url string) ([]byte, models.CatalogueEntry) {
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
	e := models.CatalogueEntry{
		ID: "test-pack", Kind: models.KindRuntime, Name: "Test pack", Roles: []c.ModelRole{c.RoleRuntime}, Version: "9.9.9",
		Files: []models.File{{Name: "pack.zip", URL: url + "/pack.zip", Size: int64(len(zipped)), SHA256: sha(zipped), Extract: []models.Extract{
			{From: "lib/x.dll", To: "x.dll", Size: int64(len(testDLL)), SHA256: sha(testDLL)},
			{From: "LICENSE", To: "licences/MIT.txt", Size: int64(len(testLicence)), SHA256: sha(testLicence)},
		}}},
		Licences: []models.LicencePart{{Part: "ort", SPDX: "MIT", Text: "licences/MIT.txt", SHA256: sha(testLicence)}},
		Verified: "downloaded",
	}
	return zipped, e
}

// packTest is the test pack installed.
func packTest(t *testing.T) (dl, c.LoadRuntimeParams) {
	t.Helper()
	m, plat, lib := newTestManager(t)
	s, url := serveFile(t, nil)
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
	t.Parallel()
	d, p := packTest(t)
	if p.Dir != filepath.Join(d.m.rootPath(context.Background()), "runtime", "9.9.9") {
		t.Fatalf("dir %s", p.Dir)
	}
	for _, name := range []string{"x.dll", "licences/MIT.txt", models.PackRecord, models.ManifestName} {
		if !models.FileExists(filepath.Join(p.Dir, filepath.FromSlash(name))) {
			t.Errorf("%s is missing", name)
		}
	}
	for _, name := range []string{"other.txt", "download/pack.zip", "download/pack.zip.part"} {
		if models.FileExists(filepath.Join(p.Dir, filepath.FromSlash(name))) {
			t.Errorf("%s was kept", name)
		}
	}
	if err := d.m.VerifyPack(context.Background(), p); err != nil {
		t.Fatal(err)
	}
}

func TestAChangedPackFileFailsThePackBeforeItLoads(t *testing.T) {
	t.Parallel()
	d, p := packTest(t)
	dll := filepath.Join(p.Dir, "x.dll")
	if err := os.WriteFile(dll, bytes.Repeat([]byte("bad "), 500), 0o644); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(time.Minute)
	_ = os.Chtimes(dll, later, later)
	if err := d.m.VerifyPack(context.Background(), p); err == nil {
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
	t.Parallel()
	d, p := packTest(t)
	if err := d.plat.Rename(d.m.appRun.Acting(context.Background(), "test", ""), filepath.Join(p.Dir, "x.dll"), filepath.Join(t.TempDir(), "x.dll")); err != nil {
		t.Fatal(err)
	}
	if err := d.m.VerifyPack(context.Background(), p); err == nil || rowOf(t, d.lib, d.e.ID).State != c.ModelFailed {
		t.Fatal("a pack without its DLL passed")
	}
}

// An archive of other bytes already at its name below download/ is in the
// way, not a wrong download (review MW-2).
func TestAPackArchiveInTheWayIsSaidSo(t *testing.T) {
	t.Parallel()
	m, plat, lib := newTestManager(t)
	s, url := serveFile(t, nil)
	zipped, e := testArchive(t, url)
	s.body = zipped
	offer(m, e)
	dir := filepath.Join(m.rootPath(context.Background()), "runtime", "9.9.9")
	path := writeFile(t, dir, models.ArchiveDir+"/pack.zip", "the owner's own")
	d := dl{m: m, plat: plat, lib: lib, srv: s, url: url, e: e}
	d.download(t)
	settle(t, m)
	row := rowOf(t, lib, e.ID)
	if row.State != c.ModelFailed || row.StateDetail != models.DetailInTheWay+":"+models.ArchiveDir+"/pack.zip" {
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
	t.Parallel()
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

// llama-server's download is a runtime of its own (ADR 0059 §2): its
// archive's files taken out into llama-server\<version>, a licence's text
// fetched into the download folder and copied beside them; its program is
// used only with the GPU pack ready, whose folder its libraries come from.
func TestLlamasDownloadIsARuntimeOfItsOwn(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	d, gpu := packTest(t)
	ctx := context.Background()
	if exe, _ := d.m.LlamaProgram(ctx); exe != "" {
		t.Fatalf("a program before its download: %s", exe)
	}
	program := []byte("the program")
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	w, _ := zw.Create("llama-server.exe")
	_, _ = w.Write(program)
	testkit.Must(t, zw.Close())
	_, zipURL := serveFile(t, b.Bytes())
	_, textURL := serveFile(t, testLicence)
	e := models.CatalogueEntry{
		ID: "test-llama", Kind: models.KindRuntime, Name: "Test llama-server", Roles: []c.ModelRole{c.RoleServerRuntime}, Version: "b1",
		Files: []models.File{
			{Name: "llama.zip", URL: zipURL + "/llama.zip", Size: int64(b.Len()), SHA256: sha(b.Bytes()), Extract: []models.Extract{
				{From: "llama-server.exe", To: "llama-server.exe", Size: int64(len(program)), SHA256: sha(program)},
			}},
			{Name: "licences/MIT.txt", URL: textURL + "/LICENSE", Size: int64(len(testLicence)), SHA256: sha(testLicence)},
		},
		Licences: []models.LicencePart{{Part: "llama.cpp", SPDX: "MIT", Text: "licences/MIT.txt", SHA256: sha(testLicence)}},
		Verified: "downloaded",
	}
	offer(d.m, e)
	testkit.Must(t, d.m.Download(ctx, e.ID, e.LicenceKey()))
	settle(t, d.m)
	dir := filepath.Join(d.m.rootPath(ctx), "llama-server", "b1")
	exe, libs := d.m.LlamaProgram(ctx)
	if exe != filepath.Join(dir, "llama-server.exe") || len(libs) != 1 || libs[0] != gpu.Dir {
		t.Fatalf("program %q with %v; row %+v", exe, libs, rowOf(t, d.lib, e.ID))
	}
	for _, name := range []string{"licences/MIT.txt", "download/licences/MIT.txt"} {
		if !models.FileExists(filepath.Join(dir, filepath.FromSlash(name))) {
			t.Errorf("%s is missing", name)
		}
	}
	if p, _ := d.m.RuntimeParams(ctx); p.Dir != gpu.Dir {
		t.Errorf("the GPU pack is now %s", p.Dir)
	}
	testkit.Must(t, os.WriteFile(exe, []byte("changed program"), 0o644))
	if again, _ := d.m.LlamaProgram(ctx); again != "" || rowOf(t, d.lib, e.ID).State != c.ModelFailed {
		t.Errorf("a changed program is used: %q", again)
	}
}

// "Download again" repairs a pack: a file the app unpacked and that changed
// since is written over, whether it kept its size or not.
func TestDownloadAgainRepairsADamagedPack(t *testing.T) {
	t.Parallel()
	for name, damage := range map[string][]byte{
		"other bytes": bytes.Repeat([]byte("bad "), 500),
		"cut short":   testDLL[:100],
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d, p := packTest(t)
			ctx := context.Background()
			dll := filepath.Join(p.Dir, "x.dll")
			testkit.Must(t, os.WriteFile(dll, damage, 0o644))
			later := time.Now().Add(time.Minute)
			_ = os.Chtimes(dll, later, later)
			if err := d.m.VerifyPack(ctx, p); err == nil {
				t.Fatal("a damaged DLL passed")
			}
			testkit.Must(t, d.m.Retry(ctx, d.e.ID))
			settle(t, d.m)
			if row := rowOf(t, d.lib, d.e.ID); row.State != c.ModelReady {
				t.Fatalf("after Download again: %s %q", row.State, row.StateDetail)
			}
			if data, err := os.ReadFile(dll); err != nil || !bytes.Equal(data, testDLL) {
				t.Fatalf("the DLL is not the pack's: %v", err)
			}
			testkit.Must(t, d.m.VerifyPack(ctx, p))
			if models.FileExists(fetch.PartName(dll)) {
				t.Error("a part was left")
			}
		})
	}
}

// A file the app did not put at the place of an archive's is in the way: it
// is said before the archive is downloaded, and not touched.
func TestAFileInTheWayOfAPacksIsSaidBeforeTheDownload(t *testing.T) {
	t.Parallel()
	m, plat, lib := newTestManager(t)
	s, url := serveFile(t, nil)
	zipped, e := testArchive(t, url)
	s.body = zipped
	offer(m, e)
	path := writeFile(t, filepath.Join(m.rootPath(context.Background()), "runtime", "9.9.9"), "x.dll", "the owner's own")
	d := dl{m: m, plat: plat, lib: lib, srv: s, url: url, e: e}
	d.download(t)
	settle(t, m)
	if row := rowOf(t, lib, e.ID); row.State != c.ModelFailed || row.StateDetail != models.DetailInTheWay+":x.dll" {
		t.Fatalf("state %s %q", row.State, row.StateDetail)
	}
	if asked := s.asked(); len(asked) != 0 {
		t.Errorf("%d requests for a pack that cannot go in", len(asked))
	}
	if data, _ := os.ReadFile(path); string(data) != "the owner's own" {
		t.Error("the file in the way was changed")
	}
}
