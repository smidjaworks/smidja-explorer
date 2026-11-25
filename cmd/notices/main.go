// Command notices writes internal/notices/licences.json: every part of the
// build that others made, with its version, licence and licence text
// (internal/notices). The build runs it; its test checks the file is whole.
//
//	go run ./cmd/notices             write the file
//	go run ./cmd/notices -root dir   for the checkout at dir
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"reflib/internal/notices"
)

func main() {
	root := flag.String("root", ".", "the checkout")
	flag.Parse()
	if err := run(*root); err != nil {
		fmt.Fprintln(os.Stderr, "notices:", err)
		os.Exit(1)
	}
}

func run(root string) error {
	set, err := notices.Build(root)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(set, "", "  ")
	if err != nil {
		return err
	}
	out := filepath.Join(root, "internal", "notices", "licences.json")
	if err := os.WriteFile(out, append(data, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Printf("notices: %d components, %d texts\n", len(set.Components), len(set.Texts))
	return nil
}
