package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"reflib/internal/extensions/fixture"
)

// manifestFile is an extension's manifest in its folder.
const manifestFile = "extension.json"

// sampleOptions is the command line of extlive sample.
type sampleOptions struct {
	from, node, out, at, name string
}

// sample packs a sample whose tool is a script as an exe extension that
// starts the runtime's program brought in the package: the sample's files
// as they are, the program beside them, and the manifest's run made that
// program with the script and its args as the arguments.
func sample(args []string) error {
	o, err := parseSample(args)
	if err != nil {
		return err
	}
	files, err := fixture.ReadTree(os.DirFS(o.from))
	if err != nil {
		return err
	}
	raw, ok := files[manifestFile]
	if !ok {
		return fmt.Errorf("%s has no %s", o.from, manifestFile)
	}
	node, err := readProgram(o.node)
	if err != nil {
		return err
	}
	script, err := fixture.ScriptRun(raw)
	if err != nil {
		return err
	}
	if files[manifestFile], err = fixture.AsProgram(raw, node.system, node.name, script); err != nil {
		return err
	}
	files[node.name] = node.data
	pkg, err := writePackage(files, o.out, o.at, o.name)
	if err != nil {
		return err
	}
	fmt.Printf("extlive: %s packed as %s, started by its own %s\n", o.from, pkg, node.name)
	return nil
}

func parseSample(args []string) (sampleOptions, error) {
	var o sampleOptions
	fs := flag.NewFlagSet("extlive sample", flag.ContinueOnError)
	fs.StringVar(&o.from, "from", "", "the sample's folder, with its extension.json (required)")
	fs.StringVar(&o.node, "node", "", "the runtime's program put into the package: <system>=<its path, or its name on PATH> (required)")
	fs.StringVar(&o.out, "out", "", "the folder whose fixture/ gets the package (required)")
	fs.StringVar(&o.at, "at", "", "where the sandbox sees the fixture, for the package's path the check types (required)")
	fs.StringVar(&o.name, "var", "", "the name the package's path gets in vars.json (required)")
	if err := fs.Parse(args); err != nil {
		return o, err
	}
	if o.from == "" || o.node == "" || o.out == "" || o.at == "" || o.name == "" {
		return o, errors.New("-from, -node, -out, -at and -var are required")
	}
	return o, nil
}
