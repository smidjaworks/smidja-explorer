// Command site builds the product's static site from site/ and docs/guide into a folder (bin/site by default):
// the pages in English and Czech, the guide, the design system's stylesheet and fonts, and the extension pages'
// scripts from design/extensions-page. Every link is relative, so the folder can be published as it is. With
// -serve it then shows the folder on a local address to look at it; with -publish it builds the committed site and
// pushes it to a remote's gh-pages branch, which GitHub Pages serves (docs/build.md "The site"); with -features it
// writes docs/features.md, the Features page as Markdown.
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

	"reflib/internal/productsite"
)

func main() {
	out := flag.String("out", filepath.Join("bin", "site"), "the folder to write the site into; its old files are left alone")
	root := flag.String("root", ".", "the repository's root")
	serve := flag.String("serve", "", "after the build, serve the folder on this address (such as localhost:8080) to look at it")
	to := flag.String("publish", "", "build the site and push it to this Git remote's gh-pages branch (such as origin), and nothing else")
	features := flag.Bool("features", false, "write "+productsite.FeaturesMarkdownPath+", the Features page as Markdown, and nothing else")
	flag.Parse()
	if *features {
		if err := writeFeatures(*root); err != nil {
			log.Fatal(err)
		}
		return
	}
	if *to != "" {
		if err := publish(*root, *to); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := run(*root, *out); err != nil {
		log.Fatal(err)
	}
	if *serve != "" {
		fmt.Printf("http://%s/\n", *serve)
		srv := &http.Server{Addr: *serve, Handler: http.FileServer(http.Dir(*out)), ReadHeaderTimeout: 5 * time.Second}
		log.Fatal(srv.ListenAndServe())
	}
}

func sources(root string) (productsite.Sources, error) {
	mark, err := os.ReadFile(filepath.Join(root, "design", "icons", "07-loupe-pixel.svg"))
	if err != nil {
		return productsite.Sources{}, err
	}
	return productsite.Sources{
		Site:       os.DirFS(filepath.Join(root, "site")),
		Guide:      os.DirFS(filepath.Join(root, "docs", "guide")),
		UI:         os.DirFS(filepath.Join(root, "frontend", "src", "ui")),
		Extensions: os.DirFS(filepath.Join(root, "design", "extensions-page")),
		Mark:       mark,
	}, nil
}

// writeFeatures writes docs/features.md from site/features.json.
func writeFeatures(root string) error {
	src, err := sources(root)
	if err != nil {
		return err
	}
	md, err := productsite.FeaturesMarkdown(src)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, filepath.FromSlash(productsite.FeaturesMarkdownPath)), md, 0o644)
}

func run(root, out string) error {
	src, err := sources(root)
	if err != nil {
		return err
	}
	files, err := productsite.Build(src)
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
