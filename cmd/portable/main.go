// Command portable makes the portable build: a folder with the app, the
// worker, libvips, the licence and the notices, and a zip of it
// (docs/build.md, step 5). It runs after `wails3 build`.
//
// It writes its own files over the last build's and removes nothing: the
// folder may hold what the app made there since, above all the models
// folder (ADR 0047 §4), so it is never emptied. The zip holds only the files
// this run wrote.
//
//	go run ./cmd/portable   bin/ into bin/portable/smidja-explorer and bin/portable/smidja-explorer-portable.zip
//
// It also writes bin/portable/installer-files.nsh, the same files for the
// installer (build/windows/nsis, ADR 0058): the macros that put them in
// the program folder and take them out by name.
package main

import (
	"archive/zip"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"reflib/internal/instance"
	"reflib/internal/notices"
	"reflib/internal/ownfiles"
	"reflib/internal/platform/program"
)

// shipped are the files of the folder, from the checkout.
var shipped = []string{
	"bin/" + instance.Program, "bin/" + instance.CLI, "bin/" + program.File("smidja-worker"),
	"bin/libvips-42.dll", "LICENSE", "THIRD-PARTY-NOTICES.md",
}

func main() {
	root := flag.String("root", ".", "the checkout")
	name := flag.String("name", instance.AppName, "the name of the folder and of the zip")
	flag.Parse()
	if err := run(*root, *name); err != nil {
		fmt.Fprintln(os.Stderr, "portable:", err)
		os.Exit(1)
	}
}

func run(root, name string) error {
	out := filepath.Join(root, "bin", "portable")
	dir := filepath.Join(out, name)
	if err := os.MkdirAll(filepath.Join(dir, "licenses"), 0o755); err != nil {
		return err
	}
	written := []string{}
	for _, f := range shipped {
		if err := ownfiles.Copy(filepath.Join(root, filepath.FromSlash(f)), filepath.Join(dir, filepath.Base(f)), ownfiles.CopyOptions{}); err != nil {
			return err
		}
		written = append(written, filepath.Base(f))
	}
	licences, err := writeLicences(filepath.Join(dir, "licenses"))
	if err != nil {
		return err
	}
	for _, f := range licences {
		written = append(written, filepath.Join("licenses", f))
	}
	zipped := filepath.Join(out, name+"-portable.zip")
	if err := zipFiles(dir, name, written, zipped); err != nil {
		return err
	}
	full, err := filepath.Abs(dir) // makensis reads a relative path from the script's folder, not from here
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, nsisName), []byte(nsisFiles(full, written)), 0o644); err != nil {
		return err
	}
	fmt.Printf("portable: %s with %d licence files, and %s\n", dir, len(licences), zipped)
	return nil
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// writeLicences writes one file per component: what it is, then its
// licence. It returns the names it wrote.
func writeLicences(dir string) ([]string, error) {
	set, err := notices.Load()
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(set.Components))
	for _, c := range set.Components {
		head := fmt.Sprintf("%s %s\nLicence: %s\n", c.Name, c.Version, c.Licence)
		if c.URL != "" {
			head += c.URL + "\n"
		}
		file := c.Part + "-" + strings.Trim(unsafeName.ReplaceAllString(c.Name, "-"), "-") + ".txt"
		text := head + "\n" + set.Texts[c.Text] + "\n"
		if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o644); err != nil {
			return nil, err
		}
		names = append(names, file)
	}
	return names, nil
}

// zipFiles packs the files of dir named in files, paths below dir, into a
// zip whose entries start with name/. Nothing else in dir goes in.
func zipFiles(dir, name string, files []string, to string) error {
	f, err := os.Create(to)
	if err != nil {
		return err
	}
	w := zip.NewWriter(f)
	for _, rel := range files {
		if err = addToZip(w, filepath.Join(dir, rel), name+"/"+filepath.ToSlash(rel)); err != nil {
			break
		}
	}
	if err != nil {
		_ = w.Close()
		_ = f.Close()
		return err
	}
	if err := w.Close(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func addToZip(w *zip.Writer, path, entry string) error {
	src, err := os.Open(path)
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := w.Create(entry)
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, src)
	return err
}
