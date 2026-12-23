// Command extlive is the fixture of the extensions' M2 and M3 live checks
// (docs/design/extensions-implementation.md, steps 3.5 and 4.7; ADR 0073)
// of the canvas frame's isolation check (M5), of the check of the files an
// extension draws and of the videos' check, beside cmd/fakesites, which
// writes the dead-link checker's part of M2 and M3: the samples of
// smidja-extensions packed for Windows Sandbox, the small pictures the
// checks tag, two extensions of its own (one with a tool tab and a
// settings place, one with a canvas component that tries to leave its
// frame), and the helper the checks start inside the sandbox.
//
// On the host, before the run (the tasks livecheck:m2, livecheck:m3,
// livecheck:drawn, livecheck:video and livecheck:frame):
//
//	extlive sample -from <sample's folder> -node <system>=<node> -out <folder> -at <path> -var <name>
//	extlive places -program <system>=<extlive built for the sandbox> -out <folder> -at <path>
//	extlive frame -program <system>=<extlive built for the sandbox> -out <folder> -at <path>
//	extlive pictures -out <folder> [-n 4] [-prefix p] [-seed 1]
//	extlive pixels -out <folder>
//	extlive clips -out <folder>
//
// sample (sample.go) packs a sample whose tool is a script of Node
// (samples/explorer/rule-engine, source-lookup) as an exe extension: the
// sandbox has no Node and no network to get one, so the host's own Node
// program (-node: its path, or its name on PATH) goes into the package and
// the manifest's run starts it with the script. Nothing else of the sample
// changes. places (places.go) packs this command's own extension, Places
// check (places/): a tool tab and a settings place, each a small view with
// one press, answered by extlive serve. frame packs the other, Frame check
// (frame/): a tool tab whose canvas component is a document, a script, a
// style sheet and a picture of its own; it asks its tool through the
// bridge, then tries every way out of its frame towards the trap its tool
// opens (trap.go), and Ask the trap's toast is the verdict. Each signs the
// package with a key made for the run and never written
// (internal/extensions/fixture), writes it into -out's fixture/, and adds
// its path as the sandbox sees it (-at) to fixture/vars.json under -var
// (places: "places", frame: "frame"). pictures
// (pictures.go) writes -n small PNG pictures, no two the same, and none
// the same as cmd/fakesites' (another size). pixels (pixels.go) writes files
// of the pixel-text sample's made-up format, for the check of file.preview.
// clips (clips.go) has the host's ffmpeg draw the clips of the videos' check
// (livecheck:video) and copies it into the fixture.
//
// Inside the sandbox, as a check's start steps and as its extensions' tool:
//
//	extlive copy <from> <to>
//	extlive run <program> [arguments]
//	extlive serve --port <port> [--kit places|frame]
//
// copy copies a folder into another, which it makes: the library a check
// may write, since the sandbox maps the host's folders read only, and the
// files that arrive in it later. run runs a program to its end: smidja,
// the owner's command line, tagging a file. Both then stay three seconds
// and end (sandbox.go): a start step fails a program that is gone within
// its first second, and writes its errors to one file a program's name,
// so a check leaves five seconds between two of them. serve (serve.go) is
// the tool the app starts: the handshake, view and action on loopback, and
// for Frame check (--kit frame) canvas.call and the trap.
package main

import (
	"errors"
	"fmt"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "extlive:", err)
		os.Exit(1)
	}
}

// errUsage is a command line extlive does not know.
var errUsage = errors.New("usage: extlive sample|places|pictures|pixels|clips|copy|run|serve … (go doc ./cmd/extlive)")

func run(args []string) error {
	if len(args) == 0 {
		return errUsage
	}
	switch verb, rest := args[0], args[1:]; verb {
	case "sample":
		return sample(rest)
	case "places":
		return packKit(kitPlaces, rest)
	case "frame":
		return packKit(kitFrame, rest)
	case "pictures":
		return pictures(rest)
	case "clips":
		return clips(rest)
	case "pixels":
		return pixels(rest)
	case "copy":
		return copyThenStay(rest)
	case "run":
		return runThenStay(rest)
	case "serve":
		return serve(rest)
	}
	return errUsage
}
