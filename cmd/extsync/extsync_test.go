package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"reflib/cmd/internal/sibling"
)

// moduleRoot is this module's root, seen from the test's folder.
const moduleRoot = "../.."

// TestTheCopiesAreTheSharedFiles holds the copies to the files of the commit
// SOURCE names, wherever smidja-extensions beside the module stands now:
// every copy byte for byte, and none missing or left over.
func TestTheCopiesAreTheSharedFiles(t *testing.T) {
	src, err := readSource(moduleRoot)
	if err != nil {
		t.Fatal(err)
	}
	from := sharedAt(t, src.Commit)
	names, err := gitFiles(from, src.Commit)
	if err != nil {
		t.Fatal(err)
	}
	if want := pick(names); !reflect.DeepEqual(src.Copies, want) {
		t.Errorf("SOURCE lists %d copies, the commit has %d to copy: run wails3 task ext:sync", len(src.Copies), len(want))
	}
	for _, c := range src.Copies {
		want, err := gitShow(from, src.Commit, c.From)
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join(moduleRoot, filepath.FromSlash(c.To)))
		if err != nil {
			t.Errorf("%s: %v", c.To, err)
			continue
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s differs from %s at %s: run wails3 task ext:sync", c.To, c.From, src.Commit[:12])
		}
	}
}

// TestNothingNewerWaitsToBeCopied says, by a skip and never a failure, that
// smidja-extensions changed a copied file since SOURCE's commit: it changes
// first, and the copies follow when the app takes the change. Its documents
// alone changed say nothing.
func TestNothingNewerWaitsToBeCopied(t *testing.T) {
	src, err := readSource(moduleRoot)
	if err != nil {
		t.Fatal(err)
	}
	from := sharedAt(t, src.Commit)
	out, err := sibling.Git(from, "diff", "--name-only", "--no-renames", src.Commit, "HEAD", "--", schemaPath, examples, packages)
	if err != nil {
		t.Fatal(err)
	}
	if newer := pick(strings.Fields(string(out))); len(newer) > 0 {
		t.Skipf("%d copied files changed in %s since %s (%s, ...): wails3 task ext:sync copies them", len(newer), from, src.Commit[:12], newer[0].From)
	}
}

// sharedAt finds smidja-extensions, holding commit, or skips saying why.
func sharedAt(t *testing.T, commit string) string {
	t.Helper()
	from, err := sibling.Find(moduleRoot, sharedName)
	if err != nil {
		t.Skip(err)
	}
	if _, err := sibling.Git(from, "cat-file", "-e", commit+"^{commit}"); err != nil {
		t.Skipf("%s lacks the commit SOURCE names: %v", from, err)
	}
	return from
}

func TestSourceReadsBackAsWritten(t *testing.T) {
	src := Source{Commit: "eec2868c", Copies: []Copy{
		{"schema/explorer-1.json", "internal/extensions/schema/explorer-1.json"},
		{"examples/explorer/manifest.json", "internal/extensions/testdata/manifest.json"},
	}}
	got, err := parseSource(src.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, src) {
		t.Errorf("read back %+v, wrote %+v", got, src)
	}
}

func TestABrokenSourceIsRefused(t *testing.T) {
	for _, text := range []string{"", "# a note only\n", "commit abc\nnot a copy\n"} {
		if _, err := parseSource([]byte(text)); err == nil {
			t.Errorf("%q was read", text)
		}
	}
}

func TestPickCopiesTheSchemaTheExamplesTheUseCasesAndThePackages(t *testing.T) {
	got := pick([]string{
		"schema/explorer-1.json",
		"schema/core-1.json",
		"examples/explorer/manifest.json",
		"examples/explorer/notes.md",
		"examples/explorer/use-cases/index.json",
		"examples/explorer/use-cases/deeper/x.json",
		"testdata/packages/verdicts.json",
		"testdata/packages/good-signed.smidja-extension",
		"testdata/other/x.json",
	})
	want := []Copy{
		{"schema/explorer-1.json", "internal/extensions/schema/explorer-1.json"},
		{"examples/explorer/manifest.json", "internal/extensions/testdata/manifest.json"},
		{"examples/explorer/use-cases/index.json", "internal/extensions/testdata/use-cases/index.json"},
		{"testdata/packages/verdicts.json", "internal/extensions/testdata/packages/verdicts.json"},
		{"testdata/packages/good-signed.smidja-extension", "internal/extensions/testdata/packages/good-signed.smidja-extension"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("picked %v, want %v", got, want)
	}
}

func TestDroppedAreTheCopiesNoLongerListed(t *testing.T) {
	old := Source{Copies: []Copy{{"a", "x/a"}, {"b", "x/b"}}}
	now := Source{Copies: []Copy{{"a", "x/a"}}}
	if got := now.dropped(old); !slices.Equal(got, []Copy{{"b", "x/b"}}) {
		t.Errorf("dropped %v", got)
	}
}
