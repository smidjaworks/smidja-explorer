package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/testkit"
	"reflib/internal/update"
)

const repo = "../.."

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func write(t *testing.T, root, file, text string) {
	t.Helper()
	path := inRoot(root, file)
	must(t, os.MkdirAll(filepath.Dir(path), 0o755))
	must(t, os.WriteFile(path, []byte(text), 0o644))
}

// Every file that names the version names the same one: the app says its own, the installer's name and its
// uninstall entry take info.json's, and an update is offered only when the two agree.
func TestEveryFileNamesTheSameVersion(t *testing.T) {
	t.Parallel()
	version, err := currentVersion(repo)
	must(t, err)
	if version != update.Version {
		t.Errorf("the files say %s, the app %s", version, update.Version)
	}
}

func TestTheVersionHasItsNotesInBothLanguages(t *testing.T) {
	t.Parallel()
	text, err := notes(repo, update.Version)
	must(t, err)
	if strings.Contains(string(text), ".md)") || !strings.Contains(string(text), "]("+guideSite) {
		t.Errorf("the notes link the guide's files, not the site:\n%s", text)
	}
}

func TestSettingTheVersionChangesEveryPlaceAndNothingElse(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	for _, p := range places {
		data, err := os.ReadFile(inRoot(repo, p.file))
		must(t, err)
		write(t, root, p.file, string(data))
	}
	must(t, setVersion(root, "12.0.3"))
	got, err := currentVersion(root)
	must(t, err)
	if got != "12.0.3" {
		t.Fatalf("version %s after setting 12.0.3", got)
	}
	must(t, setVersion(root, update.Version))
	for _, p := range places {
		was, err := os.ReadFile(inRoot(repo, p.file))
		must(t, err)
		now, err := os.ReadFile(inRoot(root, p.file))
		must(t, err)
		if string(was) != string(now) {
			t.Errorf("%s: not as it was after setting the version back", p.file)
		}
	}
}

func TestAFileThatDisagreesIsNamed(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	for _, p := range places {
		data, err := os.ReadFile(inRoot(repo, p.file))
		must(t, err)
		write(t, root, p.file, string(data))
	}
	write(t, root, "site/site.json", `{ "version": "9.9.9" }`)
	if _, err := currentVersion(root); err == nil || !strings.Contains(err.Error(), "site/site.json says 9.9.9") {
		t.Errorf("error %v", err)
	}
}

// keyed is a root with built files, and a key made as the owner makes it.
func keyed(t *testing.T) (root string, s settings) {
	t.Helper()
	root = t.TempDir()
	file := filepath.Join(t.TempDir(), "release.pem")
	pub, key, err := ed25519.GenerateKey(nil)
	must(t, err)
	must(t, writeKey(file, key))
	t.Setenv(keyEnv, file)
	for _, lang := range []string{"en", "cs"} {
		write(t, root, "docs/guide/"+lang+"/whats-new.md", "---\nid: guide.whats-new\n---\n\n# What is new\n\n## Version 1.2.0\n\n- New. See [Views](views.md#sort).\n")
	}
	write(t, root, "bin/"+update.InstallerName("1.2.0"), "installer")
	write(t, root, "bin/portable/"+zipName, "zip")
	return root, settings{Updates: "https://example.test/latest", PublicKey: base64.StdEncoding.EncodeToString(pub)}
}

func TestAPackedReleasePassesTheAppsOwnCheck(t *testing.T) {
	testkit.Windows(t)
	root, s := keyed(t)
	key, err := readKey(s)
	must(t, err)
	dir := releaseFolder(root, "1.2.0")
	must(t, pack(root, dir, "1.2.0", key))
	must(t, verify(dir, "1.2.0", s))
	text, err := os.ReadFile(filepath.Join(dir, notesName))
	must(t, err)
	if want := "- New. See [Views](" + guideSite + "views/#sort).\n"; string(text) != want {
		t.Errorf("notes %q, want %q", text, want)
	}
	must(t, os.WriteFile(filepath.Join(dir, update.InstallerName("1.2.0")), []byte("changed"), 0o644))
	if verify(dir, "1.2.0", s) == nil {
		t.Error("a changed installer passed")
	}
}

func TestAnotherKeyIsRefused(t *testing.T) {
	testkit.Windows(t)
	_, s := keyed(t)
	pub, _, err := ed25519.GenerateKey(nil)
	must(t, err)
	s.PublicKey = base64.StdEncoding.EncodeToString(pub)
	if _, err := readKey(s); err == nil {
		t.Error("a private key that is not the built-in key's was taken")
	}
}

func TestAProgramBuiltWithoutTheValuesIsRefused(t *testing.T) {
	t.Parallel()
	s := settings{Updates: "https://example.test/latest", PublicKey: "a2V5"}
	file := filepath.Join(t.TempDir(), "app.exe")
	must(t, os.WriteFile(file, []byte("x https://example.test/latest y"), 0o644))
	if builtWith(file, s) == nil {
		t.Error("a program without the key passed")
	}
	must(t, os.WriteFile(file, []byte("x https://example.test/latest a2V5 y"), 0o644))
	must(t, builtWith(file, s))
}

func TestTheKeyIsNotMadeInTheRepositoryNorOverAnother(t *testing.T) {
	t.Parallel()
	if keygenCommand(repo, []string{filepath.Join(repo, "release.pem")}) == nil {
		t.Error("a key inside the repository was made")
	}
	file := filepath.Join(t.TempDir(), "release.pem")
	must(t, os.WriteFile(file, []byte("mine"), 0o600))
	if keygenCommand(repo, []string{file}) == nil {
		t.Error("a file there was written over")
	}
}

func TestTheSitesFilesAreSetAsWritten(t *testing.T) {
	t.Parallel()
	got, err := setString([]byte("{\n  \"zip\": \"\",\n  \"sums\": \"\"\n}\n"), "zip", "https://a/b.zip")
	must(t, err)
	if want := "{\n  \"zip\": \"https://a/b.zip\",\n  \"sums\": \"\"\n}\n"; string(got) != want {
		t.Errorf("%q, want %q", got, want)
	}
}

func TestAReleaseIsNotPackedFromATreeTheBuildChanged(t *testing.T) {
	root := t.TempDir()
	if _, err := git(root, "init"); err != nil {
		t.Fatal(err)
	}
	if err := packCommand(root, nil); err == nil || strings.Contains(err.Error(), "uncommitted changes") {
		t.Fatalf("packing a clean tree without a version: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "licences.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := packCommand(root, nil); err == nil || !strings.Contains(err.Error(), "uncommitted changes") {
		t.Errorf("packing a tree the build changed: %v", err)
	}
}
