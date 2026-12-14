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

// kitsFS holds this command's own extensions as they are packed and
// served: each one's manifest without run, which packing adds, the view of
// each place by its id and its canvas components' files.
//
//go:embed places frame
var kitsFS embed.FS

// The two extensions of kitsFS by their folder, which is also the name
// serve's --kit and the variable of vars.json give them: Places check (M3)
// and Frame check (the canvas frame's isolation check, frame.json).
const (
	kitPlaces = "places"
	kitFrame  = "frame"
)

// The views' folder of an extension, and where its package keeps the tool.
const (
	viewsDir   = "views"
	programDir = "bin"
)

// The toasts the tool answers a press with, by the action's id; the checks
// look for them (build/livecheck/checks/m3.json). Frame check's press is
// the trap's verdict (trap.go).
var pressed = map[string]string{
	"press": "Pressed in the tab.",
	"save":  "The note is saved.",
}

// kitOptions is the command line of extlive places and extlive frame.
type kitOptions struct {
	program, out, at string
}

// packKit packs one of this command's extensions (kit): its manifest with
// run made this program built for the sandbox (-program), started with
// serve --kit kit, its views, each checked as the app checks it for its
// place, its components' files and the program.
func packKit(kit string, args []string) error {
	o, err := parseKit(kit, args)
	if err != nil {
		return err
	}
	tool, err := readProgram(o.program)
	if err != nil {
		return err
	}
	files, err := kitFiles(kit, tool)
	if err != nil {
		return err
	}
	pkg, err := writePackage(files, o.out, o.at, kit)
	if err != nil {
		return err
	}
	fmt.Printf("extlive: %s packed as %s\n", kit, pkg)
	return nil
}

func parseKit(kit string, args []string) (kitOptions, error) {
	var o kitOptions
	fs := flag.NewFlagSet("extlive "+kit, flag.ContinueOnError)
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

// kitFiles are a package's files: the embedded folder, the manifest with
// its run, and the tool.
func kitFiles(kit string, tool program) (map[string][]byte, error) {
	sub, err := fs.Sub(kitsFS, kit)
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
	files[manifestFile], err = fixture.AsProgram(files[manifestFile], tool.system, entry, []string{"serve", "--port", "{port}", "--kit", kit})
	files[entry] = tool.data
	return files, err
}

// kitManifest is what checkViews reads of a manifest.
type kitManifest struct {
	Places []struct {
		ID string `json:"id"`
		In string `json:"in"`
	} `json:"places"`
	Components []struct {
		ID    string `json:"id"`
		Entry string `json:"entry"`
	} `json:"components"`
}

// checkViews holds every place of the manifest to a view the app draws
// whole: checked for the place's kind and the manifest's components, with
// no problem; and every component to an entry in the package.
func checkViews(files map[string][]byte) error {
	var m kitManifest
	if err := json.Unmarshal(files[manifestFile], &m); err != nil {
		return err
	}
	components := make([]string, 0, len(m.Components))
	for _, k := range m.Components {
		if _, ok := files[k.Entry]; !ok {
			return fmt.Errorf("the component %s has no entry %s", k.ID, k.Entry)
		}
		components = append(components, k.ID)
	}
	for _, p := range m.Places {
		view, ok := files[viewFile(p.ID)]
		if !ok {
			return fmt.Errorf("the place %s has no view", p.ID)
		}
		if err := checkView(p.ID, view, blocks.Env{Place: p.In, Components: components}); err != nil {
			return err
		}
	}
	return nil
}

// checkView checks one place's view as the app does.
func checkView(id string, view []byte, env blocks.Env) error {
	_, problems, err := blocks.Check(view, env)
	if err != nil {
		return fmt.Errorf("the view of %s: %w", id, err)
	}
	if len(problems) > 0 {
		lines := make([]string, len(problems))
		for i, problem := range problems {
			lines[i] = problem.String()
		}
		return fmt.Errorf("the view of %s: %s", id, strings.Join(lines, "; "))
	}
	return nil
}

// viewFile is the file of a place's view in the extension's folder.
func viewFile(place string) string {
	return path.Join(viewsDir, place+".json")
}
