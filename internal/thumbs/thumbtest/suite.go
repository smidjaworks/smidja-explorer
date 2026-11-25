// Package thumbtest is the set of tests every contracts.ThumbStore must
// pass. The in-memory store and the SQLite one both run it, so a test
// written against the fake holds for the real store.
package thumbtest

import (
	"bytes"
	"context"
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
