// Command extlive is the fixture of the extensions' M2 and M3 live checks
// (docs/design/extensions-implementation.md, steps 3.5 and 4.7; ADR 0073),
// beside cmd/fakesites, which writes the dead-link checker's part of both:
// the samples of smidja-extensions packed for Windows Sandbox, the small
// pictures the checks tag, an extension of its own with a tool tab and a
// settings place, and the helper the checks start inside the sandbox.
//
// On the host, before the run (the tasks livecheck:m2 and livecheck:m3):
//
//	extlive sample -from <sample's folder> -node <system>=<node> -out <folder> -at <path> -var <name>
//	extlive places -program <system>=<extlive built for the sandbox> -out <folder> -at <path>
//	extlive pictures -out <folder> [-n 4] [-prefix p] [-seed 1]
//
// sample (sample.go) packs a sample whose tool is a script of Node
// (samples/explorer/rule-engine, source-lookup) as an exe extension: the
// sandbox has no Node and no network to get one, so the host's own Node
// program (-node: its path, or its name on PATH) goes into the package and
// the manifest's run starts it with the script. Nothing else of the sample
// changes. places (places.go) packs this command's own extension, Places
// check (places/): a tool tab and a settings place, each a small view with
// one press, answered by extlive serve. Both sign the package with a key
// made for the run and never written (internal/extensions/fixture), write
// it into -out's fixture/, and add its path as the sandbox sees it (-at)
// to fixture/vars.json under -var (places: "places"). pictures
// (pictures.go) writes -n small PNG pictures, no two the same, and none
// the same as cmd/fakesites' (another size).
//
// Inside the sandbox, as a check's start steps and as Places check's tool:
//
//	extlive copy <from> <to>
//	extlive run <program> [arguments]
//	extlive serve --port <port>
//
// copy copies a folder into another, which it makes: the library a check
// may write, since the sandbox maps the host's folders read only, and the
// files that arrive in it later. run runs a program to its end: smidja,
// the owner's command line, tagging a file. Both then stay three seconds
// and end (sandbox.go): a start step fails a program that is gone within
// its first second, and writes its errors to one file a program's name,
// so a check leaves five seconds between two of them. serve (serve.go) is
// the tool the app starts: the handshake, view and action on loopback.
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
var errUsage = errors.New("usage: extlive sample|places|pictures|copy|run|serve … (go doc ./cmd/extlive)")

func run(args []string) error {
	if len(args) == 0 {
		return errUsage
	}
	switch verb, rest := args[0], args[1:]; verb {
	case "sample":
		return sample(rest)
	case "places":
		return places(rest)
	case "pictures":
		return pictures(rest)
	case "copy":
		return copyThenStay(rest)
	case "run":
		return runThenStay(rest)
	case "serve":
		return serve(rest)
	}
	return errUsage
}
