// Package thumbtest is the set of tests every contracts.ThumbStore must
// pass. The in-memory store and the SQLite one both run it, so a test
// written against the fake holds for the real store.
package thumbtest

import (
	"bytes"
	"context"
	"slices"
	"testing"

	c "reflib/internal/contracts"
)

var ctx = context.Background()

// Run runs every test, each against a new, empty store from open.
func Run(t *testing.T, open func(t *testing.T) c.ThumbStore) {
	tests := map[string]func(*testing.T, c.ThumbStore){
		"NothingStoredIsAMiss":            testNothingStoredIsAMiss,
		"SizesAreStoredApart":             testSizesAreStoredApart,
		"AnotherVersionIsAMiss":           testAnotherVersionIsAMiss,
		"PutReplaces":                     testPutReplaces,
		"DeleteTakesEverySizeOfTheFiles":  testDeleteTakesEverySizeOfTheFiles,
		"BytesComeBackAsTheyWere":         testBytesComeBackAsTheyWere,
		"TheStoreKeepsItsOwnCopy":         testTheStoreKeepsItsOwnCopy,
		"AnEmptyThumbnailIsStillAHit":     testAnEmptyThumbnailIsStillAHit,
		"DeletingNothingAndUnknownIsFine": testDeletingNothingAndUnknownIsFine,
		"StoredVersionIsWhateverIsThere":  testStoredVersionIsWhateverIsThere,
		"APreviewIsKeptByVersion":         testAPreviewIsKeptByVersion,
		"DeleteTakesThePreviewToo":        testDeleteTakesThePreviewToo,
		"TrimKeepsTheRecentlyUsed":        testTrimKeepsTheRecentlyUsed,
		"TrimAlwaysKeepsTheLastUsed":      testTrimAlwaysKeepsTheLastUsed,
		"FileIDsPageThroughBothTables":    testFileIDsPageThroughBothTables,
		"FileIDsLimitZeroAndNegative":     testFileIDsLimitZeroAndNegative,
		"SpaceCountsWhatIsStored":         testSpaceCountsWhatIsStored,
		"CompactLeavesNothingFree":        testCompactLeavesNothingFree,
		"BytesAreSummedBySize":            testBytesAreSummedBySize,
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) { test(t, open(t)) })
	}
}

func put(t *testing.T, s c.ThumbStore, id c.FileID, size c.ThumbSize, version, webp string) {
	t.Helper()
	if err := s.Put(ctx, id, size, version, []byte(webp)); err != nil {
		t.Fatalf("put %d %s %s: %v", id, size, version, err)
	}
}

// want checks one read: the bytes, or a miss when webp is "".
func want(t *testing.T, s c.ThumbStore, id c.FileID, size c.ThumbSize, version, webp string) {
	t.Helper()
	got, ok, err := s.Get(ctx, id, size, version)
	if err != nil {
		t.Fatalf("get %d %s %s: %v", id, size, version, err)
	}
	if ok != (webp != "") || string(got) != webp {
		t.Errorf("get %d %s %s: %q, %v; want %q", id, size, version, got, ok, webp)
	}
}

func testNothingStoredIsAMiss(t *testing.T, s c.ThumbStore) {
	want(t, s, 1, c.ThumbNormal, "v1", "")
}

func testSizesAreStoredApart(t *testing.T, s c.ThumbStore) {
	put(t, s, 1, c.ThumbNormal, "v1", "normal")
	want(t, s, 1, c.ThumbLarge, "v1", "")
	put(t, s, 1, c.ThumbLarge, "v1", "large")
	put(t, s, 2, c.ThumbNormal, "v1", "other")
	want(t, s, 1, c.ThumbNormal, "v1", "normal")
	want(t, s, 1, c.ThumbLarge, "v1", "large")
	want(t, s, 2, c.ThumbNormal, "v1", "other")
}

func testAnotherVersionIsAMiss(t *testing.T, s c.ThumbStore) {
	put(t, s, 1, c.ThumbNormal, "v1", "old")
	want(t, s, 1, c.ThumbNormal, "v2", "")
	want(t, s, 1, c.ThumbNormal, "", "")
	want(t, s, 1, c.ThumbNormal, "v1", "old")
}

func testPutReplaces(t *testing.T, s c.ThumbStore) {
	put(t, s, 1, c.ThumbNormal, "v1", "old")
	put(t, s, 1, c.ThumbLarge, "v1", "large")
	put(t, s, 1, c.ThumbNormal, "v2", "new")
	want(t, s, 1, c.ThumbNormal, "v1", "")
	want(t, s, 1, c.ThumbNormal, "v2", "new")
	want(t, s, 1, c.ThumbLarge, "v1", "large") // the other size is left alone

	put(t, s, 1, c.ThumbNormal, "v2", "same version, new bytes")
	want(t, s, 1, c.ThumbNormal, "v2", "same version, new bytes")
}

func testDeleteTakesEverySizeOfTheFiles(t *testing.T, s c.ThumbStore) {
	for id := c.FileID(1); id <= 3; id++ {
		put(t, s, id, c.ThumbNormal, "v1", "n")
		put(t, s, id, c.ThumbLarge, "v1", "l")
	}
	if err := s.Delete(ctx, []c.FileID{1, 3}); err != nil {
		t.Fatal(err)
	}
	for _, id := range []c.FileID{1, 3} {
		want(t, s, id, c.ThumbNormal, "v1", "")
		want(t, s, id, c.ThumbLarge, "v1", "")
	}
	want(t, s, 2, c.ThumbNormal, "v1", "n")
	want(t, s, 2, c.ThumbLarge, "v1", "l")
}

func testBytesComeBackAsTheyWere(t *testing.T, s c.ThumbStore) {
	webp := make([]byte, 70_000) // every byte value, and more than one database page
	for i := range webp {
		webp[i] = byte(i * 7)
	}
	if err := s.Put(ctx, 1, c.ThumbNormal, "v1", webp); err != nil {
		t.Fatal(err)
	}
	got, ok, err := s.Get(ctx, 1, c.ThumbNormal, "v1")
	if err != nil || !ok || !bytes.Equal(got, webp) {
		t.Errorf("got %d bytes, %v, %v; want the %d bytes that were put", len(got), ok, err, len(webp))
	}
}

func testTheStoreKeepsItsOwnCopy(t *testing.T, s c.ThumbStore) {
	webp := []byte("abc")
	if err := s.Put(ctx, 1, c.ThumbNormal, "v1", webp); err != nil {
		t.Fatal(err)
	}
	webp[0] = 'x' // the caller reuses its buffer
	want(t, s, 1, c.ThumbNormal, "v1", "abc")
}

func testAnEmptyThumbnailIsStillAHit(t *testing.T, s c.ThumbStore) {
	if err := s.Put(ctx, 1, c.ThumbNormal, "v1", nil); err != nil {
		t.Fatal(err)
	}
	got, ok, err := s.Get(ctx, 1, c.ThumbNormal, "v1")
	if err != nil || !ok || len(got) != 0 {
		t.Errorf("got %q, %v, %v; want no bytes and ok", got, ok, err)
	}
}

func testDeletingNothingAndUnknownIsFine(t *testing.T, s c.ThumbStore) {
	put(t, s, 1, c.ThumbNormal, "v1", "kept")
	if err := s.Delete(ctx, nil); err != nil {
		t.Errorf("deleting nothing: %v", err)
	}
	if err := s.Delete(ctx, []c.FileID{99}); err != nil {
		t.Errorf("deleting a file that has no thumbnail: %v", err)
	}
	want(t, s, 1, c.ThumbNormal, "v1", "kept")
}

func testStoredVersionIsWhateverIsThere(t *testing.T, s c.ThumbStore) {
	if _, ok, err := s.StoredVersion(ctx, 1, c.ThumbLarge); err != nil || ok {
		t.Errorf("nothing stored: %v, %v; want a miss", ok, err)
	}
	put(t, s, 1, c.ThumbNormal, "v1", "n")
	put(t, s, 1, c.ThumbLarge, "v2", "l")
	for size, want := range map[c.ThumbSize]string{c.ThumbNormal: "v1", c.ThumbLarge: "v2"} {
		got, ok, err := s.StoredVersion(ctx, 1, size)
		if err != nil || !ok || got != want {
			t.Errorf("size %s: %q, %v, %v; want %q", size, got, ok, err, want)
		}
	}
}

func putPreview(t *testing.T, s c.ThumbStore, id c.FileID, version, jpeg string) {
	t.Helper()
	if err := s.PutPreview(ctx, id, version, []byte(jpeg)); err != nil {
		t.Fatalf("put preview %d %s: %v", id, version, err)
	}
}

// wantPreview checks one read of a preview: the bytes, or a miss when jpeg
// is "". A hit marks the preview used.
func wantPreview(t *testing.T, s c.ThumbStore, id c.FileID, version, jpeg string) {
	t.Helper()
	got, ok, err := s.GetPreview(ctx, id, version)
	if err != nil {
		t.Fatalf("get preview %d %s: %v", id, version, err)
	}
	if ok != (jpeg != "") || string(got) != jpeg {
		t.Errorf("get preview %d %s: %q, %v; want %q", id, version, got, ok, jpeg)
	}
}

func trim(t *testing.T, s c.ThumbStore, maxBytes int64) {
	t.Helper()
	if err := s.TrimPreviews(ctx, maxBytes); err != nil {
		t.Fatalf("trim to %d: %v", maxBytes, err)
	}
}

func testAPreviewIsKeptByVersion(t *testing.T, s c.ThumbStore) {
	wantPreview(t, s, 1, "v1", "")
	putPreview(t, s, 1, "v1", "old")
	wantPreview(t, s, 1, "v2", "")
	putPreview(t, s, 1, "v2", "new")
	wantPreview(t, s, 1, "v1", "")
	wantPreview(t, s, 1, "v2", "new")
	put(t, s, 1, c.ThumbNormal, "v2", "thumb") // a thumbnail is not a preview
	wantPreview(t, s, 1, "v2", "new")
	want(t, s, 1, c.ThumbNormal, "v2", "thumb")
}

func testDeleteTakesThePreviewToo(t *testing.T, s c.ThumbStore) {
	putPreview(t, s, 1, "v1", "one")
	putPreview(t, s, 2, "v1", "two")
	if err := s.Delete(ctx, []c.FileID{1}); err != nil {
		t.Fatal(err)
	}
	wantPreview(t, s, 1, "v1", "")
	wantPreview(t, s, 2, "v1", "two")
}

func testTrimKeepsTheRecentlyUsed(t *testing.T, s c.ThumbStore) {
	for id := c.FileID(1); id <= 4; id++ {
		putPreview(t, s, id, "v1", "0123456789") // 10 bytes each
	}
	wantPreview(t, s, 1, "v1", "0123456789") // 1 is now the most recently used
	trim(t, s, 40)                           // all fit
	trim(t, s, 25)                           // 1 and 4 stay, 3 and 2 go
	wantPreview(t, s, 2, "v1", "")
	wantPreview(t, s, 3, "v1", "")
	wantPreview(t, s, 4, "v1", "0123456789")
	wantPreview(t, s, 1, "v1", "0123456789")
}

func testTrimAlwaysKeepsTheLastUsed(t *testing.T, s c.ThumbStore) {
	putPreview(t, s, 1, "v1", "an old one")
	putPreview(t, s, 2, "v1", "larger than the cap")
	trim(t, s, 5)
	wantPreview(t, s, 1, "v1", "")
	wantPreview(t, s, 2, "v1", "larger than the cap")
	trim(t, s, 0)
	wantPreview(t, s, 2, "v1", "larger than the cap")
}

func fileIDs(t *testing.T, s c.ThumbStore, after c.FileID, limit int) []c.FileID {
	t.Helper()
	ids, err := s.FileIDs(ctx, after, limit)
	if err != nil {
		t.Fatalf("file IDs after %d: %v", after, err)
	}
	return ids
}

func testFileIDsPageThroughBothTables(t *testing.T, s c.ThumbStore) {
	if got := fileIDs(t, s, 0, 10); len(got) != 0 {
		t.Errorf("an empty store: %v", got)
	}
	put(t, s, 5, c.ThumbNormal, "v1", "n")
	put(t, s, 5, c.ThumbLarge, "v1", "l") // one file, listed once
	put(t, s, 2, c.ThumbNormal, "v1", "n")
	putPreview(t, s, 9, "v1", "only a preview")
	putPreview(t, s, 2, "v1", "and a thumbnail")
	put(t, s, 7, c.ThumbLarge, "v1", "l")
	if got := fileIDs(t, s, 0, 3); !slices.Equal(got, []c.FileID{2, 5, 7}) {
		t.Errorf("first page: %v; want [2 5 7]", got)
	}
	if got := fileIDs(t, s, 7, 3); !slices.Equal(got, []c.FileID{9}) {
		t.Errorf("second page: %v; want [9]", got)
	}
	if got := fileIDs(t, s, 9, 3); len(got) != 0 {
		t.Errorf("after the last: %v", got)
	}
}

func space(t *testing.T, s c.ThumbStore) c.StoreSpace {
	t.Helper()
	got, err := s.Space(ctx)
	if err != nil {
		t.Fatalf("space: %v", err)
	}
	return got
}

// fill puts n thumbnails of 20 KB each, files 1 to n.
func fill(t *testing.T, s c.ThumbStore, n int) {
	t.Helper()
	webp := bytes.Repeat([]byte{7}, 20_000)
	for id := c.FileID(1); id <= c.FileID(n); id++ {
		if err := s.Put(ctx, id, c.ThumbNormal, "v1", webp); err != nil {
			t.Fatal(err)
		}
	}
}

func testSpaceCountsWhatIsStored(t *testing.T, s c.ThumbStore) {
	before := space(t, s)
	fill(t, s, 50)
	after := space(t, s)
	if grew := after.Used() - before.Used(); grew < 50*20_000 {
		t.Errorf("50 thumbnails of 20 KB used %d bytes more; want at least 1,000,000", grew)
	}
	if after.Free < 0 || after.Free > after.Bytes {
		t.Errorf("free %d of %d", after.Free, after.Bytes)
	}
}

func testCompactLeavesNothingFree(t *testing.T, s c.ThumbStore) {
	fill(t, s, 50)
	full := space(t, s)
	ids := make([]c.FileID, 40)
	for i := range ids {
		ids[i] = c.FileID(i + 1)
	}
	if err := s.Delete(ctx, ids); err != nil {
		t.Fatal(err)
	}
	if freed := full.Used() - space(t, s).Used(); freed < 40*20_000 {
		t.Errorf("deleting 40 thumbnails of 20 KB freed %d bytes; want at least 800,000", freed)
	}
	free := int64(1)
	for steps := 0; free > 0; steps++ {
		if steps == 100 {
			t.Fatalf("still %d bytes free after 100 steps", free)
		}
		var err error
		if free, err = s.Compact(ctx, 100_000); err != nil {
			t.Fatal(err)
		}
	}
	if got := space(t, s); got.Free != 0 || got.Bytes > full.Bytes-40*20_000 {
		t.Errorf("compacted: %d bytes, %d free; want at most %d, none free", got.Bytes, got.Free, full.Bytes-40*20_000)
	}
	want(t, s, 50, c.ThumbNormal, "v1", string(bytes.Repeat([]byte{7}, 20_000)))
}

func testFileIDsLimitZeroAndNegative(t *testing.T, s c.ThumbStore) {
	put(t, s, 5, c.ThumbNormal, "v1", "n")
	putPreview(t, s, 2, "v1", "p")
	if got := fileIDs(t, s, 0, 0); len(got) != 0 {
		t.Errorf("limit 0: %v, want none", got)
	}
	if got := fileIDs(t, s, 0, -1); !slices.Equal(got, []c.FileID{2, 5}) {
		t.Errorf("limit -1: %v, want every one", got)
	}
}

func testBytesAreSummedBySize(t *testing.T, s c.ThumbStore) {
	if got, err := s.Bytes(ctx); err != nil || got != (c.ThumbBytes{}) {
		t.Errorf("an empty store: %+v, %v", got, err)
	}
	put(t, s, 1, c.ThumbNormal, "v1", "aaaa")
	put(t, s, 2, c.ThumbNormal, "v1", "bbbbbb")
	put(t, s, 1, c.ThumbLarge, "v1", "cccccccc")
	put(t, s, 2, c.ThumbNormal, "v2", "dd") // replaces the six bytes
	if err := s.PutPreview(ctx, 1, "p1", []byte("eeeeeeeeee")); err != nil {
		t.Fatal(err)
	}
	got, err := s.Bytes(ctx)
	if want := (c.ThumbBytes{Normal: 6, Large: 8, Previews: 10}); err != nil || got != want {
		t.Errorf("bytes: %+v, %v; want %+v", got, err, want)
	}
	if err := s.Delete(ctx, []c.FileID{1}); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Bytes(ctx); err != nil || got != (c.ThumbBytes{Normal: 2}) {
		t.Errorf("after file 1 went: %+v, %v", got, err)
	}
}
