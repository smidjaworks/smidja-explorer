package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"reflib/internal/instance"
	"reflib/internal/ownfiles"
	"reflib/internal/update"
)

const (
	zipName   = "smidja-explorer-portable.zip"
	notesName = "notes.md"
	// releasePage is where a release's files are downloaded from, below its tag.
	releasePage = "https://github.com/smidjaworks/smidja-explorer/releases/download/"
)

func releaseFolder(root, version string) string { return inRoot(root, "bin/release/v"+version) }

func packCommand(root string, args []string) error {
	if err := noArgs(args); err != nil {
		return err
	}
	// The build writes files Git tracks (go.mod, package-lock.json, the
	// licences, docs/models.md): one that was behind is in the programs but
	// not in the commit the tag would name.
	if err := committed(root); err != nil {
		return fmt.Errorf("the build changed the tree; commit it and run wails3 task release again: %w", err)
	}
	version, err := currentVersion(root)
	if err != nil {
		return err
	}
	s, err := readSettings(root)
	if err != nil {
		return err
	}
	key, err := readKey(s)
	if err != nil {
		return err
	}
	if err := builtWith(inRoot(root, "bin/portable/"+instance.AppName+"/"+instance.Program), s); err != nil {
		return err
	}
	dir := releaseFolder(root, version)
	if err := pack(root, dir, version, key); err != nil {
		return err
	}
	if err := verify(dir, version, s); err != nil {
		return err
	}
	sayPublish(dir, version)
	return nil
}

// builtWith says whether the program holds the address and the key: a linker value given a wrong name is
// dropped without a word, and such a release could never update itself.
func builtWith(program string, s settings) error {
	data, err := os.ReadFile(program)
	if err != nil {
		return err
	}
	for _, v := range []string{s.Updates, s.PublicKey} {
		if v == "" || !bytes.Contains(data, []byte(v)) {
			return fmt.Errorf("%s was not built with %q of %s: build it with wails3 task release", program, v, settingsFile)
		}
	}
	return nil
}

// pack writes the release's files: the installer, the zip, their signed sums and the notes.
func pack(root, dir, version string, key ed25519.PrivateKey) error {
	text, err := notes(root, version)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	installer := update.InstallerName(version)
	from := map[string]string{installer: "bin/" + installer, zipName: "bin/portable/" + zipName}
	var sums strings.Builder
	for _, name := range []string{installer, zipName} {
		to := filepath.Join(dir, name)
		if err := ownfiles.Copy(inRoot(root, from[name]), to, ownfiles.CopyOptions{}); err != nil {
			return err
		}
		sum, err := sumOf(to)
		if err != nil {
			return err
		}
		fmt.Fprintf(&sums, "%s  %s\n", sum, name)
	}
	return errors.Join(
		os.WriteFile(filepath.Join(dir, update.SumsName), []byte(sums.String()), 0o644),
		os.WriteFile(filepath.Join(dir, update.SignatureName), ed25519.Sign(key, []byte(sums.String())), 0o644),
		os.WriteFile(filepath.Join(dir, notesName), text, 0o644),
	)
}

// verify reads the packed files back and checks them as an installed app would.
func verify(dir, version string, s settings) error {
	pub, err := update.ParseKey(s.PublicKey)
	if err != nil {
		return err
	}
	sums, err := os.ReadFile(filepath.Join(dir, update.SumsName))
	if err != nil {
		return err
	}
	sig, err := os.ReadFile(filepath.Join(dir, update.SignatureName))
	if err != nil {
		return err
	}
	if err := update.Verify(sums, sig, pub); err != nil {
		return err
	}
	for _, name := range []string{update.InstallerName(version), zipName} {
		want, err := update.SumOf(sums, name)
		if err != nil {
			return err
		}
		if got, err := sumOf(filepath.Join(dir, name)); err != nil || got != want {
			return errors.Join(err, fmt.Errorf("%s does not have the sum %s lists", name, update.SumsName))
		}
	}
	return nil
}

func sumOf(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// sayPublish prints what is left to the owner.
func sayPublish(dir, version string) {
	fmt.Printf(`release: v%[1]s is signed and checked in %[2]s

To publish it:
  git tag -a v%[1]s -m "v%[1]s"
  git push origin main v%[1]s
  On GitHub, Releases, Draft a new release: the tag v%[1]s, the text of %[3]s, and the files
  %[4]s, %[5]s, %[6]s and %[7]s;
  a full release, not a pre-release.
Then the site: go run ./cmd/release site, commit, wails3 task site:publish
`, version, dir, notesName, update.InstallerName(version), zipName, update.SumsName, update.SignatureName)
}

// siteCommand writes the release's addresses and sums into site/site.json, for the Download page.
func siteCommand(root string, args []string) error {
	if err := noArgs(args); err != nil {
		return err
	}
	version, err := currentVersion(root)
	if err != nil {
		return err
	}
	sums, err := os.ReadFile(filepath.Join(releaseFolder(root, version), update.SumsName))
	if err != nil {
		return fmt.Errorf("the release is not packed: %w", err)
	}
	path := inRoot(root, "site/site.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	at := releasePage + "v" + version + "/"
	for name, value := range map[string]string{
		"installer": at + update.InstallerName(version), "zip": at + zipName, "sums": strings.TrimSpace(string(sums)),
	} {
		if data, err = setString(data, name, value); err != nil {
			return err
		}
	}
	return os.WriteFile(path, data, 0o644)
}

// setString puts a value in place of a string of a JSON object, one to a line, and leaves the rest as written.
func setString(data []byte, name, value string) ([]byte, error) {
	quoted, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	lines := bytes.Split(data, []byte("\n"))
	for i, line := range lines {
		head := []byte(`  "` + name + `": `)
		if !bytes.HasPrefix(line, head) {
			continue
		}
		next := append(head, quoted...)
		if bytes.HasSuffix(line, []byte(",")) {
			next = append(next, ',')
		}
		lines[i] = next
		return bytes.Join(lines, []byte("\n")), nil
	}
	return nil, fmt.Errorf("site.json has no %q", name)
}
