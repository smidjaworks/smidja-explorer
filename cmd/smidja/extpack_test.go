package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"reflib/internal/extensions/pack"
)

// cliLocal runs smidja with args and gives its exit, output and errors.
func cliLocal(args ...string) (int, string, string) {
	var out, errs bytes.Buffer
	code := run(args, strings.NewReader(""), &out, &errs, reach{})
	return code, out.String(), errs.String()
}

// keygen makes a key, pack packs a folder with it, and the package is the
// app's: signed by that key; neither writes over a file.
func TestPackAndKeygen(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	key := filepath.Join(tmp, "author.key")
	code, out, errs := cliLocal("extension", "keygen", key)
	if code != exitOK || !strings.HasPrefix(out, "ed25519: ") {
		t.Fatalf("keygen: exit %d, %q %s", code, out, errs)
	}
	if code, _, _ := cliLocal("extension", "keygen", key); code != exitFailed {
		t.Errorf("keygen over a key: exit %d", code)
	}
	dir := filepath.Join(tmp, "ext")
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.MkdirAll(filepath.Join(dir, ".git"), 0o755))
	must(os.WriteFile(filepath.Join(dir, ".git", "HEAD"), []byte("x"), 0o644))
	must(os.WriteFile(filepath.Join(dir, "server.mjs"), []byte("//\n"), 0o644))
	must(os.WriteFile(filepath.Join(dir, "extension.json"), []byte(`{"protocol":[1],"app":"explorer","profile":[1],"id":"packed","version":"1.2.0",`+
		`"name":{"en":"Packed"},"about":{"en":"A test."},"hooks":["files.command"],"permissions":["ui.command"],`+
		`"commands":[{"id":"check","scope":"folder","label":{"en":"Check"}}],"run":{"runtime":"node","entry":"server.mjs"}}`), 0o644))
	file := filepath.Join(tmp, "packed-1.2.0.smidja-extension")
	if code, _, errs := cliLocal("extension", "pack", dir, "--key", key, "--out", file); code != exitOK {
		t.Fatalf("pack: exit %d: %s", code, errs)
	}
	data, err := os.ReadFile(file)
	must(err)
	v := pack.Read(data, pack.DefaultLimits)
	if !v.Accepted || pack.Grouped(v.Key) != strings.TrimSpace(out) {
		t.Fatalf("accepted %v, key %s, keygen said %s (%v)", v.Accepted, pack.Grouped(v.Key), out, v.Err)
	}
	if _, ok := v.Package.Files[".git/HEAD"]; ok {
		t.Error(".git was packed")
	}
	if code, _, _ := cliLocal("extension", "pack", dir, "--out", file); code != exitFailed {
		t.Errorf("pack over a file: exit %d", code)
	}
}

// A folder with a private key in it is never packed, whatever the key's
// file is called, and a .git file (a worktree's) is left out.
func TestPackRefusesAPrivateKey(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	key := filepath.Join(dir, "notes.txt")
	if code, _, errs := cliLocal("extension", "keygen", key); code != exitOK {
		t.Fatalf("keygen: exit %d: %s", code, errs)
	}
	if _, err := folderFiles(dir); err == nil || !strings.Contains(err.Error(), "notes.txt") {
		t.Errorf("packed a private key: %v", err)
	}
	if err := os.Rename(key, filepath.Join(t.TempDir(), "author.key")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".git"), []byte("gitdir: elsewhere"), 0o644); err != nil {
		t.Fatal(err)
	}
	files, err := folderFiles(dir)
	if _, ok := files[".git"]; err != nil || ok {
		t.Errorf("the .git file packed %v, %v", ok, err)
	}
}

// mktKey is a key file as smidja-marketplace's mkt keygen writes it.
func mktKey(key ed25519.PrivateKey) string {
	pub, _ := key.Public().(ed25519.PublicKey)
	return `{
  "fingerprint": "` + pack.Fingerprint(pub) + `",
  "public": "` + strings.TrimSpace(pack.PublicText(pub)) + `",
  "seed": "` + base64.StdEncoding.EncodeToString(key.Seed()) + `"
}
`
}

// A key the marketplace's own tool made is a private key too, whatever its
// name; a public key beside the extension's files is not.
func TestPackRefusesTheMarketplacesKeyFile(t *testing.T) {
	t.Parallel()
	key := ed25519.NewKeyFromSeed(bytes.Repeat([]byte{5}, ed25519.SeedSize))
	pub, _ := key.Public().(ed25519.PublicKey)
	for name, tc := range map[string]struct {
		text    string
		refused bool
	}{
		"publisher.json": {mktKey(key), true},
		"publisher.pub":  {mktKey(key), true},
		"author.pub":     {pack.PublicText(pub), false},
		"package.json":   {`{"name": "a tool"}`, false},
	} {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(tc.text), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := folderFiles(dir); (err != nil) != tc.refused || (err != nil && !strings.Contains(err.Error(), name)) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// A link in the folder is named and refuses it, never left out unsaid; one
// inside .git goes with it.
func TestPackRefusesALink(t *testing.T) {
	t.Parallel()
	dir, target := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	link := func(path string) {
		t.Helper()
		if os.Symlink(target, path) == nil {
			return
		}
		// Windows lets everyone make a junction, and not a symlink.
		if out, err := exec.Command("cmd", "/c", "mklink", "/J", path, target).CombinedOutput(); err != nil {
			t.Skipf("no link can be made here: %v %s", err, out)
		}
	}
	link(filepath.Join(dir, ".git", "inside"))
	if _, err := folderFiles(dir); err != nil {
		t.Errorf("a link inside .git: %v", err)
	}
	link(filepath.Join(dir, "shared"))
	if _, err := folderFiles(dir); err == nil || !strings.Contains(err.Error(), "shared") {
		t.Errorf("a link among the files: %v", err)
	}
}

// keygen writes no private key when its public file is there already.
func TestKeygenLeavesNoHalfPair(t *testing.T) {
	t.Parallel()
	key := filepath.Join(t.TempDir(), "author.key")
	if err := os.WriteFile(key+".pub", []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := cliLocal("extension", "keygen", key); code != exitFailed {
		t.Errorf("keygen over a public key: exit %d", code)
	}
	if _, err := os.Stat(key); err == nil {
		t.Error("the private key was written")
	}
}
