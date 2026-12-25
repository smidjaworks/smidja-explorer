package shape

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/testkit/golden"
)

var file = File{
	Ref: 42, Path: "Refs/cats/a.png", Name: "a.png", Folder: "Refs/cats", FullPath: `C:\Pictures\Refs\cats\a.png`,
	Kind: "image", Size: 123456, Added: "2026-12-01T09:30:00Z", Modified: "2026-11-30T18:05:00Z",
	Width: 1920, Height: 1080, Tags: []string{"cat", "sketch"},
}

var library = Library{
	App: "smidja-explorer", Version: "1.0.0", Shape: Version, Folders: []FolderCount{{Name: "Refs", Files: 3}},
	Files: 3, Ready: Ready{Vectors: 1, Descriptions: 0.667, Palettes: 1}, TagKinds: []string{"general", "artist"},
}

var tagDetail = TagDetail{
	Tag:    Tag{Name: "cat", Kind: "general", Aliases: []string{"kitty"}, Description: "Felines.", Uses: 2},
	Series: []string{"animals"}, Related: []Related{{Name: "sketch", Kind: "meta", Both: 1}}, Suggested: 4,
	Links: []TagLink{{URL: "https://example.com/cats", Title: "Cats"}},
}

var detail = FileDetail{
	File: file,
	Tags: []FileTag{
		{Name: "cat", Kind: "general", By: "hand"},
		{Name: "sketch", Kind: "meta", By: "accepted"},
		{Name: "Shen He", Kind: "character", By: "hand", Series: []string{"Genshin Impact"}},
	},
	Suggestions: []Suggested{{Name: "dog", Kind: "general", Confidence: 0.42, Producers: []string{"wd14"}}},
	Description: &Description{
		Text: "A cat asleep on a chair.", Fields: []DescriptionField{{Name: "subject", Value: "a cat"}},
		Model: "qwen3-vl-8b", State: "done",
	},
	Palette: []Swatch{{Hex: "#d8c3a5", Share: 0.4}},
	Metadata: []MetadataPart{{Code: "camera", Fields: []MetadataField{
		{Code: "taken", Origin: "exif", Name: "DateTimeOriginal", Text: "2026:11:30 18:05:00", At: "2026-11-30T18:05:00Z"},
		{Code: "exposure", Origin: "exif", Name: "ExposureTime", Exposure: &Exposure{Seconds: 0.004, FNumber: 2.8, ISO: 200, FocalMm: 35}},
		{Code: "location", Origin: "exif", Name: "GPS", Lat: 50.08, Lon: 14.42},
	}}},
	Sources: &Sources{
		Origin: "https://example.com/post/1",
		Posts:  []Post{{Site: "example", Artist: "someone", URL: "https://example.com/post/1", Caption: "Cat", Posted: "2026-11-29T12:00:00Z"}},
		Batch:  "2026-11-30 18:00", Sidecar: []string{"a.txt"},
	},
	Note:     "The owner's note.",
	Group:    &Group{Lead: "Refs/cats/a.png", Files: []GroupFile{{Path: "Refs/cats/a.png", Role: "lead"}, {Path: "Refs/cats/a.en.srt", Role: "subtitle", Label: "en"}}},
	Sequence: &Sequence{Name: "knight", Step: 3, Of: 5, Role: "shading", Others: []string{"knight_01.png", "knight_02.png", "knight_04.png", "knight_05.png"}},
}

// samples are every answer of the shape, filled in, by their golden
// file's name.
var samples = map[string]any{
	"listing": Listing{Folder: Folder{Path: "Refs", Name: "Refs", FullPath: `C:\Pictures\Refs`}, Folders: []Folder{{Path: "Refs/cats", Name: "cats", FullPath: `C:\Pictures\Refs\cats`}}, Files: []File{file}},
	"hits": Hits{Total: 1, Offset: 0, Files: []File{file}, Unknown: Unknown{
		UnknownTags: []string{"dgo"}, UnknownBatches: []string{"last week"}, UnknownKinds: []string{"picture"},
		UnknownColours: []string{"redd"}, UnknownSizes: []string{"big"},
		UnknownSites: []string{"nosuchsite"}, UnknownSequences: []string{"knight"},
		NoMinus: []string{"-site:pixiv"},
	}},
	"file":             detail,
	"tags":             Tags{Total: 1, Offset: 0, Tags: []Tag{tagDetail.Tag}},
	"tag":              tagDetail,
	"tag-files":        TagFiles{Tag: tagDetail, Files: []File{file}},
	"similar":          Similar{By: "look", Files: []SimilarFile{{File: file, Likeness: 0.913}}},
	"write":            Write{Files: 2, Tags: []string{"cat"}, Changed: 2},
	"library":          library,
	"collections":      Collections{Collections: []Collection{{Name: "Favourites", Favourites: true, Files: 3}, {Name: "Coats", Files: 12}}},
	"collection-write": CollectionWrite{Files: 2, Collection: "Coats", Changed: 1},
	"video":            File{Ref: 43, Path: "Refs/clips/walk.mp4", Name: "walk.mp4", Folder: "Refs/clips", Kind: "video", Size: 9000000, Added: "2026-12-01T09:30:00Z", Modified: "2026-11-30T18:05:00Z", Width: 1920, Height: 1080, DurationMs: 12500, Tags: []string{}},
	"copies": Copies{
		Copies: []Copy{
			{Made: "2026-12-04T08:12:00Z", Kind: "scheduled", Bytes: 412 << 20, FullPath: `C:\Users\me\AppData\Roaming\reflib\library.db.scheduled-20261204T081200.000Z.bak`},
			{Made: "2026-12-02T20:40:00Z", Kind: "update", Bytes: 409 << 20, FullPath: `C:\Users\me\AppData\Roaming\reflib\library.db.before-migration-20261202T204000.000Z.bak`},
		},
		Pending: &Copy{Made: "2026-12-02T20:40:00Z", Kind: "update", Bytes: 409 << 20, FullPath: `C:\Users\me\AppData\Roaming\reflib\library.db.before-migration-20261202T204000.000Z.bak`},
	},
	"extensions": Extensions{On: true, Extensions: []Extension{
		{ID: "dead-links", Name: "Dead links", Version: "1.0.0", Form: "folder", FullPath: `C:\Tools\dead-links`, On: true, Reach: "reachable"},
		{ID: "source-lookup", Name: "Source lookup", Version: "0.2.0", Form: "address", Address: "http://127.0.0.1:7890", Off: "failures", Reach: "failing", Failure: "error", FailureCode: "internal"},
	}},
	"checks": Checks{Target: "http://127.0.0.1:7890", Passed: false, Checks: []Check{
		{Check: "manifest", Path: "name", Status: "warn", Code: "key-missing", Detail: "cs:name"},
		{Check: "handshake", Status: "pass"},
		{Check: "hook", Hook: "source.find", Status: "fail", Kind: "timed_out", Detail: "no answer within 60s"},
	}},
	"status": Status{
		Library: library, Light: "run", Heavy: "paused", Reason: "", HeavyReason: "game", Until: "2026-12-04T12:00:00Z",
		PausedKinds: []string{"palette"},
		Jobs: []Job{
			{Kind: "describe", Model: "qwen3-vl-8b", State: "held", Reason: "game", Done: 10, Total: 40, Pending: 30, Failed: 1, Paused: false},
			{Kind: "describe", Role: "tagger", State: "idle", Reason: "not_in_use"},
		},
	},
}

// The golden files hold the shape byte for byte. A test that fails here
// means the public JSON changed: a new optional field keeps the version
// (run with -update); a field renamed, removed or meaning otherwise is a
// new Version, its goldens in a new testdata/v<Version> folder, and a
// line in ADR 0062. goldenFile is the golden file of name in this
// version's folder.
func goldenFile(name string) string {
	return filepath.Join("testdata", fmt.Sprintf("v%d", Version), name+".json")
}

func TestTheShapeIsItsGoldenFiles(t *testing.T) {
	replies := map[string]Reply{
		"error": {Shape: Version, Error: &Error{Code: CodeUnknownTag, Message: "no tag of that name", Name: "dogs", Closest: []string{"dog"}}},
	}
	for name, data := range samples {
		replies[name] = Reply{Shape: Version, Data: data}
	}
	for name, reply := range replies {
		got, err := json.MarshalIndent(reply, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, '\n')
		golden.Compare(t, goldenFile(name), got)
	}
}

func TestEveryGoldenFileIsOfThisVersion(t *testing.T) {
	dirs, err := os.ReadDir("testdata")
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range dirs {
		var v int
		if _, err := fmt.Sscanf(d.Name(), "v%d", &v); err != nil || v > Version {
			t.Errorf("testdata/%s: golden files of a version this package is not", d.Name())
		}
	}
	files, err := os.ReadDir(filepath.Dir(goldenFile("x")))
	if err != nil || len(files) != len(samples)+1 {
		t.Errorf("testdata/v%d holds %d files, want one for each sample and the error: %v", Version, len(files), err)
	}
}
