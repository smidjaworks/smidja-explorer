package main

import (
	"errors"
	"fmt"
	"os"
	"regexp"

	"reflib/internal/update"
)

// place is a file that names the app's version: at's one group is the version, found count times.
type place struct {
	file  string
	at    *regexp.Regexp
	count int
}

const three = `(\d+\.\d+\.\d+)`

// places are every file that names the version. The first is the app's own; the test holds the rest to it.
var places = []place{
	{"internal/update/build.go", regexp.MustCompile(`(?m)^const Version = "` + three + `"`), 1},
	{"build/config.yml", regexp.MustCompile(`(?m)^  version: "` + three + `"`), 1},
	{"build/windows/info.json", regexp.MustCompile(`"(?:file_version|product_version|FileVersion|ProductVersion)": "` + three + `"`), 4},
	{"build/windows/wails.exe.manifest", regexp.MustCompile(`name="local\.smidja-explorer" version="` + three + `"`), 1},
	{"build/windows/nsis/wails_tools.nsh", regexp.MustCompile(`!define INFO_PRODUCTVERSION "` + three + `"`), 1},
	{"frontend/package.json", regexp.MustCompile(`(?m)^  "version": "` + three + `"`), 1},
	{"frontend/package-lock.json", regexp.MustCompile(`"name": "reflib-ui",\s+"version": "` + three + `"`), 2},
	{"site/site.json", regexp.MustCompile(`"version": "` + three + `"`), 1},
}

// versions reads the versions a file names; an error when it names another number of them than it should.
func (p place) versions(data []byte) ([]string, error) {
	found := p.at.FindAllSubmatch(data, -1)
	if len(found) != p.count {
		return nil, fmt.Errorf("%s names the version %d times, not %d", p.file, len(found), p.count)
	}
	out := make([]string, len(found))
	for i, m := range found {
		out[i] = string(m[1])
	}
	return out, nil
}

// with is the file's text with every version it names put to version.
func (p place) with(data []byte, version string) []byte {
	var out []byte
	at := 0
	for _, m := range p.at.FindAllSubmatchIndex(data, -1) {
		out = append(append(out, data[at:m[2]]...), version...)
		at = m[3]
	}
	return append(out, data[at:]...)
}

// currentVersion is the version every file agrees on.
func currentVersion(root string) (string, error) {
	version := ""
	var errs []error
	for _, p := range places {
		data, err := os.ReadFile(inRoot(root, p.file))
		if err != nil {
			return "", err
		}
		named, err := p.versions(data)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		for _, v := range named {
			if version == "" {
				version = v
			}
			if v != version {
				errs = append(errs, fmt.Errorf("%s says %s, %s says %s", p.file, v, places[0].file, version))
			}
		}
	}
	return version, errors.Join(errs...)
}

func versionCommand(root string, args []string) error {
	now, err := currentVersion(root)
	if err != nil {
		return err
	}
	if len(args) == 0 {
		fmt.Println(now)
		return nil
	}
	next := args[0]
	switch {
	case len(args) != 1 || update.Clean(next) != next:
		return errors.New("a version is three numbers, such as 0.2.0")
	case !update.Newer(next, now):
		return fmt.Errorf("%s is not above %s", next, now)
	}
	if err := setVersion(root, next); err != nil {
		return err
	}
	fmt.Printf("release: %s, was %s. Write its section in docs/guide/en/whats-new.md and its Czech in cs.\n", next, now)
	return nil
}

func setVersion(root, version string) error {
	for _, p := range places {
		path := inRoot(root, p.file)
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.WriteFile(path, p.with(data, version), 0o644); err != nil {
			return err
		}
	}
	return nil
}
