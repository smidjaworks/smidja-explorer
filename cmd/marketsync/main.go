// Command marketsync writes internal/extensions/market/testdata/mirror,
// the golden documents of internal/extensions/market's tests: a static
// source built by the marketplace's own `marketplace static`
// (smidja-marketplace's docs/formats.md §5) from the configuration
// testdata/static.json and one package: the shared package vector
// good-icon-svg.smidja-extension (synced by cmd/extsync) with testdata/item's
// README.md and CHANGELOG.md added, packed again by its `mkt pack` and
// signed by a new key made for it, which also signs the source and is
// written into the configuration's publisher. It writes testdata/SOURCE
// naming the marketplace's commit. The mirror is replaced whole; the tests
// read its key from v1/key.
//
// With -livecheck it writes the market live check's fixture instead
// (livecheck.go, docs/build.md): three states of one static source, signed
// by a throwaway key made for the run, which the check serves in turn.
//
//	go run ./cmd/marketsync                       from ../smidja-marketplace
//	go run ./cmd/marketsync -from <folder>        from another checkout
//	go run ./cmd/marketsync -livecheck <folder>   the live check's fixture
package main

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
)

// The paths in this module.
const (
	testdata = "internal/extensions/market/testdata"
	vector   = "internal/extensions/testdata/packages/good-icon-svg.smidja-extension"
)

// marketName is the marketplace's folder, beside this module.
const marketName = "smidja-marketplace"

func main() {
	root := flag.String("root", ".", "this module's root")
	from := flag.String("from", "", "the smidja-marketplace checkout (default: ../smidja-marketplace beside the module or beside its main checkout)")
	live := flag.String("livecheck", "", "write the market live check's fixture into this folder in place of the mirror")
	flag.Parse()
	if err := sync(*root, *from, *live); err != nil {
		fmt.Fprintln(os.Stderr, "marketsync:", err)
		os.Exit(1)
	}
}

// sync builds the mirror, or the live check's fixture, in a scratch folder,
// then puts it in place.
func sync(root, from, live string) error {
	if from == "" {
		found, err := findMarket(root)
		if err != nil {
			return err
		}
		from = found
	}
	commit, err := git(from, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	scratch, err := os.MkdirTemp("", "marketsync-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(scratch) }()
	if live != "" {
		return writeFixture(from, scratch, live)
	}
	out, err := build(root, from, scratch)
	if err != nil {
		return err
	}
	return place(root, out, strings.TrimSpace(commit))
}

// build makes the key and the package with mkt, then the source with
// marketplace static, in the marketplace's checkout, and gives the folder
// written.
func build(root, from, scratch string) (string, error) {
	key, pkgs := filepath.Join(scratch, "key.json"), filepath.Join(scratch, "packages")
	if err := run(from, mktCmd, "keygen", "-out", key); err != nil {
		return "", err
	}
	item := filepath.Join(scratch, "item")
	if err := unpackWithDocs(root, item); err != nil {
		return "", err
	}
	if err := os.MkdirAll(pkgs, 0o755); err != nil {
		return "", err
	}
	if err := run(from, mktCmd, "pack", "-kind", "extension", "-dir", item, "-key", key,
		"-out", filepath.Join(pkgs, filepath.Base(vector))); err != nil {
		return "", err
	}
	cfg := filepath.Join(scratch, "static.json")
	if err := writeConfig(root, key, cfg); err != nil {
		return "", err
	}
	out := filepath.Join(scratch, "out")
	return out, run(from, marketCmd, "static", "-config", cfg, "-packages", pkgs, "-key", key, "-out", out)
}

// unpackWithDocs writes the vector's files, without META/, into dir, and
// testdata/item's README.md and CHANGELOG.md beside them.
func unpackWithDocs(root, dir string) error {
	zr, err := zip.OpenReader(filepath.Join(root, vector))
	if err != nil {
		return err
	}
	defer func() { _ = zr.Close() }()
	for _, f := range zr.File {
		if f.FileInfo().IsDir() || strings.HasPrefix(f.Name, "META/") {
			continue
		}
		if err := writeEntry(dir, f); err != nil {
			return err
		}
	}
	for _, name := range []string{"README.md", "CHANGELOG.md"} {
		data, err := os.ReadFile(filepath.Join(root, testdata, "item", name))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// writeEntry writes one file of the zip into dir.
func writeEntry(dir string, f *zip.File) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer func() { _ = r.Close() }()
	data, err := io.ReadAll(io.LimitReader(r, 1<<20))
	if err != nil {
		return err
	}
	dest := filepath.Join(dir, filepath.FromSlash(f.Name))
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dest, data, 0o644)
}

// writeConfig copies testdata/static.json to dst with its one publisher's
// keys set to the public part of the key file made for this build.
func writeConfig(root, keyFile, dst string) error {
	var key struct {
		Public string `json:"public"`
	}
	raw, err := os.ReadFile(keyFile)
	if err == nil {
		err = json.Unmarshal(raw, &key)
	}
	if err != nil {
		return fmt.Errorf("the key made: %w", err)
	}
	var cfg map[string]any
	raw, err = os.ReadFile(filepath.Join(root, testdata, "static.json"))
	if err == nil {
		err = json.Unmarshal(raw, &cfg)
	}
	if err != nil {
		return err
	}
	pubs, ok := cfg["publishers"].([]any)
	if !ok || len(pubs) != 1 {
		return errors.New("static.json: publishers lists one publisher")
	}
	pub, ok := pubs[0].(map[string]any)
	if !ok {
		return errors.New("static.json: the publisher is not an object")
	}
	pub["keys"] = []string{key.Public}
	out, err := json.MarshalIndent(cfg, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(dst, out, 0o644)
}

// The marketplace's programs, run with go run from its root (its go.work
// joins the modules).
var (
	mktCmd    = "./smidja-marketplace-cli/cmd/mkt"
	marketCmd = "./smidja-marketplace/cmd/marketplace"
)

// run runs one of the marketplace's programs in its checkout.
func run(from, program string, args ...string) error {
	cmd := exec.Command("go", append([]string{"run", program}, args...)...)
	cmd.Dir = from
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s: %w", path.Base(program), args[0], err)
	}
	return nil
}

// place replaces testdata/mirror with out and writes SOURCE.
func place(root, out, commit string) error {
	mirror := filepath.Join(root, testdata, "mirror")
	if err := os.RemoveAll(mirror); err != nil {
		return err
	}
	n := 0
	err := filepath.WalkDir(out, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(out, p)
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		dest := filepath.Join(mirror, rel)
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		n++
		return os.WriteFile(dest, data, 0o644)
	})
	if err != nil {
		return err
	}
	note := "# A static source built by smidja-marketplace's `marketplace static` from\n" +
		"# the shared package vector good-icon-svg with item/README.md and\n" +
		"# item/CHANGELOG.md added, packed again by its `mkt pack`, and static.json,\n" +
		"# signed by a key made for it (its public key in mirror/v1/key). Written by\n" +
		"# `wails3 task ext:market-sync` (cmd/marketsync); never edit the mirror by hand.\n" +
		"commit " + commit + "\n"
	if err := os.WriteFile(filepath.Join(root, testdata, "SOURCE"), []byte(note), 0o644); err != nil {
		return err
	}
	fmt.Printf("marketsync: %d files from %s at %s\n", n, marketName, commit[:12])
	return nil
}

// git runs git in dir and gives its output.
func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git %s in %s: %w", strings.Join(args, " "), dir, err)
	}
	return string(out), nil
}

// findMarket finds smidja-marketplace beside the module at root, or beside
// its main checkout when root is a worktree of it.
func findMarket(root string) (string, error) {
	tried := []string{filepath.Join(root, "..", marketName)}
	if common, err := git(root, "rev-parse", "--path-format=absolute", "--git-common-dir"); err == nil {
		tried = append(tried, filepath.Join(filepath.Dir(strings.TrimSpace(common)), "..", marketName))
	}
	for _, dir := range tried {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return filepath.Abs(dir)
		}
	}
	return "", errors.New("no " + marketName + " folder at " + strings.Join(tried, " or ") + "; give -from")
}
