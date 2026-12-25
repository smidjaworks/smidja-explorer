package origins

import (
	"cmp"
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/setting"
	"reflib/internal/library/memlib"
	"reflib/internal/library/sqlitelib"
	"reflib/internal/platform"
	"reflib/internal/sources"
	"reflib/internal/sqlitedb/dbtest"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// synthFile is one file of the Done-when library: where it is, when it was
// saved, what Windows recorded, and what its sources should come out as.
type synthFile struct {
	dir, name  string
	minute     int
	referrer   string
	host       string
	body       string
	site, post string
	artist     string
}

var s0 = time.Date(2026, 11, 2, 9, 0, 0, 0, time.UTC)

// danbooruBody is a file named by its own MD5, as Danbooru names them.
const danbooruBody = "danbooru-bytes"

func danbooruMD5() string {
	sum := md5.Sum([]byte(danbooruBody))
	return hex.EncodeToString(sum[:])
}

func synthFiles() []synthFile {
	sum := danbooruMD5()
	pixivPost, tweet := "https://www.pixiv.net/artworks/111", "https://x.com/someone/status/5"
	return []synthFile{
		{dir: "pixiv", name: "a.png", minute: 0, referrer: pixivPost, host: "https://i.pximg.net/img-original/111_p0.png", site: "pixiv", post: pixivPost},
		{dir: "pixiv", name: "b.png", minute: 1, referrer: pixivPost, host: "https://i.pximg.net/img-original/111_p1.png", site: "pixiv", post: pixivPost},
		{dir: "twitter", name: "t1.jpg", minute: 2, referrer: tweet, host: "https://pbs.twimg.com/media/A.jpg", site: "twitter", post: tweet, artist: "someone"},
		{dir: "twitter", name: "t2.jpg", minute: 3, referrer: tweet, host: "https://pbs.twimg.com/media/B.jpg", site: "twitter", post: tweet, artist: "someone"},
		{
			dir: "danbooru", name: sum + ".jpg", minute: 5, body: danbooruBody,
			referrer: "https://danbooru.donmai.us/posts/7", host: "https://cdn.donmai.us/original/" + sum + ".jpg",
			site: "danbooru", post: "https://danbooru.donmai.us/posts?md5=" + sum,
		},
		{dir: "names", name: "123456789_p0.png", minute: 10, site: "pixiv", post: "https://www.pixiv.net/artworks/123456789"},
		{dir: "names", name: "x.png", minute: 11},
		{
			dir: "names", name: "evening_light_by_some-artist_d9ab0f8.png", minute: 12,
			site: "deviantart", post: "https://www.deviantart.com/some-artist/art/561505508", artist: "some-artist",
		},
		{dir: "names", name: "photo.jpg", minute: 13, site: "artstation", post: "https://www.artstation.com/artwork/abc", artist: "Painter"},
		{dir: "pixiv", name: "c.png", minute: 30, referrer: pixivPost, host: "https://i.pximg.net/img-original/111_p2.png", site: "pixiv", post: pixivPost},
	}
}

// writeSynth writes the files with their Zone.Identifier streams, and the
// sidecar of photo.jpg. It skips the test where the disk keeps no streams.
func writeSynth(t *testing.T, root string, files []synthFile) {
	t.Helper()
	for _, f := range files {
		path := filepath.Join(root, f.dir, f.name)
		writeFile(t, path, cmp.Or(f.body, f.name))
		if f.host != "" {
			zone := "[ZoneTransfer]\r\nZoneId=3\r\nReferrerUrl=" + f.referrer + "\r\nHostUrl=" + f.host + "\r\n"
			writeFile(t, path+":Zone.Identifier", zone)
		}
	}
	writeFile(t, filepath.Join(root, "names", "photo.json"),
		`{"category":"artstation","user":{"name":"Painter"},"post_url":"https://www.artstation.com/artwork/abc","tags":["sky"]}`)
	first := filepath.Join(root, files[0].dir, files[0].name)
	if _, ok, err := platform.NewFiles().ReadOrigin(tctx, first); !ok || err != nil {
		t.Skipf("this disk keeps no Zone.Identifier streams (ok=%v err=%v)", ok, err)
	}
}

func writeFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// synthLibrary lists the files into a library folder at root, with the
// creation times of the table, and the probe of the Danbooru file if listed.
func synthLibrary(t *testing.T, k *rig, root string, files []synthFile) map[string]c.FileID {
	t.Helper()
	ctx := tctx
	d, err := k.Lib.EnsureDir(ctx, root)
	must(t, err)
	must(t, k.Lib.SetLibrary(ctx, d.ID, true))
	byDir := map[string][]c.ScanEntry{}
	for _, f := range files {
		at := s0.Add(time.Duration(f.minute) * time.Minute)
		byDir[f.dir] = append(byDir[f.dir], c.ScanEntry{Name: f.name, Kind: c.KindImage, Size: 1, CreatedAt: at, ModifiedAt: at})
	}
	ids := map[string]c.FileID{}
	for dir, entries := range byDir {
		must(t, k.Lib.UpsertScan(ctx, filepath.Join(root, dir), entries))
		sub, err := k.Lib.DirByPath(ctx, filepath.Join(root, dir))
		must(t, err)
		found, err := k.Lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{sub.ID}})
		must(t, err)
		rows, err := k.Lib.Files(ctx, found)
		must(t, err)
		for _, f := range rows {
			ids[f.Name] = f.ID
		}
	}
	if id, ok := ids[danbooruMD5()+".jpg"]; ok {
		must(t, k.Lib.SetProbe(ctx, id, c.ProbeInfo{Width: 1, Height: 1, MD5: danbooruMD5()}))
	}
	return ids
}

// Done when (ADR 0043): files with recorded origins and known names come
// out as the right sites and posts, and fall into the expected batches.
func TestSourcesDoneWhen(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	root := filepath.Join(t.TempDir(), "lib")
	files := synthFiles()
	writeSynth(t, root, files)
	k := newRig(memlib.New(), platform.New(), platform.NewFiles(), aRun())
	ids := synthLibrary(t, k, root, files)
	src := NewSources(k.Lib, k.Files, aRun())
	k.UseSources(src)
	ctx := tctx
	src.Found(nil)
	must(t, src.pass(ctx))

	svc := NewSourceService(k.Origins)
	for _, f := range files {
		got, err := svc.FileSource(int64(ids[f.name]))
		must(t, err)
		checkSource(t, f, got)
	}
	sitesGot, err := svc.Sites()
	must(t, err)
	wantSites := []api.SiteCount{
		{Site: "pixiv", Name: "Pixiv", Files: 4},
		{Site: "twitter", Name: "Twitter/X", Files: 2},
		{Site: "danbooru", Name: "Danbooru", Files: 1},
		{Site: "artstation", Name: "ArtStation", Files: 1},
		{Site: "deviantart", Name: "DeviantArt", Files: 1},
		{Site: api.SiteUnknown, Files: 1},
	}
	if !slices.Equal(sitesGot, wantSites) {
		t.Errorf("sites %+v", sitesGot)
	}
	checkBatches(t, svc, ids, [][]string{
		{"c.png"},
		{"photo.jpg"},
		{"evening_light_by_some-artist_d9ab0f8.png"},
		{"123456789_p0.png", "x.png"},
		{danbooruMD5() + ".jpg"},
		{"t1.jpg", "t2.jpg"},
		{"a.png", "b.png"},
	})
	if read, _ := k.Lib.SourcesUnread(ctx, "x", []c.FileID{ids["a.png"]}); len(read) != 1 {
		t.Error("another version reads again")
	}
}

// checkSource compares what was read of a file with the table.
func checkSource(t *testing.T, f synthFile, got api.FileSource) {
	t.Helper()
	if !got.Read || got.Site != f.site || got.Batch == nil {
		t.Errorf("%s: read %v site %q batch %v, want site %q", f.name, got.Read, got.Site, got.Batch, f.site)
		return
	}
	if f.site == "" {
		if len(got.Sources) != 0 {
			t.Errorf("%s: sources %+v", f.name, got.Sources)
		}
		return
	}
	if len(got.Sources) != 1 || got.Sources[0].PostURL != f.post || got.Sources[0].Artist != f.artist {
		t.Errorf("%s: sources %+v, want post %s artist %q", f.name, got.Sources, f.post, f.artist)
	}
	if f.host != "" && (got.HostURL != f.host || got.ReferrerURL != f.referrer) {
		t.Errorf("%s: origin %s %s", f.name, got.HostURL, got.ReferrerURL)
	}
	if f.body == danbooruBody && got.Confidence < 0.95 {
		t.Errorf("%s: the MD5 did not confirm the name: %v", f.name, got.Confidence)
	}
}

// checkBatches compares the batches, newest first, with the names of
// their files.
func checkBatches(t *testing.T, svc *SourceService, ids map[string]c.FileID, want [][]string) {
	t.Helper()
	page, err := svc.Batches(0, 100)
	must(t, err)
	if page.Total != len(want) || len(page.Batches) != len(want) {
		t.Fatalf("%d batches, want %d: %+v", page.Total, len(want), page.Batches)
	}
	for i, names := range want {
		b := page.Batches[i]
		if b.Files != len(names) {
			t.Errorf("batch %d: %d files, want %v", i, b.Files, names)
		}
		for _, n := range names {
			got, err := svc.FileSource(int64(ids[n]))
			must(t, err)
			if got.Batch == nil || got.Batch.ID != b.ID {
				t.Errorf("%s: not in batch %d (%+v)", n, i, b)
			}
		}
	}
}

// New files are grouped around their time; a labelled batch takes none.
func TestSourcesGroupNewFilesAroundThem(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	root := filepath.Join(t.TempDir(), "lib")
	files := synthFiles()
	writeSynth(t, root, files)
	k := newRig(memlib.New(), platform.New(), platform.NewFiles(), aRun())
	ids := synthLibrary(t, k, root, files)
	src := NewSources(k.Lib, k.Files, aRun())
	k.UseSources(src)
	ctx := tctx
	src.Found(nil)
	must(t, src.pass(ctx))
	svc := NewSourceService(k.Origins)
	tw, err := svc.FileSource(int64(ids["t1.jpg"]))
	must(t, err)
	must(t, svc.SetBatchLabel(tw.Batch.ID, "  someone's thread "))
	before, err := svc.FileSource(int64(ids["c.png"]))
	must(t, err)

	more := []synthFile{
		{dir: "twitter", name: "t3.jpg", minute: 4, referrer: "https://x.com/someone/status/6", host: "https://pbs.twimg.com/media/C.jpg", site: "twitter"},
		{dir: "pixiv", name: "d.png", minute: 31, referrer: "https://www.pixiv.net/artworks/111", host: "https://i.pximg.net/img-original/111_p3.png", site: "pixiv"},
	}
	writeSynth(t, root, more)
	added := synthLibrary(t, k, root, append(files, more...))
	src.Found(dirsOf(t, k, root, "twitter", "pixiv"))
	must(t, src.pass(ctx))

	t3, err := svc.FileSource(int64(added["t3.jpg"]))
	must(t, err)
	if t3.Batch == nil || t3.Batch.ID == tw.Batch.ID || t3.Batch.Files != 1 {
		t.Errorf("a file next to a labelled batch: %+v", t3.Batch)
	}
	labelled, err := svc.FileSource(int64(ids["t2.jpg"]))
	must(t, err)
	if labelled.Batch.Label != "someone's thread" || labelled.Batch.Files != 2 {
		t.Errorf("the labelled batch %+v", labelled.Batch)
	}
	d, err := svc.FileSource(int64(added["d.png"]))
	must(t, err)
	if d.Batch == nil || d.Batch.ID != before.Batch.ID || d.Batch.Files != 2 {
		t.Errorf("a file within the gap joins and the batch keeps its ID: %+v, was %+v", d.Batch, before.Batch)
	}
	if err := svc.SetBatchLabel(99999, "x"); err == nil {
		t.Error("an unknown batch was labelled")
	}
}

// A file's first read by the worker, when its name carries an MD5, has
// its sources read again.
func TestProbedNameWithMD5IsReadAgain(t *testing.T) {
	t.Parallel()
	k, _, root := newRigAt(t)
	src := NewSources(k.Lib, k.Files, aRun())
	k.UseSources(src)
	ctx := tctx
	d, err := k.Lib.EnsureDir(ctx, root)
	must(t, err)
	must(t, k.Lib.SetLibrary(ctx, d.ID, true))
	name := danbooruMD5() + ".jpg"
	must(t, k.Lib.UpsertScan(ctx, root, []c.ScanEntry{{Name: name, Kind: c.KindImage, Size: 1, CreatedAt: s0}, {Name: "a.png", Kind: c.KindImage, Size: 1, CreatedAt: s0}}))
	src.Found(nil)
	must(t, src.pass(ctx))
	all, err := src.Files(ctx, nil)
	must(t, err)
	rows, err := k.Lib.Files(ctx, all)
	must(t, err)
	for _, f := range rows {
		k.Origins.Probed(ctx, f.ID)
	}
	unread, err := k.Lib.SourcesUnread(ctx, sources.Version(), all)
	must(t, err)
	if len(unread) != 1 {
		t.Errorf("read again: %v", unread)
	}
	must(t, src.pass(ctx))
	if unread, _ = k.Lib.SourcesUnread(ctx, sources.Version(), all); len(unread) != 0 {
		t.Errorf("the next pass reads it: %v", unread)
	}
}

// dirsOf are the folders below root with these names.
func dirsOf(t *testing.T, k *rig, root string, names ...string) []c.DirID {
	t.Helper()
	out := []c.DirID{}
	for _, n := range names {
		d, err := k.Lib.DirByPath(tctx, filepath.Join(root, n))
		must(t, err)
		out = append(out, d.ID)
	}
	return out
}

// Only files in library folders are read: not those of a folder the owner
// browses, even when the scans found it or a file there was probed.
func TestSourcesReadLibraryFoldersOnly(t *testing.T) {
	t.Parallel()
	k, _, root := newRigAt(t)
	src := NewSources(k.Lib, k.Files, aRun())
	k.UseSources(src)
	ctx := tctx
	sub := filepath.Join(root, "sub")
	must(t, k.Lib.UpsertScan(ctx, root, []c.ScanEntry{{Name: "a.png", Kind: c.KindImage, Size: 1, CreatedAt: s0}}))
	must(t, k.Lib.UpsertScan(ctx, sub, []c.ScanEntry{{Name: "c.jpg", Kind: c.KindImage, Size: 1, CreatedAt: s0}}))
	top, err := k.Lib.DirByPath(ctx, root)
	must(t, err)
	lib, err := k.Lib.DirByPath(ctx, sub)
	must(t, err)
	must(t, k.Lib.SetLibrary(ctx, lib.ID, true))
	ids := map[string]c.FileID{}
	for _, d := range []c.DirID{top.ID, lib.ID} {
		found, err := k.Lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{d}})
		must(t, err)
		rows, err := k.Lib.Files(ctx, found)
		must(t, err)
		ids[rows[0].Name] = rows[0].ID
	}
	unread := func() []c.FileID {
		got, err := k.Lib.SourcesUnread(ctx, sources.Version(), []c.FileID{ids["a.png"], ids["c.jpg"]})
		must(t, err)
		return got
	}
	src.Found([]c.DirID{top.ID, lib.ID})
	must(t, src.pass(ctx))
	if got := unread(); !slices.Equal(got, []c.FileID{ids["a.png"]}) {
		t.Errorf("after the scans found both folders: unread %v", got)
	}
	src.Reread(ctx, []c.FileID{ids["a.png"]})
	must(t, src.pass(ctx))
	if got := unread(); !slices.Equal(got, []c.FileID{ids["a.png"]}) {
		t.Errorf("after a re-read of the file outside: unread %v", got)
	}
}

// The panel says what named each file's site, and a pass that read files
// sends sources.changed, as does a label.
func TestSourcesSayWhatFoundTheSite(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	root := filepath.Join(t.TempDir(), "lib")
	files := synthFiles()
	writeSynth(t, root, files)
	k := newRig(memlib.New(), platform.New(), platform.NewFiles(), aRun())
	ev := &events{}
	k.UseEvents(ev.Add)
	t.Cleanup(k.SourcesChanged.Close)
	ids := synthLibrary(t, k, root, files)
	src := NewSources(k.Lib, k.Files, aRun())
	k.UseSources(src)
	src.Found(nil)
	must(t, src.pass(tctx))
	eventually(t, "sources.changed after a pass", func() bool { return ev.Count(api.EvSourcesChanged) == 1 })

	svc := NewSourceService(k.Origins)
	want := map[string][]string{
		"a.png":            {api.FoundOrigin},
		"123456789_p0.png": {api.FoundFilename},
		"photo.jpg":        {api.FoundSidecar},
		"x.png":            {},
	}
	for name, found := range want {
		got, err := svc.FileSource(int64(ids[name]))
		must(t, err)
		if !slices.Equal(got.Found, found) {
			t.Errorf("%s: found from %v, want %v", name, got.Found, found)
		}
	}
	got, err := svc.FileSource(int64(ids["a.png"]))
	must(t, err)
	must(t, svc.SetBatchLabel(got.Batch.ID, "armor"))
	eventually(t, "sources.changed after a label", func() bool { return ev.Count(api.EvSourcesChanged) == 2 })
}

// An extension's claim of a file shows as found by it, with the version
// that answered, marked older when another is installed now; one removed
// with what it found kept still shows.
func TestFileSourceSaysWhichExtensionFoundIt(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	root := filepath.Join(t.TempDir(), "lib")
	files := synthFiles()
	writeSynth(t, root, files)
	k := newRig(memlib.New(), platform.New(), platform.NewFiles(), aRun())
	ids := synthLibrary(t, k, root, files)
	src := NewSources(k.Lib, k.Files, aRun())
	k.UseSources(src)
	src.Found(nil)
	must(t, src.pass(tctx))
	file := ids["x.png"]
	must(t, k.Lib.InsertExtension(tctx, c.Extension{ID: "lookup", Version: "2.0.0", Form: c.ExtensionFolder, Manifest: []byte(`{}`)}))
	var put []c.Evidence
	for _, id := range []string{"lookup", "gone"} {
		ev, ok := sources.ExtraEvidence(file, sources.Extra{Model: sources.ExtraModel(id, "1.0.0"), Claims: []c.SourceClaim{
			{Site: "pixiv", PostURL: "https://www.pixiv.net/artworks/1", Artist: "ink", Confidence: 0.95},
		}})
		if !ok {
			t.Fatal("no evidence of the claim")
		}
		put = append(put, ev)
	}
	must(t, k.Lib.RewriteEvidence(tctx, put, nil))
	got, err := NewSourceService(k.Origins).FileSource(int64(file))
	must(t, err)
	want := []api.FoundBy{
		{Extension: "gone", Version: "1.0.0", Site: "pixiv", PostURL: "https://www.pixiv.net/artworks/1", Artist: "ink", Confidence: c.ExtensionCapDefault},
		{Extension: "lookup", Version: "1.0.0", Older: true, Site: "pixiv", PostURL: "https://www.pixiv.net/artworks/1", Artist: "ink", Confidence: c.ExtensionCapDefault},
	}
	for i := range got.FoundBy {
		got.FoundBy[i].AtMs = 0
	}
	if !slices.Equal(got.FoundBy, want) {
		t.Errorf("found by %+v, want %+v", got.FoundBy, want)
	}
}

// A file whose folder left the library shows no source and no batch in
// the panel, as the sites and batches leave it out; back in, it shows
// them again.
func TestFileSourceOfAFolderOutsideTheLibrary(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	root := filepath.Join(t.TempDir(), "lib")
	files := synthFiles()
	writeSynth(t, root, files)
	k := newRig(memlib.New(), platform.New(), platform.NewFiles(), aRun())
	ids := synthLibrary(t, k, root, files)
	src := NewSources(k.Lib, k.Files, aRun())
	k.UseSources(src)
	ctx := tctx
	src.Found(nil)
	must(t, src.pass(ctx))
	svc := NewSourceService(k.Origins)
	id := int64(ids["a.png"])
	if got, err := svc.FileSource(id); err != nil || !got.Read || got.Batch == nil {
		t.Fatalf("in the library: %+v, %v", got, err)
	}
	top, err := k.Lib.DirByPath(ctx, root)
	must(t, err)
	must(t, k.Lib.SetLibrary(ctx, top.ID, false))
	got, err := svc.FileSource(id)
	if err != nil || got.Read || got.Site != "" || len(got.Sources) != 0 || got.Batch != nil || got.HostURL != "" {
		t.Errorf("out of the library: %+v, %v", got, err)
	}
	must(t, k.Lib.SetLibrary(ctx, top.ID, true))
	if got, err := svc.FileSource(id); err != nil || !got.Read || got.Site != "pixiv" {
		t.Errorf("back in the library: %+v, %v", got, err)
	}
}

// Files whose recorded origin or sidecar holds NUL characters are read on
// the real store, which refuses a string holding one: a Zone.Identifier
// padded with NULs, a JSON sidecar with "\u0000", a UTF-16 text sidecar.
// Folder names with characters SQL quotes are read as any other.
func TestSourcesReadTextWithNulCharacters(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	ctx := tctx
	root := filepath.Join(t.TempDir(), "not library", "lib! 'one' [x]")
	host, post := "https://i.pximg.net/img-original/111_p0.png", "https://www.pixiv.net/artworks/111"
	files := []synthFile{{dir: "a!", name: "zone.png", host: host, referrer: post}, {dir: "a!", name: "json.png", minute: 1}, {dir: "b", name: "text.png", minute: 2}}
	for _, f := range files {
		writeFile(t, filepath.Join(root, f.dir, f.name), f.name)
	}
	zone := filepath.Join(root, "a!", "zone.png")
	writeFile(t, zone+":Zone.Identifier", "[ZoneTransfer]\r\nZoneId=3\r\nReferrerUrl="+post+"\r\nHostUrl="+host+"\x00\x00\x00")
	if _, ok, err := platform.NewFiles().ReadOrigin(tctx, zone); !ok || err != nil {
		t.Skipf("this disk keeps no Zone.Identifier streams (ok=%v err=%v)", ok, err)
	}
	writeFile(t, filepath.Join(root, "a!", "json.json"), `{"category":"pixiv","user":{"name":"some\u0000one"},"post_url":"`+post+`\u0000","tags":["sky\u0000"]}`)
	writeFile(t, filepath.Join(root, "b", "text.txt"), "\xff\xfes\x00k\x00y\x00,\x00 \x00c\x00l\x00o\x00u\x00d\x00")
	lib := dbtest.Opened(t, sqlitelib.Open, dbtest.Template(t, sqlitelib.Open, sqlitelib.FileName))
	k := newRig(lib, platform.New(), platform.NewFiles(), aRun())
	ids := synthLibrary(t, k, root, files)
	src := NewSources(k.Lib, k.Files, aRun())
	k.UseSources(src)
	src.Found(nil)
	must(t, src.pass(ctx))
	svc := NewSourceService(k.Origins)
	for name, id := range ids {
		got, err := svc.FileSource(int64(id))
		must(t, err)
		if !got.Read || got.Site != "pixiv" && name != "text.png" {
			t.Errorf("%s: read %v site %q", name, got.Read, got.Site)
		}
		if name == "zone.png" && got.HostURL != host {
			t.Errorf("%s: host %q", name, got.HostURL)
		}
	}
}

// The app's own metadata files are never read back as sidecars (ADR 0061
// §5.2): "x.reflib.json" is the JSON sidecar a reader would look for
// beside "x.reflib.png", and is skipped, while "y.json" beside "y.png"
// is read.
func TestSourcesSkipTheAppsOwnMetadataFiles(t *testing.T) {
	t.Parallel()
	root := filepath.Join(t.TempDir(), "lib")
	files := []synthFile{{dir: "a", name: "x.reflib.png"}, {dir: "a", name: "y.png", minute: 1}}
	for _, f := range files {
		writeFile(t, filepath.Join(root, f.dir, f.name), f.name)
	}
	side := `{"category":"pixiv","post_url":"https://www.pixiv.net/artworks/111"}`
	writeFile(t, filepath.Join(root, "a", "x.reflib.json"), side)
	writeFile(t, filepath.Join(root, "a", "y.json"), side)
	k := newRig(memlib.New(), platform.New(), platform.NewFiles(), aRun())
	ids := synthLibrary(t, k, root, files)
	src := NewSources(k.Lib, k.Files, aRun())
	k.UseSources(src)
	src.Found(nil)
	must(t, src.pass(tctx))
	svc := NewSourceService(k.Origins)
	for name, want := range map[string]string{"x.reflib.png": "", "y.png": "pixiv"} {
		got, err := svc.FileSource(int64(ids[name]))
		must(t, err)
		if got.Site != want {
			t.Errorf("%s: site %q, want %q", name, got.Site, want)
		}
	}
}

// failingBatches is a library whose batches cannot be saved.
type failingBatches struct{ c.Library }

func (failingBatches) SaveBatches(context.Context, []c.BatchID, []c.BatchGroup) error {
	return errors.New("refused")
}

// Files read by a pass that ended before it grouped them, by a failure or
// the app closed, are grouped by the next, which reads none.
func TestFilesReadBeforeAPassEndedAreGroupedByTheNext(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	root := filepath.Join(t.TempDir(), "lib")
	files := synthFiles()
	writeSynth(t, root, files)
	k := newRig(memlib.New(), platform.New(), platform.NewFiles(), aRun())
	src := NewSources(k.Lib, k.Files, aRun())
	k.UseSources(src)
	ctx := tctx
	src.Found(nil)
	must(t, src.pass(ctx)) // the empty library is grouped with this version
	ids := synthLibrary(t, k, root, files)

	cut := NewSources(failingBatches{k.Lib}, k.Files, aRun())
	k.UseSources(cut)
	cut.Found(nil)
	if err := cut.pass(ctx); err == nil {
		t.Fatal("the batches were saved")
	}
	svc := NewSourceService(k.Origins)
	batch := func() *api.Batch {
		got, err := svc.FileSource(int64(ids["a.png"]))
		must(t, err)
		return got.Batch
	}
	if batch() != nil {
		t.Fatal("the pass cut short grouped its files")
	}
	k.UseSources(src)
	src.Found(nil)
	must(t, src.pass(ctx))
	if batch() == nil {
		t.Error("the files read before the failure are in no batch")
	}
	if owed, err := setting.Read[bool](ctx, k.Lib, settingOwed); err != nil || owed {
		t.Errorf("a grouping is still owed: %v, %v", owed, err)
	}
}

// failingSaves is a library whose saves of one file's read fail.
type failingSaves struct {
	c.Library
	fails c.FileID
}

func (l failingSaves) SaveSourceRead(ctx context.Context, r c.SourceRead) error {
	if r.File == l.fails {
		return errors.New("refused")
	}
	return l.Library.SaveSourceRead(ctx, r)
}

// A file whose read cannot be saved fails alone: the pass reads the
// others and goes on to group them.
func TestSourcesOneFailedFileDoesNotStopThePass(t *testing.T) {
	testkit.Windows(t)
	t.Parallel()
	root := filepath.Join(t.TempDir(), "lib")
	files := synthFiles()
	writeSynth(t, root, files)
	k := newRig(memlib.New(), platform.New(), platform.NewFiles(), aRun())
	ids := synthLibrary(t, k, root, files)
	ctx := tctx
	src := NewSources(failingSaves{Library: k.Lib, fails: ids["b.png"]}, k.Files, aRun())
	k.UseSources(src)
	src.Found(nil)
	must(t, src.pass(ctx))
	all, err := src.Files(ctx, nil)
	must(t, err)
	unread, err := k.Lib.SourcesUnread(ctx, sources.Version(), all)
	must(t, err)
	if !slices.Equal(unread, []c.FileID{ids["b.png"]}) {
		t.Errorf("unread %v, want only b.png", unread)
	}
	got, err := NewSourceService(k.Origins).FileSource(int64(ids["a.png"]))
	must(t, err)
	if got.Batch == nil {
		t.Error("the pass did not group the files it read")
	}
}
