// Command marketsync writes internal/extensions/market/testdata/mirror,
// the golden documents of internal/extensions/market's tests: a static
// source built by the marketplace's own `marketplace static`
// (smidja-marketplace's docs/formats.md §5) from the shared package vector
// good-icon-svg.smidja-extension (synced by cmd/extsync) and the
// configuration testdata/static.json, signed by a new key made for it. It
// writes testdata/SOURCE naming the marketplace's commit. The mirror is
// replaced whole; the tests read its key from v1/key.
//
// With -livecheck it writes the market live check's fixture instead
// (livecheck.go, docs/build.md): three states of one static source, signed
// by a throwaway key made for the run, which the check serves in turn.
//
//	go run ./cmd/marketsync                       from ../smidja-marketplace
//	go run ./cmd/marketsync -from <folder>        from another checkout
//	go run ./cmd/marketsync -livecheck <folder>   the live check's fixture
//
// The marketplace's two tools, mkt (smidja-marketplace-cli) and marketplace
// (smidja-marketplace), are built once into a scratch folder.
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
	live := flag.String("livecheck", "", "write the market live check's fixture into this folder in place of the mirror")
	flag.Parse()
	if err := run(*root, *from, *live); err != nil {
		fmt.Fprintln(os.Stderr, "marketsync:", err)
		os.Exit(1)
	}
}

// run builds the mirror, or the live check's fixture, in a scratch folder,
// then puts it in place.
func run(root, from, live string) error {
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
	t, err := buildTools(from, scratch)
	if err != nil {
		return err
	}
	if live != "" {
		return writeFixture(t, scratch, live)
	}
	out, err := build(root, t, scratch)
	if err != nil {
		return err
	}
	return place(root, out, strings.TrimSpace(commit))
}

// tools are the marketplace's two programs, built from its checkout.
type tools struct{ mkt, marketplace string }

func buildTools(from, scratch string) (tools, error) {
	t := tools{mkt: filepath.Join(scratch, "mkt.exe"), marketplace: filepath.Join(scratch, "marketplace.exe")}
	for out, pkg := range map[string]string{
		t.mkt: "./smidja-marketplace-cli/cmd/mkt", t.marketplace: "./smidja-marketplace/cmd/marketplace",
	} {
		cmd := exec.Command("go", "build", "-o", out, pkg)
		cmd.Dir = from
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			return t, fmt.Errorf("building %s: %w", pkg, err)
		}
	}
	return t, nil
}

// build makes a key and the static source in scratch and gives the folder
// written.
func build(root string, t tools, scratch string) (string, error) {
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
	if _, err := t.run(t.mkt, "keygen", "-out", key); err != nil {
		return "", err
	}
	return out, t.static(cfg, pkgs, key, out)
}

// static builds a static source with the marketplace's own command.
func (t tools) static(cfg, pkgs, key, out string) error {
	_, err := t.run(t.marketplace, "static", "-config", cfg, "-packages", pkgs, "-key", key, "-out", out)
	return err
}

// run runs one of the tools and gives what it printed.
func (tools) run(program string, args ...string) (string, error) {
	cmd := exec.Command(program, args...)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s %s: %w", filepath.Base(program), args[0], err)
	}
	return string(out), nil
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
	note := "# A static source built by smidja-marketplace's `marketplace static` from the shared\n" +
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
