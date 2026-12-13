package main

import (
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"reflib/internal/extensions/blocks"
	"reflib/internal/extensions/fixture"
)

// placesFS is Places check as it is packed and served: its manifest
// without run, which places adds, and the view of each place by its id.
//
//go:embed places
var placesFS embed.FS

// The extension's folder in placesFS, its views' folder in it, and where
// the package keeps the tool.
const (
	placesDir  = "places"
	viewsDir   = "views"
	programDir = "bin"
)

// The toasts the tool answers a press with, by the action's id; the checks
// look for them (build/livecheck/checks/m3.json).
var pressed = map[string]string{
	"press": "Pressed in the tab.",
	"save":  "The note is saved.",
}

// placesOptions is the command line of extlive places.
type placesOptions struct {
	program, out, at string
}

// places packs Places check: its manifest with run made this program built
// for the sandbox (-program), started with serve, its views, each checked
// as the app checks it for its place, and the program.
func places(args []string) error {
	o, err := parsePlaces(args)
	if err != nil {
		return err
	}
	tool, err := readProgram(o.program)
	if err != nil {
		return err
	}
	files, err := placesFiles(tool)
	if err != nil {
		return err
	}
	pkg, err := writePackage(files, o.out, o.at, placesDir)
	if err != nil {
		return err
	}
	fmt.Printf("extlive: Places check packed as %s\n", pkg)
	return nil
}

func parsePlaces(args []string) (placesOptions, error) {
	var o placesOptions
	fs := flag.NewFlagSet("extlive places", flag.ContinueOnError)
	fs.StringVar(&o.program, "program", "", "this program built for the sandbox: <system>=<its path> (required)")
	fs.StringVar(&o.out, "out", "", "the folder whose fixture/ gets the package (required)")
	fs.StringVar(&o.at, "at", "", "where the sandbox sees the fixture, for the package's path the check types (required)")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if o.program == "" || o.out == "" || o.at == "" {
		return o, errors.New("-program, -out and -at are required")
	}
	return o, nil
}

// placesFiles are the package's files: the embedded folder, the manifest
// with its run, and the tool.
func placesFiles(tool program) (map[string][]byte, error) {
	sub, err := fs.Sub(placesFS, placesDir)
	if err != nil {
		return nil, err
	}
	files, err := fixture.ReadTree(sub)
	if err != nil {
		return nil, err
	}
	if err := checkViews(files); err != nil {
		return nil, err
	}
	entry := path.Join(programDir, tool.name)
	files[manifestFile], err = fixture.AsProgram(files[manifestFile], tool.system, entry, []string{"serve", "--port", "{port}"})
	files[entry] = tool.data
	return files, err
}

// checkViews holds every place of the manifest to a view the app draws
// whole: checked for the place's kind, with no problem.
func checkViews(files map[string][]byte) error {
	var m struct {
		Places []struct {
			ID string `json:"id"`
			In string `json:"in"`
		} `json:"places"`
	}
	if err := json.Unmarshal(files[manifestFile], &m); err != nil {
		return err
	}
	for _, p := range m.Places {
		view, ok := files[viewFile(p.ID)]
		if !ok {
			return fmt.Errorf("the place %s has no view", p.ID)
		}
		_, problems, err := blocks.Check(view, blocks.Env{Place: p.In})
		if err != nil {
			return fmt.Errorf("the view of %s: %w", p.ID, err)
		}
		if len(problems) > 0 {
			lines := make([]string, len(problems))
			for i, problem := range problems {
				lines[i] = problem.String()
			}
			return fmt.Errorf("the view of %s: %s", p.ID, strings.Join(lines, "; "))
		}
	}
	return nil
}

// viewFile is the file of a place's view in the extension's folder.
func viewFile(place string) string {
	return path.Join(viewsDir, place+".json")
}
