package runtime

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"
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
// SMIDJA_KEY in its environment beside Env.
type Launch struct {
	Program string
	Args    []string
	Dir     string
	// Env are the variables its runtime is started with, "NAME=value":
	// python's noBytecode.
	Env []string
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
// the same line; Agreed says whether one agreed to before is still it.
func Shown(run Run, checked Result, w Where, id string) (string, error) {
	launch, err := build(run, checked, w, PortMark, containerBase(id)+RandomMark)
	if err != nil {
		return "", err
	}
	return line(launch.Program, launch.Args, quoted), nil
}

// Agreed says whether line, which Shown gave when the owner agreed to it,
// is still the command the tool starts with. A program in the extension's
// folder may lie in another folder of its versions, which version tells by
// its name (nil for an extension without versions): an update moves it
// there, and its bytes are held by the program's hash. A line quoted as
// before (quotedBefore) counts too. Any other program, runtime, entry or
// argument is another command.
func Agreed(agreed string, run Run, checked Result, w Where, id string, version func(name string) bool) bool {
	launch, err := build(run, checked, w, PortMark, containerBase(id)+RandomMark)
	if err != nil {
		return false
	}
	return slices.ContainsFunc([]func(string) string{quoted, quotedBefore}, func(quote func(string) string) bool {
		return agreed == line(launch.Program, launch.Args, quote) ||
			version != nil && agreedInVersion(agreed, launch, quote, version)
	})
}

// versionMark stands for the version's folder while two lines are compared:
// no path holds it, and it is never quoted.
const versionMark = "<version>"

// agreedInVersion says whether agreed is launch's line with its program in
// another of the versions' folders, which lie beside launch.Dir.
func agreedInVersion(agreed string, launch Launch, quote func(string) string, version func(name string) bool) bool {
	sep := string(filepath.Separator)
	beside := filepath.Dir(launch.Dir) + sep
	inside, ok := strings.CutPrefix(launch.Program, beside)
	if !ok {
		return false
	}
	folder, rest, ok := strings.Cut(inside, sep)
	if !ok || !version(folder) {
		return false
	}
	before, after, _ := strings.Cut(line(beside+versionMark+sep+rest, launch.Args, quote), versionMark)
	was, starts := strings.CutPrefix(agreed, before)
	was, ends := strings.CutSuffix(was, after)
	return starts && ends && version(was)
}

// line is a program and its arguments as one line, each as quote gives it.
func line(program string, args []string, quote func(string) string) string {
	parts := make([]string, 0, len(args)+1)
	for _, p := range append([]string{program}, args...) {
		parts = append(parts, quote(p))
	}
	return strings.Join(parts, " ")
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
	rt, _ := Lookup(checked.Runtime)
	if rt.Name == Python {
		launch.Env = []string{noBytecode}
	}
	switch {
	case rt.Script:
		launch.Args = append(append(slices.Clone(checked.Prefix), run.Entry), args...)
	case rt.Name == Docker:
		launch.Container = container
		launch.Args = dockerArgs(run, container, port, args)
		launch.Stops = dockerStops(container)
	}
	return launch, nil
}

// noBytecode keeps Python from writing __pycache__ into the extension's
// folder, whose files are all in the hash agreed to: it would be off as
// changed at its next start.
const noBytecode = "PYTHONDONTWRITEBYTECODE=1"

// quoted is an argument as a command line shows it: in quotes when it
// holds a space or a quote, or is empty, a backslash doubled only before a
// quote, as Windows reads it. A character that does not show is named by
// its code, so the line hides nothing.
func quoted(arg string) string {
	arg = visible(arg)
	if arg != "" && !strings.ContainsAny(arg, " \"") {
		return arg
	}
	var b strings.Builder
	slashes := 0
	b.WriteByte('"')
	for _, r := range arg {
		switch r {
		case '\\':
			slashes++
		case '"':
			b.WriteString(strings.Repeat(`\`, slashes+1))
			slashes = 0
		default:
			slashes = 0
		}
		b.WriteRune(r)
	}
	b.WriteString(strings.Repeat(`\`, slashes))
	b.WriteByte('"')
	return b.String()
}

// visible is arg with each control and format character (a line break, a
// mark that turns the text's direction) as {U+000A}.
func visible(arg string) string {
	if !strings.ContainsFunc(arg, hidden) {
		return arg
	}
	var b strings.Builder
	for _, r := range arg {
		if hidden(r) {
			fmt.Fprintf(&b, "{%U}", r)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func hidden(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }

// quotedBefore is quoted as it was at first, every backslash doubled in
// quotes: the lines agreed to then are read by it, and none is written.
func quotedBefore(arg string) string {
	if arg != "" && !strings.ContainsAny(arg, " \t\"") {
		return arg
	}
	return strconv.Quote(arg)
}

// MissingPrograms are the programs of the manifest's needs.programs that
// are not found on PATH. None is run. A Store stand-in is not the program.
func MissingPrograms(p Prober, names []string) []string {
	var missing []string
	for _, name := range names {
		found, err := p.FindProgram(name, "")
		if err != nil || found.StoreAlias {
			missing = append(missing, name)
		}
	}
	return missing
}
