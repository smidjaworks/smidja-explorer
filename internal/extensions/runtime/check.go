package runtime

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"reflib/internal/contracts"
	"reflib/internal/extensions"
)

// Run is the manifest's run, as far as the runtimes need it.
type Run struct {
	Runtime string
	// Entry is the script of node and python, or exe's program for every
	// system; Entries is exe's program per system ("windows-amd64").
	// Both are paths in the extension's folder.
	Entry   string
	Entries map[string]string
	// Requires bounds the runtime's version: ">=18", ">=3.10 <4".
	Requires string
	// Command is command's program: a name on PATH, or a path.
	Command string
	// Image is docker's image, pinned by digest ("name@sha256:…") or by a
	// tag; Port is the port the tool listens on inside the container.
	Image string
	Port  int
	// Args follow the entry; "{port}" in them is the tool's port.
	Args []string
}

// Where is what a check needs beside the manifest.
type Where struct {
	Dir    string // the extension's folder
	Target string // this system as manifests name it (program.Target): "windows-amd64"
	Path   string // the runtime's program the owner set; "" looks on PATH
}

// Prober is what Check asks of the platform (contracts.Programs).
type Prober interface {
	FindProgram(name, at string) (contracts.FoundProgram, error)
	ProgramOutput(ctx context.Context, path string, args ...string) (string, error)
}

// Status is what a check found, as a code the interface words.
type Status string

const (
	Ready       Status = "ready"           // found, and its version within requires
	Missing     Status = "missing"         // no program of the runtime found
	StoreAlias  Status = "store_alias"     // only the Windows Store's stand-in, which offers to install it
	TooOld      Status = "too_old"         // found, its version below requires
	TooNew      Status = "too_new"         // found, its version above requires
	NoVersion   Status = "no_version"      // found, but its version could not be read
	NoEntry     Status = "no_entry"        // exe: no program for this system, or not in the folder
	Unknown     Status = "unknown_runtime" // a runtime the app does not know
	BadRequires Status = "bad_requires"    // requires is not bounds on dotted numbers
	EngineDown  Status = "engine_down"     // docker: the client found, its engine not answering
	BadRun      Status = "bad_run"         // docker: no image, an image that is not a reference, or no container port
)

// Result is a runtime checked: what the owner is told, and what Start
// needs.
type Result struct {
	Runtime  string
	Status   Status
	Program  string   // the program's path, when found
	Prefix   []string // arguments before the entry: py's "-3"
	Version  string   // as read, when read
	Engine   string   // docker: the engine's version, when it answered
	Pinned   bool     // docker: the image is pinned by its digest; a tag is accepted, and said
	Requires string   // the manifest's
	Download string   // where to send the owner, from the table
}

// OK says whether the tool may start.
func (r Result) OK() bool { return r.Status == Ready }

// versionTimeout is how long a version's short run may take.
const versionTimeout = 5 * time.Second

// Check finds run's runtime and checks it; nothing is started. A runtime
// with a version is checked for every program in its row until one is
// ready; what the first found said is kept otherwise.
func Check(ctx context.Context, p Prober, run Run, w Where) Result {
	rt, ok := Lookup(run.Runtime)
	res := Result{Runtime: run.Runtime, Requires: run.Requires, Download: rt.Download}
	switch {
	case !ok:
		res.Status = Unknown
	case run.Runtime == Exe:
		res.Status, res.Program = checkExe(p, run, w)
	case run.Runtime == Docker:
		res = checkDocker(ctx, p, rt, run, w, res)
	case run.Runtime == Command:
		res.Status, res.Program = checkCommand(p, run, w)
	default:
		res = checkVersioned(ctx, p, rt, run, w, res)
	}
	return res
}

// checkExe finds the program for this system in the extension's folder.
func checkExe(p Prober, run Run, w Where) (Status, string) {
	entry := extensions.Entry{Path: run.Entry, ByPlatform: run.Entries}.For(w.Target)
	if entry == "" {
		return NoEntry, ""
	}
	found, err := p.FindProgram("", inDir(w.Dir, entry))
	if err != nil {
		return NoEntry, ""
	}
	return Ready, found.Path
}

// checkCommand finds command's program: on PATH by its name, or at its
// path, which a relative one takes from the extension's folder.
func checkCommand(p Prober, run Run, w Where) (Status, string) {
	name, at := run.Command, ""
	if strings.ContainsAny(name, `/\`) {
		name, at = "", inDir(w.Dir, run.Command)
	}
	if name == "" && at == "" {
		return Missing, ""
	}
	found, err := p.FindProgram(name, at)
	if err != nil || found.StoreAlias {
		return Missing, ""
	}
	return Ready, found.Path
}

// inDir is path taken from dir unless it is absolute.
func inDir(dir, path string) string {
	if filepath.IsAbs(path) || dir == "" {
		return path
	}
	return filepath.Join(dir, path)
}

// checkVersioned tries the runtime's programs, or the one the owner set,
// until one is ready.
func checkVersioned(ctx context.Context, p Prober, rt Runtime, run Run, w Where, res Result) Result {
	req, err := ParseRequires(strings.TrimSpace(rt.Floor + " " + run.Requires))
	if err != nil {
		res.Status = BadRequires
		return res
	}
	programs := rt.Programs
	if w.Path != "" {
		programs = []Program{{}}
	}
	res.Status = Missing
	first := true
	for _, prog := range programs {
		found, err := p.FindProgram(prog.Name, w.Path)
		if err != nil {
			continue
		}
		if found.StoreAlias {
			if res.Status == Missing {
				res.Status = StoreAlias
			}
			continue
		}
		got := versionOf(ctx, p, rt, prog, found.Path, req, res)
		if got.OK() {
			return got
		}
		if first {
			res, first = got, false
		}
	}
	return res
}

// versionOf reads a found program's version and compares it.
func versionOf(ctx context.Context, p Prober, rt Runtime, prog Program, path string, req Requires, res Result) Result {
	res.Program, res.Prefix = path, prog.Prefix
	ctx, cancel := context.WithTimeout(ctx, versionTimeout)
	defer cancel()
	out, err := p.ProgramOutput(ctx, path, append(slices.Clone(prog.Prefix), rt.VersionArgs...)...)
	m := rt.Version.FindStringSubmatch(out)
	if m == nil || (err != nil && !rt.Engine) {
		res.Status = NoVersion
		return res
	}
	v, _ := ParseVersion(m[1])
	res.Version = v.String()
	res.Status = within(req, v)
	if res.Status == Ready && rt.Engine {
		res.Engine = m[2]
		if res.Engine == "" {
			res.Status = EngineDown
		}
	}
	return res
}

// within is Ready, TooOld or TooNew as v meets req.
func within(req Requires, v Version) Status {
	switch ok, low := req.Within(v); {
	case ok:
		return Ready
	case low:
		return TooOld
	default:
		return TooNew
	}
}

// checkDocker checks the image and the port the manifest gives, then the
// client and its engine.
func checkDocker(ctx context.Context, p Prober, rt Runtime, run Run, w Where, res Result) Result {
	pinned, ok := imageRef(run.Image)
	if !ok || run.Port < 1 || run.Port > 65535 {
		res.Status = BadRun
		return res
	}
	res = checkVersioned(ctx, p, rt, run, w, res)
	res.Pinned = pinned
	return res
}
