// Command extsync copies the extensions' shared design into this module:
// the explorer profile's schema into internal/extensions/schema and the
// examples with the use cases and the shared package vectors
// (testdata/packages) into internal/extensions/testdata, from the
// smidja-extensions repository at its HEAD, and writes
// internal/extensions/schema/SOURCE naming the commit and every copy.
// The copies are read from the commit, never from the working tree, so
// SOURCE always names what was copied. A copy SOURCE listed before that is
// no longer in the commit is removed.
//
//	go run ./cmd/extsync                 from ../smidja-extensions
//	go run ./cmd/extsync -from <folder>  from another checkout
//
// Files:
//   - main.go: the flags and the run.
//   - copies.go: which files are copied where, and SOURCE written and read.
//   - git.go: the repository read through git (HEAD, the files, a file's bytes)
//     and the default folder found.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"reflib/cmd/internal/sibling"
)

func main() {
	root := flag.String("root", ".", "this module's root")
	from := flag.String("from", "", "the smidja-extensions checkout (default: ../smidja-extensions beside the module or beside its main checkout)")
	flag.Parse()
	if err := run(*root, *from); err != nil {
		fmt.Fprintln(os.Stderr, "extsync:", err)
		os.Exit(1)
	}
}

// run copies every file of the source's HEAD that copies picks and writes
// SOURCE.
func run(root, from string) error {
	if from == "" {
		found, err := sibling.Find(root, sharedName)
		if err != nil {
			return err
		}
		from = found
	}
	commit, err := sibling.Head(from)
	if err != nil {
		return err
	}
	names, err := gitFiles(from, commit)
	if err != nil {
		return err
	}
	src := Source{Commit: commit, Copies: pick(names)}
	if len(src.Copies) == 0 {
		return fmt.Errorf("%s at %s holds none of %s", from, commit, schemaPath)
	}
	if err := writeCopies(root, from, src); err != nil {
		return err
	}
	fmt.Printf("extsync: %d files from %s at %s\n", len(src.Copies), from, commit[:12])
	return nil
}

// writeCopies writes each copy, removes those the last SOURCE listed that
// are gone, then writes SOURCE.
func writeCopies(root, from string, src Source) error {
	old, _ := readSource(root)
	for _, c := range src.Copies {
		b, err := gitShow(from, src.Commit, c.From)
		if err != nil {
			return err
		}
		dest := filepath.Join(root, filepath.FromSlash(c.To))
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dest, b, 0o644); err != nil {
			return err
		}
	}
	for _, gone := range src.dropped(old) {
		if err := os.Remove(filepath.Join(root, filepath.FromSlash(gone.To))); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return os.WriteFile(filepath.Join(root, filepath.FromSlash(sourceFile)), src.Bytes(), 0o644)
}
