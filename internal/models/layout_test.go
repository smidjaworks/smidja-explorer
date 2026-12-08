package models

import (
	"path/filepath"
	"slices"
	"testing"

	"reflib/internal/models/fetch"
)

// The root names the parts the downloader writes (the write probe, the
// files the uninstaller knows) by the downloader's own ending.
func TestThePartsEndAsTheDownloadersDo(t *testing.T) {
	t.Parallel()
	if partSuffix != fetch.PartSuffix {
		t.Fatalf("the root's parts end in %q, the downloader's in %q", partSuffix, fetch.PartSuffix)
	}
}

// The picture with a face is one of a face model's own files, so it goes
// with the model and the uninstaller knows it; no other model has it.
func TestTheFacePictureIsAFaceModelsOwnFile(t *testing.T) {
	t.Parallel()
	cat, _ := BuiltIn()
	for id, want := range map[string]bool{"yunet-2023mar": true, "auraface-v1": true, "joytag-v1": false} {
		e, _ := cat.Entry(id)
		has := slices.ContainsFunc(OwnFiles(e, `C:\m`), func(f OwnFile) bool {
			return filepath.Base(f.Path) == "portrait.jpg" && f.SHA256 != ""
		})
		if has != want {
			t.Errorf("%s: the picture among its files %v, want %v", id, has, want)
		}
	}
}
