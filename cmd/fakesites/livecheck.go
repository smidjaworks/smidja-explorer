package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"reflib/internal/extensions/pack"
)

// The live check's layout under -out: the library the sandbox opens, the
// fixture beside it (the programs, the package, vars.json), and the
// extension's folder the package is made from, where the task builds its
// program first.
const (
	libraryDir   = "library"
	fixtureDir   = "fixture"
	extensionDir = "extension"
	// pictures is the library's folder of pictures; Check links runs on
	// the library, its parent.
	pictures = "fake-sites"
	// sitesAddr is where serve listens inside the sandbox; the check's start
	// step names it too.
	sitesAddr = "127.0.0.1:8790"
)

// livecheckOptions is the command line of fakesites livecheck.
type livecheckOptions struct {
	out, ext, entry, at string
	n                   int
	seed                uint64
}

// livecheck writes the M1 live check's library and fixture: the pictures
// with their addresses on the fake sites at sitesAddr; the extension's
// folder with its run made the program named by -entry (built there by the
// task before), packed and signed by a key made for this run and never
// written; and vars.json with what the check types and looks for.
func livecheck(args []string) error {
	o, err := parseLivecheck(args)
	if err != nil {
		return err
	}
	e := Plan(o.n, o.seed, "http://"+sitesAddr)
	if err := Write(filepath.Join(o.out, libraryDir, pictures), e); err != nil {
		return err
	}
	folder := filepath.Join(o.out, extensionDir)
	system, entry, _ := strings.Cut(o.entry, "=")
	if err := copyExtension(o.ext, folder, system, entry); err != nil {
		return err
	}
	fixture := filepath.Join(o.out, fixtureDir)
	name, err := packExtension(folder, fixture)
	if err != nil {
		return err
	}
	vars, err := Vars(e, joinAt(o.at, name))
	if err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(fixture, "vars.json"), vars); err != nil {
		return err
	}
	fmt.Printf("fakesites: the live check's library and fixture in %s, the package %s: %s\n", o.out, name, vars["toast"])
	return nil
}

func parseLivecheck(args []string) (livecheckOptions, error) {
	var o livecheckOptions
	fs := flag.NewFlagSet("fakesites livecheck", flag.ContinueOnError)
	fs.StringVar(&o.out, "out", "", "the folder to write library/ and fixture/ into (required)")
	fs.StringVar(&o.ext, "ext", "", "the dead-link checker's folder, smidja-explorer-extensions' extensions/dead-links (required)")
	fs.StringVar(&o.entry, "entry", "", "the program its run starts: <system>=<path in -out's extension/>, built there by the task first (required)")
	fs.StringVar(&o.at, "at", "", "where the sandbox sees the fixture, for the package's path the check types (required)")
	fs.IntVar(&o.n, "n", 40, "how many pictures")
	fs.Uint64Var(&o.seed, "seed", 1, "the seed")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if o.out == "" || o.ext == "" || o.at == "" || !strings.Contains(o.entry, "=") || o.n <= 0 {
		return o, errors.New("-out, -ext, -entry <system>=<path> and -at are required, and -n must be above 0")
	}
	return o, nil
}

// Vars are the values the check names: the extension's package as the
// sandbox sees it, the tag, how many pictures must get it, and the toast
// the checker ends with, worded as its English locale words it
// ("toast.summary").
func Vars(e Expected, pkg string) (map[string]string, error) {
	t := e.Totals
	if t.DeadFiles == 0 {
		return nil, errors.New("no picture of the plan has a dead link: take more pictures")
	}
	return map[string]string{
		"package":   pkg,
		"tag":       e.Tag,
		"deadFiles": strconv.Itoa(t.DeadFiles),
		"toast": fmt.Sprintf("Links checked: %d. Dead: %d, on pictures: %d. Could not check: %d.",
			t.Links, t.Dead, t.DeadFiles, t.CouldNotCheck),
	}, nil
}

// joinAt is name inside the folder at, a path of the sandbox's system,
// with the separator at already uses.
func joinAt(at, name string) string {
	sep := "/"
	if strings.Contains(at, `\`) {
		sep = `\`
	}
	return strings.TrimRight(at, `\/`) + sep + name
}

// packExtension packs the folder as smidja extension pack does, signed by a
// key made for this run alone, into dir as <id>-<version>.smidja-extension,
// and returns that name. The key is never written: nothing is signed by it
// again.
func packExtension(folder, dir string) (string, error) {
	files := map[string][]byte{}
	err := filepath.WalkDir(folder, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		rel, err := filepath.Rel(folder, path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)], err = os.ReadFile(path)
		return err
	})
	if err != nil {
		return "", err
	}
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return "", err
	}
	data, err := pack.Build(files, key)
	if err != nil {
		return "", err
	}
	v := pack.Read(data, pack.DefaultLimits)
	if !v.Accepted {
		return "", fmt.Errorf("the package would be refused (%s): %w", v.Reason, v.Err)
	}
	m := v.Manifest.Manifest
	name := m.ID + "-" + m.Version + ".smidja-extension"
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return name, os.WriteFile(filepath.Join(dir, name), data, 0o644)
}

// copyExtension copies the extension's manifest, locales, icon, README and
// changelog into dst, the manifest's run made the program entry on system:
// the same tool, started by the app as its own program instead of in
// Docker, which the sandbox cannot run.
func copyExtension(src, dst, system, entry string) error {
	raw, err := os.ReadFile(filepath.Join(src, "extension.json"))
	if err != nil {
		return err
	}
	manifest, err := AsProgram(raw, system, entry)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dst, "extension.json"), manifest, 0o644); err != nil {
		return err
	}
	for _, name := range []string{"icon.svg", "README.md", "CHANGELOG.md", "locales"} {
		if err := copyTree(filepath.Join(src, name), filepath.Join(dst, name)); err != nil {
			return err
		}
	}
	return nil
}

// AsProgram is a manifest with its run replaced by the exe runtime's,
// starting entry on system; idleAfterMinutes is kept.
func AsProgram(raw []byte, system, entry string) ([]byte, error) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("reading the manifest: %w", err)
	}
	var old struct {
		Idle int `json:"idleAfterMinutes"`
	}
	if r, ok := m["run"]; ok {
		if err := json.Unmarshal(r, &old); err != nil {
			return nil, fmt.Errorf("reading the manifest's run: %w", err)
		}
	}
	run := map[string]any{"runtime": "exe", "entry": map[string]string{system: entry}}
	if old.Idle > 0 {
		run["idleAfterMinutes"] = old.Idle
	}
	data, err := json.Marshal(run)
	if err != nil {
		return nil, err
	}
	m["run"] = data
	out, err := json.MarshalIndent(m, "", "  ")
	return append(out, '\n'), err
}

// copyTree copies a file or a folder; one that is not there is passed over.
func copyTree(src, dst string) error {
	if _, err := os.Stat(src); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		to := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(to, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(to, data, 0o644)
	})
}

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}
