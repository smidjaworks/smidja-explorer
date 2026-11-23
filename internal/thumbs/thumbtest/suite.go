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
