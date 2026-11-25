package notices

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// fixedPart is an entry of build/licenses/components.json or of
// build/licenses/vips/libraries.json.
type fixedPart struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	// VersionFrom names the file the version is read from, after the text
	// of Version: "go.mod", "deps.lock.json" (the Zig release) or
	// "info.json" (the app's own, in build/windows).
	VersionFrom string `json:"versionFrom"`
	// VersionKey is the library's key in libvips' versions.json.
	VersionKey string   `json:"versionKey"`
	Licence    string   `json:"licence"`
	Part       string   `json:"part"`
	URL        string   `json:"url"`
	Files      []string `json:"files"`
}

var partRank = map[string]int{PartApp: 0, PartGo: 1, PartNpm: 2, PartFont: 3, PartWorker: 4}

// builder gathers a Set from a checkout.
type builder struct {
	root string
	set  Set
}

// add puts a component and its text in the set.
func (b *builder) add(c Component, text string) {
	c.Text = textKey(text)
	b.set.Texts[c.Text] = text
	b.set.Components = append(b.set.Components, c)
}

// Build gathers the notices of the checkout at root. libvips must have been
// fetched (wails3 task worker:deps), since its versions come from there.
func Build(root string) (Set, error) {
	b := &builder{root: root, set: Set{Texts: map[string]string{}}}
	for _, step := range []func() error{b.fixed, b.goModules, b.npmPackages, b.vipsLibraries} {
		if err := step(); err != nil {
			return Set{}, err
		}
	}
	sort.SliceStable(b.set.Components, func(i, j int) bool {
		return partRank[b.set.Components[i].Part] < partRank[b.set.Components[j].Part]
	})
	return b.set, nil
}

// readJSON reads a file of the checkout into v.
func (b *builder) readJSON(name string, v any) error {
	data, err := os.ReadFile(filepath.Join(b.root, filepath.FromSlash(name)))
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

func (b *builder) fixed() error {
	var parts []fixedPart
	if err := b.readJSON("build/licenses/components.json", &parts); err != nil {
		return err
	}
	for _, p := range parts {
		version, err := b.versionOf(p)
		if err != nil {
			return err
		}
		text, err := readTexts(b.root, p.Files)
		if err != nil {
			return err
		}
		b.add(Component{Name: p.Name, Version: version, Licence: p.Licence, Part: p.Part, URL: p.URL}, text)
	}
	return nil
}

// Where each versionFrom file names the version.
var versionIn = map[string]struct {
	file    string
	pattern *regexp.Regexp
}{
	"go.mod":         {"go.mod", regexp.MustCompile(`(?m)^go (\S+)`)},
	"deps.lock.json": {"deps.lock.json", regexp.MustCompile(`"zig":\s*"([^"]+)"`)},
	"info.json":      {"build/windows/info.json", regexp.MustCompile(`"product_version":\s*"([^"]+)"`)},
}

// versionOf is a fixed part's version, or the one its file names.
func (b *builder) versionOf(p fixedPart) (string, error) {
	if p.VersionFrom == "" {
		return p.Version, nil
	}
	from, ok := versionIn[p.VersionFrom]
	if !ok {
		return "", fmt.Errorf("%s: unknown versionFrom %q", p.Name, p.VersionFrom)
	}
	data, err := os.ReadFile(filepath.Join(b.root, filepath.FromSlash(from.file)))
	if err != nil {
		return "", err
	}
	m := from.pattern.FindSubmatch(data)
	if m == nil {
		return "", fmt.Errorf("%s: no version in %s", p.Name, from.file)
	}
	return p.Version + string(m[1]), nil
}

func (b *builder) goModules() error {
	mods, err := GoModules(b.root)
	if err != nil {
		return err
	}
	for _, m := range mods {
		text, licence, err := licenceText(m.Dir)
		if err != nil {
			return fmt.Errorf("%s: %w", m.Path, err)
		}
		b.add(Component{Name: m.Path, Version: m.Version, Licence: licence, Part: PartGo, URL: "https://pkg.go.dev/" + m.Path}, text)
	}
	return nil
}

func (b *builder) npmPackages() error {
	pkgs, err := NpmPackages(filepath.Join(b.root, "frontend"))
	if err != nil {
		return err
	}
	for _, p := range pkgs {
		text, err := b.npmText(p)
		if err != nil {
			return err
		}
		licence := p.Licence
		if licence == "" {
			licence = detect(text)
		}
		b.add(Component{Name: p.Name, Version: p.Version, Licence: licence, Part: PartNpm, URL: "https://www.npmjs.com/package/" + p.Name}, text)
	}
	return nil
}

// npmText is a package's licence, or, for a package that ships none, the
// copy kept in build/licenses/npm under its name without @ and /.
func (b *builder) npmText(p Package) (string, error) {
	text, _, err := licenceText(p.Dir)
	if err == nil {
		return text, nil
	}
	kept := "build/licenses/npm/" + strings.ReplaceAll(strings.TrimPrefix(p.Name, "@"), "/", "-") + ".txt"
	if text, err := readTexts(b.root, []string{kept}); err == nil {
		return text, nil
	}
	return "", fmt.Errorf("%s: no licence file in the package (run npm ci in frontend) and none in %s", p.Name, kept)
}

func (b *builder) vipsLibraries() error {
	var versions map[string]string
	if err := b.readJSON("worker/deps/vips/versions.json", &versions); err != nil {
		return fmt.Errorf("libvips' versions (run wails3 task worker:deps): %w", err)
	}
	var libs []fixedPart
	if err := b.readJSON("build/licenses/vips/libraries.json", &libs); err != nil {
		return err
	}
	for _, l := range libs {
		version, ok := versions[l.VersionKey]
		if !ok {
			return fmt.Errorf("%s is not in libvips' versions.json", l.VersionKey)
		}
		text, err := readTexts(b.root, l.Files)
		if err != nil {
			return err
		}
		b.add(Component{Name: l.Name, Version: version, Licence: l.Licence, Part: PartWorker, URL: l.URL}, text)
	}
	return b.unlisted(versions, libs)
}

// unlisted fails when libvips brings a library libraries.json does not
// name, so a new one cannot ship without its licence.
func (b *builder) unlisted(versions map[string]string, libs []fixedPart) error {
	named := map[string]bool{}
	for _, l := range libs {
		named[l.VersionKey] = true
	}
	for key := range versions {
		if !named[key] {
			return fmt.Errorf("libvips brings %s, which build/licenses/vips/libraries.json does not list", key)
		}
	}
	return nil
}
