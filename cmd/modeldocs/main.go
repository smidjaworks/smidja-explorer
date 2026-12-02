// Command modeldocs writes docs/models.md from the catalogue built into the
// app (internal/models/catalogue.json): each model by what it is for, what
// it is, its files with their addresses and SHA-256, its licences, and how
// to get its files by hand. The licences' plain lines are the English
// interface text's (frontend/src/i18n/en.ts). Its test fails when the file
// differs from what it writes.
//
//	go run ./cmd/modeldocs             write the file
//	go run ./cmd/modeldocs -root dir   for the checkout at dir
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"

	"reflib/internal/models"
)

func main() {
	root := flag.String("root", ".", "the checkout")
	flag.Parse()
	if err := run(*root); err != nil {
		fmt.Fprintln(os.Stderr, "modeldocs:", err)
		os.Exit(1)
	}
}

// docsPath is the file the command writes, under the checkout.
var docsPath = filepath.Join("docs", "models.md")

func run(root string) error {
	text, err := build(root)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(root, docsPath), text, 0o644); err != nil {
		return err
	}
	fmt.Println("modeldocs: wrote", docsPath)
	return nil
}

// build is docs/models.md for the checkout at root.
func build(root string) ([]byte, error) {
	cat, err := models.BuiltIn()
	if err != nil {
		return nil, err
	}
	summaries, err := readSummaries(filepath.Join(root, "frontend", "src", "i18n", "en.ts"))
	if err != nil {
		return nil, err
	}
	return render(cat, summaries), nil
}

// summaryLine is a licence's plain line in en.ts: its key, then its text,
// on the same line or the next.
var summaryLine = regexp.MustCompile(`"(models\.licence\.[A-Za-z0-9]+)":\s*("(?:[^"\\]|\\.)*")`)

// readSummaries reads the licences' plain lines from the English text.
func readSummaries(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, m := range summaryLine.FindAllSubmatch(data, -1) {
		text, err := strconv.Unquote(string(m[2]))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", m[1], err)
		}
		out[string(m[1])] = text
	}
	return out, nil
}
