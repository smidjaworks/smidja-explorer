// Command marketsync writes internal/extensions/market/testdata/mirror,
// the golden documents of internal/extensions/market's tests: a static
// source built by the marketplace's own `mkt static` (smidja-marketplace's
// docs/formats.md §5) from the shared package vector
// good-icon-svg.smidja-extension (synced by cmd/extsync) and the
// configuration testdata/static.json, signed by a new key made for it. It
// writes testdata/SOURCE naming the marketplace's commit. The mirror is
// replaced whole; the tests read its key from v1/key.
//
//	go run ./cmd/marketsync                 from ../smidja-marketplace
//	go run ./cmd/marketsync -from <folder>  from another checkout
package main

import (
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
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
	flag.Parse()
	if err := run(*root, *from); err != nil {
		fmt.Fprintln(os.Stderr, "marketsync:", err)
		os.Exit(1)
	}
}

// run builds the mirror in a scratch folder, then puts it in place.
func run(root, from string) error {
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
	out, err := build(root, from, scratch)
	if err != nil {
		return err
	}
	return place(root, out, strings.TrimSpace(commit))
}

// build runs mkt keygen and mkt static in the marketplace's checkout and
// gives the folder written.
func build(root, from, scratch string) (string, error) {
	pkgs := filepath.Join(scratch, "packages")
	if err := os.MkdirAll(pkgs, 0o755); err != nil {
		return "", err
	}
	data, err := os.ReadFile(filepath.Join(root, vector))
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(pkgs, filepath.Base(vector)), data, 0o644); err != nil {
		return "", err
	}
	cfg, err := filepath.Abs(filepath.Join(root, testdata, "static.json"))
	if err != nil {
		return "", err
	}
	key, out := filepath.Join(scratch, "key.json"), filepath.Join(scratch, "out")
	if err := mkt(from, "keygen", "-out", key); err != nil {
		return "", err
	}
	return out, mkt(from, "static", "-config", cfg, "-packages", pkgs, "-key", key, "-out", out)
}

// mkt runs the marketplace's tool in its checkout.
func mkt(from string, args ...string) error {
	cmd := exec.Command("go", append([]string{"run", "./cmd/mkt"}, args...)...)
	cmd.Dir = from
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("mkt %s: %w", args[0], err)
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
	note := "# A static source built by smidja-marketplace's `mkt static` from the shared\n" +
		"# package vector good-icon-svg and static.json, signed by a key made for it\n" +
		"# (its public key in mirror/v1/key). Written by `wails3 task ext:market-sync`\n" +
		"# (cmd/marketsync); never edit the mirror by hand.\n" +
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
