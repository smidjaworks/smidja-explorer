package notices

import (
	"bufio"
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Module is a Go module compiled into the app, or a folder inside one that
// others wrote and that has a licence file of its own.
type Module struct {
	Path, Version, Dir string
}

// Package is an npm package the UI ships: a production dependency.
type Package struct {
	Name, Version, Licence, Dir string
}

// GoModules lists the modules `go list` finds in the app, cmd/smidja-explorer, as
// the build makes it: for 64-bit Windows, with the production tag. A folder of
// a module that holds compiled packages and a licence of its own is listed too.
func GoModules(root string) ([]Module, error) {
	cmd := exec.Command("go", "list", "-tags", "production", "-deps",
		"-f", "{{$dir := .Dir}}{{with .Module}}{{if not .Main}}{{.Path}}\t{{.Version}}\t{{.Dir}}\t{{$dir}}{{end}}{{end}}", "./cmd/smidja-explorer")
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0")
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %w", err)
	}
	found := map[string]Module{}
	lines := bufio.NewScanner(bytes.NewReader(out))
	for lines.Scan() {
		f := strings.Split(strings.TrimSpace(lines.Text()), "\t")
		if len(f) != 4 {
			continue
		}
		mod := Module{Path: f[0], Version: f[1], Dir: f[2]}
		found[mod.Path] = mod
		if err := addNested(found, mod, f[3]); err != nil {
			return nil, err
		}
	}
	mods := make([]Module, 0, len(found))
	for _, m := range found {
		mods = append(mods, m)
	}
	slices.SortFunc(mods, func(a, b Module) int { return cmp.Compare(a.Path, b.Path) })
	return mods, lines.Err()
}

// addNested adds the folders from a package's up to its module's, without the
// module's own, that hold a licence file: code the module took from others.
func addNested(found map[string]Module, mod Module, pkgDir string) error {
	rel, err := filepath.Rel(mod.Dir, pkgDir)
	if err != nil {
		return err
	}
	for ; rel != "."; rel = filepath.Dir(rel) {
		path := mod.Path + "/" + filepath.ToSlash(rel)
		if _, ok := found[path]; ok {
			continue
		}
		dir := filepath.Join(mod.Dir, rel)
		has, err := hasLicence(dir)
		if err != nil {
			return err
		}
		if has {
			found[path] = Module{Path: path, Version: mod.Version, Dir: dir}
		}
	}
	return nil
}

// hasLicence says whether a folder holds a licence file.
func hasLicence(dir string) (bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false, err
	}
	return slices.ContainsFunc(entries, func(e os.DirEntry) bool {
		return !e.IsDir() && licenceFile.MatchString(e.Name())
	}), nil
}

// lockFile is the part of package-lock.json read here.
type lockFile struct {
	Packages map[string]struct {
		Version string `json:"version"`
		License string `json:"license"`
		Dev     bool   `json:"dev"`
	} `json:"packages"`
}

// NpmPackages lists the production packages of the UI from its lock file.
func NpmPackages(frontend string) ([]Package, error) {
	data, err := os.ReadFile(filepath.Join(frontend, "package-lock.json"))
	if err != nil {
		return nil, err
	}
	var lock lockFile
	if err := json.Unmarshal(data, &lock); err != nil {
		return nil, err
	}
	var pkgs []Package
	for key, p := range lock.Packages {
		if key == "" || p.Dev {
			continue
		}
		name := key[strings.LastIndex(key, "node_modules/")+len("node_modules/"):]
		pkgs = append(pkgs, Package{Name: name, Version: p.Version, Licence: p.License, Dir: filepath.Join(frontend, filepath.FromSlash(key))})
	}
	slices.SortFunc(pkgs, func(a, b Package) int { return cmp.Compare(a.Name, b.Name) })
	return pkgs, nil
}

// licenceFile is the name of a file that holds a licence or a notice.
var licenceFile = regexp.MustCompile(`(?i)^(licen[cs]e|copying|notice)([.-][a-z0-9.-]*)?$`)

// mainLicence is the name of the file that holds a package's own licence,
// next to which others may name the licences of what it includes.
var mainLicence = regexp.MustCompile(`(?i)^(licen[cs]e|copying)(\.(md|txt))?$`)

// licenceText joins the licence files of a folder, the package's own first,
// and names the licence of that one. It fails when there is none.
func licenceText(dir string) (text, licence string, err error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", "", err
	}
	var own, rest []string
	for _, e := range entries {
		if e.IsDir() || !licenceFile.MatchString(e.Name()) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return "", "", err
		}
		if mainLicence.MatchString(e.Name()) {
			own = append(own, clean(string(data)))
		} else {
			rest = append(rest, clean(string(data)))
		}
	}
	parts := append(own, rest...)
	if len(parts) == 0 {
		return "", "", fmt.Errorf("no licence file in %s", dir)
	}
	return strings.Join(parts, "\n\n"), detect(parts[0]), nil
}

// readTexts joins files named relative to root.
func readTexts(root string, files []string) (string, error) {
	var parts []string
	for _, f := range files {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f)))
		if err != nil {
			return "", err
		}
		parts = append(parts, clean(string(data)))
	}
	return strings.Join(parts, "\n\n"), nil
}

// clean gives a text LF line ends and no blank lines around it.
func clean(text string) string {
	return strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
}

// textKey names a text by its content.
func textKey(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:6])
}

// The licences a text is recognised by, most specific first.
var knownLicences = []struct{ name, mark string }{
	{"Apache-2.0", "Apache License"},
	{"MPL-2.0", "Mozilla Public License Version 2.0"},
	{"MIT", "Permission is hereby granted, free of charge"},
	{"ISC", "Permission to use, copy, modify, and/or distribute"},
	{"BSD-3-Clause", "Neither the name"},
	{"BSD-2-Clause", "Redistribution and use in source and binary forms"},
}

// detect names the licence of a text, or says to read it.
func detect(text string) string {
	for _, l := range knownLicences {
		if strings.Contains(text, l.mark) {
			return l.name
		}
	}
	return "See the text"
}
