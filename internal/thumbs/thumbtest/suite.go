// Package thumbtest is the set of tests every contracts.ThumbStore must
// pass. The in-memory store and the SQLite one both run it, so a test
// written against the fake holds for the real store.
package thumbtest

import (
	"bytes"
	"context"
	"math/rand/v2"
	"slices"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/suite"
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
		"APreviewIsKeptByVersion":         of(previews, testACachedPictureIsKeptByVersion),
		"DeleteTakesThePreviewToo":        of(previews, testDeleteTakesTheCachedPictureToo),
		"TrimKeepsTheRecentlyUsed":        of(previews, testTrimKeepsTheRecentlyUsed),
		"TrimAlwaysKeepsTheLastUsed":      of(previews, testTrimAlwaysKeepsTheLastUsed),
		"AnAnimationIsKeptByVersion":      of(animations, testACachedPictureIsKeptByVersion),
		"DeleteTakesTheAnimationToo":      of(animations, testDeleteTakesTheCachedPictureToo),
		"TrimKeepsTheAnimationsUsed":      of(animations, testTrimKeepsTheRecentlyUsed),
		"TrimKeepsTheLastAnimation":       of(animations, testTrimAlwaysKeepsTheLastUsed),
		"TheCachesAreApart":               testTheCachesAreApart,
		"FileIDsPageThroughBothTables":    testFileIDsPageThroughBothTables,
		"FileIDsLimitZeroAndNegative":     testFileIDsLimitZeroAndNegative,
		"SpaceCountsWhatIsStored":         testSpaceCountsWhatIsStored,
		"CompactLeavesNothingFree":        testCompactLeavesNothingFree,
		"BytesAreSummedBySize":            testBytesAreSummedBySize,
		"AVeryLargeThumbnail":             testAVeryLargeThumbnail,
	}
	suite.Run(t, open, tests)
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

// cache is one of the store's two caches of a picture per file, the
// previews and the animations: the same tests run over each.
type cache struct {
	name string
	put  func(s c.ThumbStore, ctx context.Context, id c.FileID, version string, data []byte) error
	get  func(s c.ThumbStore, ctx context.Context, id c.FileID, version string) ([]byte, bool, error)
	trim func(s c.ThumbStore, ctx context.Context, maxBytes int64) error
}

var (
	previews   = cache{"preview", c.ThumbStore.PutPreview, c.ThumbStore.GetPreview, c.ThumbStore.TrimPreviews}
	animations = cache{"animation", c.ThumbStore.PutAnimation, c.ThumbStore.GetAnimation, c.ThumbStore.TrimAnimations}
)

// of is a test of a cache as a test of the store.
func of(k cache, test func(*testing.T, c.ThumbStore, cache)) func(*testing.T, c.ThumbStore) {
	return func(t *testing.T, s c.ThumbStore) { test(t, s, k) }
}

func putCached(t *testing.T, s c.ThumbStore, k cache, id c.FileID, version, data string) {
	t.Helper()
	if err := k.put(s, ctx, id, version, []byte(data)); err != nil {
		t.Fatalf("put %s %d %s: %v", k.name, id, version, err)
	}
}

// wantCached checks one read of a cache: the bytes, or a miss when data is
// "". A hit marks the picture used.
func wantCached(t *testing.T, s c.ThumbStore, k cache, id c.FileID, version, data string) {
	t.Helper()
	got, ok, err := k.get(s, ctx, id, version)
	if err != nil {
		t.Fatalf("get %s %d %s: %v", k.name, id, version, err)
	}
	if ok != (data != "") || string(got) != data {
		t.Errorf("get %s %d %s: %q, %v; want %q", k.name, id, version, got, ok, data)
	}
}

func putPreview(t *testing.T, s c.ThumbStore, id c.FileID, version, jpeg string) {
	t.Helper()
	putCached(t, s, previews, id, version, jpeg)
}

func trim(t *testing.T, s c.ThumbStore, k cache, maxBytes int64) {
	t.Helper()
	if err := k.trim(s, ctx, maxBytes); err != nil {
		t.Fatalf("trim the %ss to %d: %v", k.name, maxBytes, err)
	}
}

func testACachedPictureIsKeptByVersion(t *testing.T, s c.ThumbStore, k cache) {
	wantCached(t, s, k, 1, "v1", "")
	putCached(t, s, k, 1, "v1", "old")
	wantCached(t, s, k, 1, "v2", "")
	putCached(t, s, k, 1, "v2", "new")
	wantCached(t, s, k, 1, "v1", "")
	wantCached(t, s, k, 1, "v2", "new")
	put(t, s, 1, c.ThumbNormal, "v2", "thumb") // a thumbnail is not in a cache
	wantCached(t, s, k, 1, "v2", "new")
	want(t, s, 1, c.ThumbNormal, "v2", "thumb")
}

func testDeleteTakesTheCachedPictureToo(t *testing.T, s c.ThumbStore, k cache) {
	putCached(t, s, k, 1, "v1", "one")
	putCached(t, s, k, 2, "v1", "two")
	if err := s.Delete(ctx, []c.FileID{1}); err != nil {
		t.Fatal(err)
	}
	wantCached(t, s, k, 1, "v1", "")
	wantCached(t, s, k, 2, "v1", "two")
}

func testTrimKeepsTheRecentlyUsed(t *testing.T, s c.ThumbStore, k cache) {
	for id := c.FileID(1); id <= 4; id++ {
		putCached(t, s, k, id, "v1", "0123456789") // 10 bytes each
	}
	wantCached(t, s, k, 1, "v1", "0123456789") // 1 is now the most recently used
	trim(t, s, k, 40)                          // all fit
	trim(t, s, k, 25)                          // 1 and 4 stay, 3 and 2 go
	wantCached(t, s, k, 2, "v1", "")
	wantCached(t, s, k, 3, "v1", "")
	wantCached(t, s, k, 4, "v1", "0123456789")
	wantCached(t, s, k, 1, "v1", "0123456789")
}

func testTrimAlwaysKeepsTheLastUsed(t *testing.T, s c.ThumbStore, k cache) {
	putCached(t, s, k, 1, "v1", "an old one")
	putCached(t, s, k, 2, "v1", "larger than the cap")
	trim(t, s, k, 5)
	wantCached(t, s, k, 1, "v1", "")
	wantCached(t, s, k, 2, "v1", "larger than the cap")
	trim(t, s, k, 0)
	wantCached(t, s, k, 2, "v1", "larger than the cap")
}

// A file's preview and its animation are two pictures: neither replaces
// the other, and trimming one cache leaves the other whole.
func testTheCachesAreApart(t *testing.T, s c.ThumbStore) {
	putCached(t, s, previews, 1, "v1", "a preview")
	putCached(t, s, animations, 1, "v1", "an animation")
	putCached(t, s, animations, 2, "v1", "another")
	trim(t, s, animations, 0)
	wantCached(t, s, previews, 1, "v1", "a preview")
	wantCached(t, s, animations, 1, "v1", "")
	wantCached(t, s, animations, 2, "v1", "another")
	trim(t, s, previews, 0)
	wantCached(t, s, previews, 1, "v1", "a preview")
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
	putCached(t, s, animations, 7, "v1", "an animation and a thumbnail")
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
	putCached(t, s, animations, 1, "a1", "fffffffffffff")
	got, err := s.Bytes(ctx)
	if want := (c.ThumbBytes{Normal: 6, Large: 8, Previews: 10, Animations: 13}); err != nil || got != want {
		t.Errorf("bytes: %+v, %v; want %+v", got, err, want)
	}
	if err := s.Delete(ctx, []c.FileID{1}); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Bytes(ctx); err != nil || got != (c.ThumbBytes{Normal: 2}) {
		t.Errorf("after file 1 went: %+v, %v", got, err)
	}
}

// A thumbnail far larger than any real one: the SQLite store writes the
// bytes into the statement, and that must not run into a limit.
func testAVeryLargeThumbnail(t *testing.T, s c.ThumbStore) {
	webp := make([]byte, 4<<20)
	_, _ = rand.NewChaCha8([32]byte{1}).Read(webp)
	if err := s.Put(ctx, 1, c.ThumbLarge, "v1", webp); err != nil {
		t.Fatal(err)
	}
	got, ok, err := s.Get(ctx, 1, c.ThumbLarge, "v1")
	if err != nil || !ok || !bytes.Equal(got, webp) {
		t.Errorf("got %d bytes, %v, %v", len(got), ok, err)
	}
}
