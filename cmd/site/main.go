// Command site builds the product's static site from site/ and docs/guide into a folder (bin/site by default):
// the pages in English and Czech, the guide, the design system's stylesheet and fonts, and the extension pages'
// scripts from design/extensions-page. Every link is relative, so the folder can be published as it is: CI builds it
// and publishes it on GitHub Pages (.github/workflows/site.yml, docs/build.md "The site"). With -serve it then shows
// the folder on a local address to look at it; it never publishes.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"reflib/internal/site"
)

func main() {
	out := flag.String("out", filepath.Join("bin", "site"), "the folder to write the site into; its old files are left alone")
	root := flag.String("root", ".", "the repository's root")
	serve := flag.String("serve", "", "after the build, serve the folder on this address (such as localhost:8080) to look at it")
	flag.Parse()
	if err := run(*root, *out); err != nil {
		log.Fatal(err)
	}
	if *serve != "" {
		fmt.Printf("http://%s/\n", *serve)
		srv := &http.Server{Addr: *serve, Handler: http.FileServer(http.Dir(*out)), ReadHeaderTimeout: 5 * time.Second}
		log.Fatal(srv.ListenAndServe())
	}
}

func run(root, out string) error {
	mark, err := os.ReadFile(filepath.Join(root, "design", "icons", "07-loupe-pixel.svg"))
	if err != nil {
		return err
	}
	files, err := site.Build(site.Sources{
		Site:       os.DirFS(filepath.Join(root, "site")),
		Guide:      os.DirFS(filepath.Join(root, "docs", "guide")),
		UI:         os.DirFS(filepath.Join(root, "frontend", "src", "ui")),
		Extensions: os.DirFS(filepath.Join(root, "design", "extensions-page")),
		Mark:       mark,
	})
	if err != nil {
		return err
	}
	if out == "" || out == "." || out == root {
		return errors.New("site: give -out a folder of its own")
	}
	for _, p := range files.Paths() {
		to := filepath.Join(out, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(to, files[p], 0o644); err != nil {
			return err
		}
	}
	fmt.Printf("site: %d files in %s\n", len(files), out)
	return nil
}
