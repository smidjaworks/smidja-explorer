// Command portable makes the portable build: a folder with the app, the
// worker, libvips, the licence and the notices, and a zip of it
// (docs/build.md, step 5). It runs after `wails3 build`; the task
// `wails3 task portable` empties the folder first.
//
//	go run ./cmd/portable   bin/ into bin/portable/reflib and bin/portable/reflib-portable.zip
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

	"reflib/internal/notices"
)

// shipped are the files of the folder, from the checkout.
var shipped = []string{"bin/reflib.exe", "bin/rlworker.exe", "bin/libvips-42.dll", "LICENSE", "THIRD-PARTY-NOTICES.md"}

func main() {
	root := flag.String("root", ".", "the checkout")
	name := flag.String("name", "reflib", "the name of the folder and of the zip")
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
	for _, f := range shipped {
		if err := copyFile(filepath.Join(root, filepath.FromSlash(f)), filepath.Join(dir, filepath.Base(f))); err != nil {
			return err
		}
	}
	n, err := writeLicences(filepath.Join(dir, "licenses"))
	if err != nil {
		return err
	}
	zipped := filepath.Join(out, name+"-portable.zip")
	if err := zipFolder(dir, name, zipped); err != nil {
		return err
	}
	fmt.Printf("portable: %s with %d licence files, and %s\n", dir, n, zipped)
	return nil
}

func copyFile(from, to string) error {
	src, err := os.Open(from)
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := os.Create(to)
	if err != nil {
		return err
	}
	if _, err := io.Copy(dst, src); err != nil {
		_ = dst.Close()
		return err
	}
	return dst.Close()
}

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

// writeLicences writes one file per component: what it is, then its licence.
func writeLicences(dir string) (int, error) {
	set, err := notices.Load()
	if err != nil {
		return 0, err
	}
	for _, c := range set.Components {
		head := fmt.Sprintf("%s %s\nLicence: %s\n", c.Name, c.Version, c.Licence)
		if c.URL != "" {
			head += c.URL + "\n"
		}
		file := c.Part + "-" + strings.Trim(unsafeName.ReplaceAllString(c.Name, "-"), "-") + ".txt"
		text := head + "\n" + set.Texts[c.Text] + "\n"
		if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o644); err != nil {
			return 0, err
		}
	}
	return len(set.Components), nil
}

// zipFolder packs dir into a zip whose entries start with name/.
func zipFolder(dir, name, to string) error {
	f, err := os.Create(to)
	if err != nil {
		return err
	}
	w := zip.NewWriter(f)
	err = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		return addToZip(w, path, name+"/"+filepath.ToSlash(rel))
	})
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
