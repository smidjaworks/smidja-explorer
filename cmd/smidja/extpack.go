package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"reflib/internal/contracts"
	"reflib/internal/extensions/pack"
)

// smidja extension pack and keygen (smidja-extensions' distribution.md §2,
// §3): an extension's folder made into its package, signed by the author's
// key, and the key made. Neither asks the app; neither writes over a file.

// packUsage and keygenUsage are their lines in smidja help.
const (
	packUsage   = "smidja extension pack <folder> [--key <key file>] [--out <file>]"
	keygenUsage = "smidja extension keygen <key file>"
)

func runExtensionPack(c *call) int {
	dir := full(c.words[0])
	var key ed25519.PrivateKey
	if c.has("--key") {
		text, err := os.ReadFile(c.value("--key"))
		if err == nil {
			key, err = pack.ParsePrivate(string(text))
		}
		if err != nil {
			c.say("smidja: the key: %v\n", err)
			return exitFailed
		}
	}
	data, name, err := packFolder(dir, key)
	if err != nil {
		c.say("smidja: %v\n", err)
		return exitFailed
	}
	out := name
	if c.has("--out") {
		out = c.value("--out")
	}
	if err := writeNew(out, data); err != nil {
		c.say("smidja: %v\n", err)
		return exitFailed
	}
	c.line(full(out))
	return 0
}

// packFolder is the package of the extension in dir, checked as the app
// reads it, and its file name, <id>-<version>.smidja-extension.
func packFolder(dir string, key ed25519.PrivateKey) ([]byte, string, error) {
	files, err := folderFiles(dir)
	if err != nil {
		return nil, "", err
	}
	data, err := pack.Build(files, key)
	if err != nil {
		return nil, "", err
	}
	v := pack.Read(data, pack.DefaultLimits)
	if !v.Accepted {
		return nil, "", fmt.Errorf("the package would be refused (%s): %w", v.Reason, v.Err)
	}
	m := v.Manifest.Manifest
	return data, m.ID + "-" + m.Version + ".smidja-extension", nil
}

// folderFiles are dir's files by path with /, but those left out. A link
// among them refuses the folder, as a package holds none and the tool would
// miss it; so does a private key: a package is for everyone.
func folderFiles(dir string) (map[string][]byte, error) {
	files := map[string][]byte{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		switch {
		case d.IsDir() && rel != "." && isLeftOut(rel):
			return filepath.SkipDir
		case d.IsDir() || isLeftOut(rel):
			return nil
		case !d.Type().IsRegular():
			return fmt.Errorf("%s is a link or no plain file, which a package cannot hold: put the file itself in its place, or take it out", path)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if isPrivateKey(rel, data) {
			return fmt.Errorf("%s is a private key: keep it outside the extension's folder", rel)
		}
		files[filepath.ToSlash(rel)] = data
		return nil
	})
	return files, err
}

// isPrivateKey says whether the file rel holds a key as keygen or the
// marketplace's mkt keygen writes it. A public key of keygen's reads the
// same, so one named .pub is taken at its name; mkt's names its seed.
func isPrivateKey(rel string, data []byte) bool {
	named := bytes.HasPrefix(bytes.TrimSpace(data), []byte("{"))
	if !named && strings.EqualFold(filepath.Ext(rel), ".pub") {
		return false
	}
	_, err := pack.ParsePrivate(string(data))
	return err == nil
}

func runExtensionKeygen(c *call) int {
	path := c.words[0]
	if _, err := os.Lstat(path + ".pub"); err == nil { // before the private key is written: never half a pair
		c.say("smidja: %s is there already\n", path+".pub")
		return exitFailed
	}
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		c.say("smidja: %v\n", err)
		return exitFailed
	}
	pub, _ := key.Public().(ed25519.PublicKey)
	if err := writeNew(path, []byte(pack.PrivateText(key))); err != nil {
		c.say("smidja: %v\n", err)
		return exitFailed
	}
	if err := writeNew(path+".pub", []byte(pack.PublicText(pub))); err != nil {
		c.say("smidja: %v\n", err)
		return exitFailed
	}
	c.line(pack.Grouped(pack.Fingerprint(pub)))
	return 0
}

// writeNew writes a file that is not there yet; one there is left as it
// is and refused.
func writeNew(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%s is there already", path)
	}
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// isLeftOut says whether rel, below the extension's folder, is left out of
// its package: .git anywhere (a file in a worktree), and META, which the
// packer writes. A
// tool's node_modules goes with it: the app installs nothing.
func isLeftOut(rel string) bool {
	rel = filepath.ToSlash(rel)
	return contracts.SameName(filepath.Base(rel), ".git") || contracts.SameName(rel, "META")
}
