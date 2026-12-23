package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// windowsPackages run here whole: Windows' own code, the real worker, the
// ffmpeg of this computer, and the sister repository beside the checkout.
var windowsPackages = []string{"./internal/platform/...", "./internal/worker/...", "./internal/video", "./cmd/extsync"}

// onWindows runs the Windows group with go test's flags: the packages above,
// and beside them the tests elsewhere that call testkit.Windows.
func onWindows(ctx context.Context, root string, flags []string) error {
	marked, err := markedTests(root)
	if err != nil {
		return err
	}
	base := append([]string{"test", "-vet=off"}, flags...)
	runs := [][]string{append(slices.Clone(base), windowsPackages...)}
	if len(marked) > 0 {
		runs = append(runs, append(append(slices.Clone(base), "-run", namesPattern(marked)), slices.Sorted(maps.Keys(marked))...))
	}
	errs := make([]error, len(runs))
	outs := make([]bytes.Buffer, len(runs))
	var wg sync.WaitGroup
	for i, args := range runs {
		wg.Go(func() {
			cmd := exec.CommandContext(ctx, "go", args...)
			cmd.Dir, cmd.Stdout, cmd.Stderr = root, &outs[i], &outs[i]
			errs[i] = cmd.Run()
		})
	}
	wg.Wait()
	for i := range outs {
		_, _ = outs[i].WriteTo(os.Stdout)
	}
	return errors.Join(errs...)
}

// namesPattern is the -run of the tests found. A name two packages share runs
// in both, which costs little.
func namesPattern(marked map[string][]string) string {
	var names []string
	for _, tests := range marked {
		names = append(names, tests...)
	}
	slices.Sort(names)
	return "^(" + strings.Join(slices.Compact(names), "|") + ")$"
}

// markedTests is the tests that call testkit.Windows, by their package
// (./internal/app), read from the source.
func markedTests(root string) (map[string][]string, error) {
	marked := map[string][]string{}
	for _, top := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, "_test.go") {
				return err
			}
			names, err := markedIn(path)
			if err != nil || len(names) == 0 {
				return err
			}
			rel, err := filepath.Rel(root, filepath.Dir(path))
			pkg := "./" + filepath.ToSlash(rel)
			marked[pkg] = append(marked[pkg], names...)
			return err
		})
		if err != nil {
			return nil, err
		}
	}
	return marked, nil
}

// markedIn is the tests of one file that call testkit.Windows. A call outside
// a test is an error: which tests it marks could not be told.
func markedIn(path string) ([]string, error) {
	src, err := os.ReadFile(path)
	if err != nil || !bytes.Contains(src, []byte("testkit.Windows(")) {
		return nil, err
	}
	file, err := parser.ParseFile(token.NewFileSet(), path, src, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, d := range file.Decls {
		if !callsWindows(d) {
			continue
		}
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || !strings.HasPrefix(fn.Name.Name, "Test") {
			return nil, fmt.Errorf("%s: testkit.Windows is called outside a test; call it in each test it marks", path)
		}
		names = append(names, fn.Name.Name)
	}
	return names, nil
}

func callsWindows(d ast.Decl) bool {
	found := false
	ast.Inspect(d, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok && sel.Sel.Name == "Windows" {
			if x, ok := sel.X.(*ast.Ident); ok && x.Name == "testkit" {
				found = true
			}
		}
		return !found
	})
	return found
}
