package libtest

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/conv"
	"reflib/internal/testkit"
)

// The extensions the owner registered and what they found
// (docs/design/extensions.md §14): an extension kept as given and replaced
// by its ID, keeping when it was added; switched, granted, scoped and seen
// by its ID; removed with or without its results. A result is one per
// file, extension and hook, goes with its file, follows it into another,
// and outlives its extension unless dropped, or dropped for one file.
var extensionTests = map[string]func(*testing.T, Store){
	"ExtensionsAreKeptAsGiven":               testExtensionsAreKeptAsGiven,
	"ExtensionsAreChangedByID":               testExtensionsAreChangedByID,
	"ExtensionsRefuseWhatIsNotOne":           testExtensionsRefuseWhatIsNotOne,
	"ExtensionResultsAreOneAFileAndHook":     testExtensionResultsAreOneAFileAndHook,
	"RemovingAnExtensionKeepsOrDropsResults": testRemovingAnExtensionKeepsOrDropsResults,
	"OneFilesResultsOfAnExtensionAreDropped": testOneFilesResultsOfAnExtensionAreDropped,
	"ExtensionResultsFollowTheirFiles":       testExtensionResultsFollowTheirFiles,
	"AnExtensionIsInsertedOnce":              testAnExtensionIsInsertedOnce,
	"AgreedAndVersionWriteOnlyTheirColumns":  testAgreedAndVersionWriteOnlyTheirColumns,
	"TagsAreReadByIDAndByName":               testTagsAreReadByIDAndByName,
}

// anExtension is an extension of the ID, an archive with every field set.
func anExtension(id string) c.Extension {
	return c.Extension{
		ID: id, Name: "Source lookup", Version: "0.1.0", Form: c.ExtensionArchive, Path: `C:\data\extensions\` + id,
		Manifest: json.RawMessage(`{"id":"` + id + `","version":"0.1.0"}`), ManifestSHA256: "aa11", ProgramSHA256: "bb22",
		Command: "node server.mjs --port {port}", Granted: json.RawMessage(`["file.facts","file.md5"]`),
		Scope: json.RawMessage(`{"all":true}`), On: true, CallKey: "key-1", Signer: "ed25519:abcd",
		Source:   "smidja-explorer-extensions",
		Previous: c.ExtensionPrevious{Path: `C:\data\before`, ManifestSHA256: "a0", ProgramSHA256: "b0", Signer: "ed25519:0b0b"},
		Added:    t0, Seen: t0.Add(time.Minute),
	}
}

// sameExtension compares two extensions, their times by instant and their
// JSON by its bytes.
func sameExtension(t *testing.T, what string, got, want c.Extension) {
	t.Helper()
	times := got.Added.Equal(want.Added) && got.Seen.Equal(want.Seen)
	jsonSame := string(got.Manifest) == string(want.Manifest) && string(got.Granted) == string(want.Granted) &&
		string(got.Scope) == string(want.Scope)
	if !times || !jsonSame || !sameFields(got, want) {
		t.Errorf("%s:\n got %+v\nwant %+v", what, got, want)
	}
}

// sameFields compares an extension's plain fields.
func sameFields(a, b c.Extension) bool {
	return a.ID == b.ID && a.Name == b.Name && a.Version == b.Version && a.Form == b.Form && a.Path == b.Path &&
		a.Address == b.Address && a.ManifestSHA256 == b.ManifestSHA256 && a.ProgramSHA256 == b.ProgramSHA256 &&
		a.Command == b.Command && a.On == b.On && a.CallKey == b.CallKey && a.Signer == b.Signer && a.Source == b.Source &&
		a.TakenOver == b.TakenOver && a.Level == b.Level && a.Previous == b.Previous
}

func extensionOf(t *testing.T, l Store, id string) c.Extension {
	t.Helper()
	e, err := l.Extension(ctx, id)
	testkit.Must(t, err)
	return e
}

func testExtensionsAreKeptAsGiven(t *testing.T, l Store) {
	full := anExtension("source-lookup")
	bare := c.Extension{ID: "dead-links", Form: c.ExtensionAddress, Address: "http://127.0.0.1:7000", Manifest: json.RawMessage(`{}`)}
	testkit.Must(t, l.InsertExtension(ctx, full))
	testkit.Must(t, l.InsertExtension(ctx, bare))
	sameExtension(t, "an extension with everything", extensionOf(t, l, "source-lookup"), full)
	// No grant and no scope are kept as none: [] and {}.
	got := extensionOf(t, l, "dead-links")
	if string(got.Granted) != "[]" || string(got.Scope) != "{}" {
		t.Errorf("no grant and no scope read back as %s and %s, want [] and {}", got.Granted, got.Scope)
	}
	sameExtension(t, "an extension with little", got, bare.Stored())
	all, err := l.Extensions(ctx)
	testkit.Must(t, err)
	if len(all) != 2 || all[0].ID != "dead-links" || all[1].ID != "source-lookup" {
		t.Errorf("the extensions are %+v, want dead-links then source-lookup", all)
	}
	if _, err := l.Extension(ctx, "nobody"); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown extension: %v, want ErrNoRow", err)
	}
}

func testExtensionsAreChangedByID(t *testing.T, l Store) {
	e := anExtension("source-lookup")
	testkit.Must(t, l.InsertExtension(ctx, e))
	testkit.Must(t, l.InsertExtension(ctx, anExtension("other")))
	seen := t0.Add(2 * time.Hour)
	testkit.Must(t, l.SetExtensionOn(ctx, e.ID, false))
	testkit.Must(t, l.SetExtensionGrant(ctx, e.ID, json.RawMessage(`["file.facts"]`)))
	testkit.Must(t, l.SetExtensionScope(ctx, e.ID, json.RawMessage(`{"dirs":[1]}`)))
	testkit.Must(t, l.SetExtensionSeen(ctx, e.ID, seen))
	testkit.Must(t, l.SetExtensionServed(ctx, e.ID, "2.0.0", nil, "ignored"))
	testkit.Must(t, l.SetExtensionSource(ctx, e.ID, "smidja-marketplace", true))
	testkit.Must(t, l.SetExtensionLevel(ctx, e.ID, "reviewed"))
	want := e
	want.On, want.Granted, want.Scope, want.Seen = false, json.RawMessage(`["file.facts"]`), json.RawMessage(`{"dirs":[1]}`), seen
	want.Version, want.Source, want.TakenOver, want.Level = "2.0.0", "smidja-marketplace", true, "reviewed"
	sameExtension(t, "after the changes", extensionOf(t, l, e.ID), want)
	testkit.Must(t, l.SetExtensionServed(ctx, e.ID, "2.1.0", json.RawMessage(`{"id":"served"}`), "Served"))
	want.Version, want.Manifest, want.Name = "2.1.0", json.RawMessage(`{"id":"served"}`), "Served"
	sameExtension(t, "after the served manifest", extensionOf(t, l, e.ID), want)
	sameExtension(t, "the other", extensionOf(t, l, "other"), anExtension("other"))
	for name, err := range map[string]error{
		"on":     l.SetExtensionOn(ctx, "nobody", true),
		"grant":  l.SetExtensionGrant(ctx, "nobody", json.RawMessage(`[]`)),
		"scope":  l.SetExtensionScope(ctx, "nobody", json.RawMessage(`{}`)),
		"seen":   l.SetExtensionSeen(ctx, "nobody", seen),
		"served": l.SetExtensionServed(ctx, "nobody", "1.0.0", json.RawMessage(`{}`), ""),
		"source": l.SetExtensionSource(ctx, "nobody", "x", false),
		"level":  l.SetExtensionLevel(ctx, "nobody", "signed"),
	} {
		if !errors.Is(err, c.ErrNoRow) {
			t.Errorf("%s of an unknown extension: %v, want ErrNoRow", name, err)
		}
	}
}

func testExtensionsRefuseWhatIsNotOne(t *testing.T, l Store) {
	files := libFiles(t, l, 1)
	bad := map[string]c.Extension{
		"no id":          {Form: c.ExtensionFolder, Manifest: json.RawMessage(`{}`)},
		"no form":        {ID: "x", Manifest: json.RawMessage(`{}`)},
		"no manifest":    {ID: "x", Form: c.ExtensionFolder},
		"a broken one":   {ID: "x", Form: c.ExtensionFolder, Manifest: json.RawMessage(`{"id":`)},
		"a broken scope": {ID: "x", Form: c.ExtensionFolder, Manifest: json.RawMessage(`{}`), Scope: json.RawMessage(`{`)},
	}
	for name, e := range bad {
		if err := l.InsertExtension(ctx, e); !errors.Is(err, c.ErrBadExtension) {
			t.Errorf("%s: %v, want ErrBadExtension", name, err)
		}
	}
	testkit.Must(t, l.InsertExtension(ctx, anExtension("x")))
	if err := l.SetExtensionGrant(ctx, "x", json.RawMessage(`[`)); !errors.Is(err, c.ErrBadExtension) {
		t.Errorf("a broken grant: %v, want ErrBadExtension", err)
	}
	if err := l.SetExtensionServed(ctx, "x", "1.0.0", json.RawMessage(`{`), ""); !errors.Is(err, c.ErrBadExtension) {
		t.Errorf("a broken served manifest: %v, want ErrBadExtension", err)
	}
	if err := l.PutExtensionResult(ctx, result(files[0], "x", "")); !errors.Is(err, c.ErrBadExtension) {
		t.Errorf("a result without a hook: %v, want ErrBadExtension", err)
	}
	if err := l.PutExtensionResult(ctx, result(9999, "x", "source.find")); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("a result of an unknown file: %v, want ErrNoRow", err)
	}
}

// result is a result of the file, extension and hook.
func result(f c.FileID, extension, hook string) c.ExtensionResult {
	return c.ExtensionResult{
		File: f, Extension: extension, Hook: hook, Version: "0.1.0",
		Payload: json.RawMessage(`{"claims":[{"site":"pixiv"}]}`), At: t0,
	}
}

// keys are results as file/extension/hook/version, in order.
func keys(rs []c.ExtensionResult) []string {
	return conv.Map(rs, func(r c.ExtensionResult) string {
		return key(r.File, r.Extension+"/"+r.Hook+"/"+r.Version)
	})
}

// key is a result's key as keys writes it.
func key(f c.FileID, rest string) string { return fmt.Sprintf("%d/%s", f, rest) }

// resultsFor is the results of the files, by file, then in each file's
// order.
func resultsFor(t *testing.T, l Store, files ...c.FileID) []c.ExtensionResult {
	t.Helper()
	got, err := l.ExtensionResultsFor(ctx, files)
	testkit.Must(t, err)
	out := []c.ExtensionResult{}
	for _, f := range slices.Sorted(maps.Keys(got)) {
		if len(got[f]) == 0 {
			t.Errorf("file %d is listed without a result", f)
		}
		out = append(out, got[f]...)
	}
	return out
}

// resultsOf is extension's results of the files, in resultsFor's order.
func resultsOf(t *testing.T, l Store, extension string, files ...c.FileID) []c.ExtensionResult {
	t.Helper()
	return slices.DeleteFunc(resultsFor(t, l, files...), func(r c.ExtensionResult) bool { return r.Extension != extension })
}

func sameResults(t *testing.T, what string, got []c.ExtensionResult, want ...string) {
	t.Helper()
	if k := keys(got); !slices.Equal(k, want) {
		t.Errorf("%s: %q, want %q", what, k, want)
	}
}

func testExtensionResultsAreOneAFileAndHook(t *testing.T, l Store) {
	files := libFiles(t, l, 3)
	a, b := files[0], files[1]
	testkit.Must(t, l.PutExtensionResult(ctx, result(b, "x", "source.find")))
	testkit.Must(t, l.PutExtensionResult(ctx, result(a, "y", "source.find")))
	testkit.Must(t, l.PutExtensionResult(ctx, result(a, "x", "source.find")))
	testkit.Must(t, l.PutExtensionResult(ctx, result(a, "x", "action")))
	again := result(a, "x", "source.find")
	again.Version, again.Payload, again.At = "0.2.0", json.RawMessage(`{"claims":[]}`), t0.Add(time.Hour)
	testkit.Must(t, l.PutExtensionResult(ctx, again))
	got := resultsFor(t, l, a, b, files[2])
	sameResults(t, "the results of the files", got,
		key(a, "x/action/0.1.0"), key(a, "x/source.find/0.2.0"), key(a, "y/source.find/0.1.0"), key(b, "x/source.find/0.1.0"))
	if r := got[1]; string(r.Payload) != `{"claims":[]}` || !r.At.Equal(again.At) {
		t.Errorf("the result replaced reads %s at %v, want the new one", r.Payload, r.At)
	}
	sameResults(t, "the results of x", resultsOf(t, l, "x", files...),
		key(a, "x/action/0.1.0"), key(a, "x/source.find/0.2.0"), key(b, "x/source.find/0.1.0"))
	sameResults(t, "the results of nobody", resultsOf(t, l, "nobody", files...))
}

func testRemovingAnExtensionKeepsOrDropsResults(t *testing.T, l Store) {
	files := libFiles(t, l, 2)
	for _, id := range []string{"kept", "dropped"} {
		testkit.Must(t, l.InsertExtension(ctx, anExtension(id)))
		for _, f := range files {
			testkit.Must(t, l.PutExtensionResult(ctx, result(f, id, "source.find")))
		}
	}
	gone, err := l.RemoveExtension(ctx, "kept", false)
	if err != nil || len(gone) != 0 {
		t.Errorf("removing and keeping the results: %v, %v", gone, err)
	}
	gone, err = l.RemoveExtension(ctx, "dropped", true)
	testkit.Must(t, err)
	if !slices.Equal(gone, files) {
		t.Errorf("removing with the results gave the files %v, want %v", gone, files)
	}
	if all, err := l.Extensions(ctx); err != nil || len(all) != 0 {
		t.Errorf("after both were removed: %+v, %v", all, err)
	}
	sameResults(t, "the results left", resultsFor(t, l, files...),
		key(files[0], "kept/source.find/0.1.0"), key(files[1], "kept/source.find/0.1.0"))
	if _, err := l.RemoveExtension(ctx, "nobody", true); err != nil {
		t.Errorf("removing an unknown extension: %v", err)
	}
}

func testOneFilesResultsOfAnExtensionAreDropped(t *testing.T, l Store) {
	files := libFiles(t, l, 2)
	a, b := files[0], files[1]
	testkit.Must(t, l.PutExtensionResult(ctx, result(a, "x", "source.find")))
	testkit.Must(t, l.PutExtensionResult(ctx, result(a, "x", "files.command")))
	testkit.Must(t, l.PutExtensionResult(ctx, result(a, "y", "source.find")))
	testkit.Must(t, l.PutExtensionResult(ctx, result(b, "x", "source.find")))
	went, err := l.DropExtensionResults(ctx, "x", a)
	if err != nil || !went {
		t.Errorf("dropping x's results of a: %v, %v", went, err)
	}
	sameResults(t, "the results left", resultsFor(t, l, a, b),
		key(a, "y/source.find/0.1.0"), key(b, "x/source.find/0.1.0"))
	for _, what := range []struct {
		extension string
		file      c.FileID
	}{{"x", a}, {"nobody", b}, {"x", 9999}} {
		if went, err := l.DropExtensionResults(ctx, what.extension, what.file); err != nil || went {
			t.Errorf("dropping %s's results of %d, which has none: %v, %v", what.extension, what.file, went, err)
		}
	}
}

func testExtensionResultsFollowTheirFiles(t *testing.T, l Store) {
	files := libFiles(t, l, 3)
	a, b, d := files[0], files[1], files[2]
	testkit.Must(t, l.PutExtensionResult(ctx, result(a, "x", "source.find")))
	testkit.Must(t, l.PutExtensionResult(ctx, result(a, "x", "action")))
	kept := result(b, "x", "source.find")
	kept.Version = "0.2.0"
	testkit.Must(t, l.PutExtensionResult(ctx, kept))
	testkit.Must(t, l.PutExtensionResult(ctx, result(d, "x", "source.find")))
	// a's copy goes: its results go to b, b's own winning a clash.
	testkit.Must(t, l.MergeDuplicate(ctx, 0, a, b))
	sameResults(t, "after a's copy went", resultsFor(t, l, a, b),
		key(b, "x/action/0.1.0"), key(b, "x/source.find/0.2.0"))
	// d's row goes: its results with it.
	gone(t, l, d)
	_, err := l.RemoveMissing(ctx, []c.FileID{d})
	testkit.Must(t, err)
	sameResults(t, "after d's row went", resultsOf(t, l, "x", files...), key(b, "x/action/0.1.0"), key(b, "x/source.find/0.2.0"))
}

func testAnExtensionIsInsertedOnce(t *testing.T, l Store) {
	first := anExtension("source-lookup")
	testkit.Must(t, l.InsertExtension(ctx, first))
	second := anExtension("source-lookup")
	second.Version, second.Path = "9.9.9", `C:\elsewhere`
	if err := l.InsertExtension(ctx, second); !errors.Is(err, c.ErrExists) {
		t.Errorf("a second insert: %v, want ErrExists", err)
	}
	sameExtension(t, "the first kept", extensionOf(t, l, first.ID), first)
	if err := l.InsertExtension(ctx, c.Extension{ID: "x"}); !errors.Is(err, c.ErrBadExtension) {
		t.Errorf("one not valid: %v, want ErrBadExtension", err)
	}
}

func testAgreedAndVersionWriteOnlyTheirColumns(t *testing.T, l Store) {
	e := anExtension("source-lookup")
	testkit.Must(t, l.InsertExtension(ctx, e))
	testkit.Must(t, l.SetExtensionOn(ctx, e.ID, false)) // a switch meanwhile stays
	read := c.ExtensionRead{
		Name: "Lookup", Version: "0.2.0", Address: "http://127.0.0.1:7001",
		Manifest: json.RawMessage(`{"id":"source-lookup","version":"0.2.0"}`), ManifestSHA256: "cc33", ProgramSHA256: "dd44",
	}
	testkit.Must(t, l.SetExtensionAgreed(ctx, e.ID, c.ExtensionAgreed{ExtensionRead: read, Granted: json.RawMessage(`["file.md5"]`), Command: "node x.mjs"}))
	want := e
	want.On, want.Name, want.Version, want.Address, want.Manifest = false, read.Name, read.Version, read.Address, read.Manifest
	want.ManifestSHA256, want.ProgramSHA256, want.Granted, want.Command = read.ManifestSHA256, read.ProgramSHA256, json.RawMessage(`["file.md5"]`), "node x.mjs"
	sameExtension(t, "after the agreement", extensionOf(t, l, e.ID), want)
	testkit.Must(t, l.SetExtensionVersion(ctx, e.ID, c.ExtensionVersion{ExtensionRead: read, Path: `C:\v2`, Level: "reviewed", Signer: e.Signer}))
	want.Previous = c.ExtensionPrevious{Path: e.Path, ManifestSHA256: "cc33", ProgramSHA256: "dd44", Signer: e.Signer} // as agreed to
	want.Path, want.Level = `C:\v2`, "reviewed"
	sameExtension(t, "a version keeping the grant", extensionOf(t, l, e.ID), want)
	testkit.Must(t, l.SetExtensionVersion(ctx, e.ID, c.ExtensionVersion{ExtensionRead: read, Path: `C:\v3`, Granted: json.RawMessage(`[]`), Signer: "ed25519:ffff"}))
	want.Previous.Path = `C:\v2`
	want.Path, want.Granted, want.Signer, want.Level = `C:\v3`, json.RawMessage(`[]`), "ed25519:ffff", ""
	sameExtension(t, "a version with a grant and a signer", extensionOf(t, l, e.ID), want)
	testkit.Must(t, l.SetExtensionVersion(ctx, e.ID, c.ExtensionVersion{ExtensionRead: read, Path: `C:\v2`}))
	want.Previous.Path, want.Previous.Signer = `C:\v3`, "ed25519:ffff"
	want.Path, want.Signer = `C:\v2`, ""
	sameExtension(t, "an unsigned version", extensionOf(t, l, e.ID), want)
	if err := l.SetExtensionAgreed(ctx, "nobody", c.ExtensionAgreed{ExtensionRead: read}); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("an unknown extension agreed: %v, want ErrNoRow", err)
	}
	if err := l.SetExtensionVersion(ctx, e.ID, c.ExtensionVersion{ExtensionRead: c.ExtensionRead{Manifest: json.RawMessage(`{`)}}); !errors.Is(err, c.ErrBadExtension) {
		t.Errorf("a broken manifest: %v, want ErrBadExtension", err)
	}
}

func testTagsAreReadByIDAndByName(t *testing.T, l Store) {
	step := newStep(t, l, "tag")
	cat, err := l.PutTag(ctx, step, c.Tag{Type: c.TagGeneral, Name: "Cat"})
	testkit.Must(t, err)
	dog, err := l.PutTag(ctx, step, c.Tag{Type: c.TagGeneral, Name: "dog"})
	testkit.Must(t, err)
	got, err := l.TagsByID(ctx, []c.TagID{cat, dog, 9999})
	testkit.Must(t, err)
	if len(got) != 2 || got[cat].Name != "Cat" || got[dog].Name != "dog" || got[cat].Type != c.TagGeneral {
		t.Errorf("by ID: %+v", got)
	}
	if id, err := l.TagNamed(ctx, c.TagGeneral, "cat"); err != nil || id != cat {
		t.Errorf("by name in another case: %d, %v; want %d", id, err, cat)
	}
	if _, err := l.TagNamed(ctx, c.TagArtist, "cat"); !errors.Is(err, c.ErrNoRow) {
		t.Errorf("of another type: %v, want ErrNoRow", err)
	}
}
