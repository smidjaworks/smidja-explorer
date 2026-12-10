package main

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

const (
	// sourceFile is SOURCE, relative to the module's root.
	sourceFile = "internal/extensions/schema/SOURCE"
	// schemaPath is the explorer profile's schema in smidja-extensions.
	schemaPath = "schema/explorer-1.json"
	// examples and useCases are the folders of examples copied, not below.
	examples = "examples/explorer"
	useCases = "examples/explorer/use-cases"
	// packages is the folder of the shared package vectors, copied with
	// everything below it.
	packages = "testdata/packages"
	// schemaDir and testdata are where the copies go in this module.
	schemaDir = "internal/extensions/schema"
	testdata  = "internal/extensions/testdata"
)

// Copy is one file: its path in smidja-extensions and in this module, both
// with forward slashes.
type Copy struct {
	From, To string
}

// Source is what SOURCE says: the commit copied and every copy.
type Source struct {
	Commit string
	Copies []Copy
}

// pick chooses, from the paths of the commit's files, the ones copied and
// where each goes: the schema, the examples' own files, the use cases and
// the package vectors.
func pick(names []string) []Copy {
	var out []Copy
	for _, n := range names {
		switch dir := path.Dir(n); {
		case n == schemaPath:
			out = append(out, Copy{n, schemaDir + "/" + path.Base(n)})
		case dir == examples && path.Ext(n) == ".json":
			out = append(out, Copy{n, testdata + "/" + path.Base(n)})
		case dir == useCases:
			out = append(out, Copy{n, testdata + "/use-cases/" + path.Base(n)})
		case strings.HasPrefix(n, packages+"/"):
			out = append(out, Copy{n, testdata + "/packages/" + strings.TrimPrefix(n, packages+"/")})
		}
	}
	return out
}

// dropped are the copies of old that src no longer has.
func (src Source) dropped(old Source) []Copy {
	keep := map[string]bool{}
	for _, c := range src.Copies {
		keep[c.To] = true
	}
	var out []Copy
	for _, c := range old.Copies {
		if !keep[c.To] {
			out = append(out, c)
		}
	}
	return out
}

// Bytes is SOURCE's text: a note, the commit, then a line per copy.
func (src Source) Bytes() []byte {
	var b bytes.Buffer
	b.WriteString("# The extensions' shared design, copied from the smidja-extensions repository\n")
	b.WriteString("# by `wails3 task ext:sync` (cmd/extsync). Change them there, never here.\n")
	fmt.Fprintf(&b, "commit %s\n", src.Commit)
	for _, c := range src.Copies {
		fmt.Fprintf(&b, "%s -> %s\n", c.From, c.To)
	}
	return b.Bytes()
}

// parseSource reads SOURCE's text.
func parseSource(b []byte) (Source, error) {
	var src Source
	for i, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		switch {
		case line == "" || strings.HasPrefix(line, "#"):
		case strings.HasPrefix(line, "commit "):
			src.Commit = strings.TrimPrefix(line, "commit ")
		default:
			from, to, ok := strings.Cut(line, " -> ")
			if !ok {
				return Source{}, fmt.Errorf("SOURCE line %d: %q is neither a commit nor a copy", i+1, line)
			}
			src.Copies = append(src.Copies, Copy{from, to})
		}
	}
	if src.Commit == "" {
		return Source{}, fmt.Errorf("SOURCE names no commit")
	}
	return src, nil
}

// readSource reads SOURCE from the module at root.
func readSource(root string) (Source, error) {
	b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(sourceFile)))
	if err != nil {
		return Source{}, err
	}
	return parseSource(b)
}
