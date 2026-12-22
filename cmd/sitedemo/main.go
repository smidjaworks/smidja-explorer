// Command sitedemo writes the site's demo pictures (boards 185 and 187): small thumbnails of pictures of the demo
// library, each listed in site/credits.json, into site/img/demo/, and site/demo.json with each one's words and
// palette. It reads each picture's record from the Cleveland Museum of Art's Open Access API, takes only a CC0
// one and its web image, and keeps the samples demo.json already has. It is run by hand when the demo changes;
// the site's build reads what it wrote and makes no request.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"reflib/internal/productsite"
)

// perFolder is how many pictures each folder of the demo library gives: 24 in all, as boards 185 and 187 draw.
var perFolder = []struct {
	folder string
	n      int
}{
	{"Armor", 4}, {"Horses", 4}, {"Portraits", 4}, {"Landscapes", 4}, {"Studies", 4}, {"Flowers", 2}, {"Photos", 2},
}

func main() {
	root := flag.String("root", ".", "the repository's root")
	flag.Parse()
	if err := run(*root); err != nil {
		log.Fatal(err)
	}
}

func run(root string) error {
	siteDir := filepath.Join(root, "site")
	credits, err := readCredits(filepath.Join(siteDir, "credits.json"))
	if err != nil {
		return err
	}
	old, err := readDemo(filepath.Join(siteDir, "demo.json"))
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(siteDir, "img", "demo"), 0o755); err != nil {
		return err
	}
	demo := productsite.Demo{Samples: old.Samples}
	for _, c := range pick(credits) {
		t, err := fetchTile(siteDir, c, len(demo.Tiles))
		if err != nil {
			return fmt.Errorf("%s: %w", c.File, err)
		}
		demo.Tiles = append(demo.Tiles, t)
		fmt.Printf("%s %s\n", t.ID, t.Title)
	}
	return writeDemo(filepath.Join(siteDir, "demo.json"), demo)
}

// pick takes the first pictures of each folder, in the order credits.json lists them.
func pick(all []productsite.Credit) []productsite.Credit {
	var out []productsite.Credit
	for _, f := range perFolder {
		n := 0
		for _, c := range all {
			if n < f.n && filepath.ToSlash(filepath.Dir(c.File)) == f.folder {
				out = append(out, c)
				n++
			}
		}
	}
	return out
}
