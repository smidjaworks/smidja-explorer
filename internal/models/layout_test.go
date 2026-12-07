package models

import (
	"testing"

	"reflib/internal/models/fetch"
)

// The root names the parts the downloader writes (the write probe, the
// files the uninstaller knows) by the downloader's own ending.
func TestThePartsEndAsTheDownloadersDo(t *testing.T) {
	if partSuffix != fetch.PartSuffix {
		t.Fatalf("the root's parts end in %q, the downloader's in %q", partSuffix, fetch.PartSuffix)
	}
}
