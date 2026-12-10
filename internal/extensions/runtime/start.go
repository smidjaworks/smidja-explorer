package runtime

import (
	"errors"
	"slices"
	"strconv"
	"strings"
)

// ErrNotReady: Start was given a check that did not find the runtime ready.
var ErrNotReady = errors.New("runtime: the runtime is not ready")

// PortMark in run's args is replaced by the tool's port.
const PortMark = "{port}"

// Tool is the extension a command is built for.
type Tool struct {
	ID   string // the extension's id, in docker's container name
	Port int    // the free loopback port the app chose for it
}

// Launch is how a tool starts: what the owner agrees to, and what the
// platform starts in the extension's folder, with SMIDJA_PORT and
// SMIDJA_KEY in its environment.
type Launch struct {
	Program string
	Args    []string
	Dir     string
	// Container is docker's container name; Stops are the commands, each
	// run with Program, that end it, as ending the CLI does not always.
	// Empty for the other runtimes, which end with their job.
	Container string
	Stops     [][]string
}

// Start builds the command of a checked runtime: exe and command run
// their program with the args; node and python run theirs with the
// prefix, the entry and the args; docker runs the image with the port on
// loopback (dockerArgs). {port} in the args is the tool's port.
func Start(run Run, checked Result, w Where, tool Tool) (Launch, error) {
	return build(run, checked, w, strconv.Itoa(tool.Port), containerName(tool.ID))
}

// Shown is the command a tool starts with as the owner agrees to it: the
// program's path and every argument, with {port} for the port, which each
// start chooses anew, and docker's container named with {random} at its
// end, as each start names it anew. The same run, runtime and folder give
// the same line; a change of any is a command to agree to again.
func Shown(run Run, checked Result, w Where, id string) (string, error) {
	launch, err := build(run, checked, w, PortMark, containerBase(id)+RandomMark)
	if err != nil {
		return "", err
	}
	parts := make([]string, 0, len(launch.Args)+1)
	for _, p := range append([]string{launch.Program}, launch.Args...) {
		parts = append(parts, quoted(p))
	}
	return strings.Join(parts, " "), nil
}

// RandomMark stands in Shown's line for the end of docker's container
// name, new at each start.
const RandomMark = "{random}"

// build is Start with the port and the container's name as text.
func build(run Run, checked Result, w Where, port, container string) (Launch, error) {
	if !checked.OK() {
		return Launch{}, ErrNotReady
	}
	args := make([]string, 0, len(run.Args))
	for _, a := range run.Args {
		args = append(args, strings.ReplaceAll(a, PortMark, port))
	}
	launch := Launch{Program: checked.Program, Args: args, Dir: w.Dir}
	switch rt, _ := Lookup(checked.Runtime); {
	case rt.Script:
		launch.Args = append(append(slices.Clone(checked.Prefix), run.Entry), args...)
	case rt.Name == Docker:
		launch.Container = container
		launch.Args = dockerArgs(run, container, port, args)
		launch.Stops = dockerStops(container)
	}
	return launch, nil
}

// quoted is an argument as a command line shows it: in quotes when it
// holds a space or a quote, or is empty.
func quoted(arg string) string {
	if arg != "" && !strings.ContainsAny(arg, " \t\"") {
		return arg
	}
	return strconv.Quote(arg)
}

// MissingPrograms are the programs of the manifest's needs.programs that
// are not found: each on PATH by its name, or at the path the owner set
// for it in paths. None is run. A Store stand-in is not the program.
func MissingPrograms(p Prober, names []string, paths map[string]string) []string {
	var missing []string
	for _, name := range names {
		found, err := p.FindProgram(name, paths[name])
		if err != nil || found.StoreAlias {
			missing = append(missing, name)
		}
	}
	return missing
}
