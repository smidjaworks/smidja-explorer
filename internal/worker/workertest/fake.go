// Package workertest is a scripted stand-in for smidja-worker.exe, for tests: a
// test binary whose TestMain calls Main becomes the fake worker when
// started with Env set (Exe gives the binary and the Prepare that sets it
// on the command, never in the test's own environment), and speaks enough of protocol 2 to test the client,
// the supervisor and the worker runners without the real worker.
//
// Names script it, by their last element: a thumbnail path, an input path, a model ID or a runtime
// folder holding "crash" exits the process as a crash would (code 3), and
// one holding "hang" is never answered; one holding "busy" is never
// answered either, and the fake then goes on after its input ends, as a
// worker deep in a long model call does, until it is killed. One holding
// "slow" is answered after SlowFor. "crash-once" crashes the first time
// that name is seen by any fake of the test (it leaves a marker in Dir) and
// works after; "crash-again" works the first time and crashes after, as a
// replay that keeps failing. A thumbnail of a file that exists is a few
// bytes naming it, with a probe of its content; of any other path it is
// unsupported. An input path that does not exist is not_found; a runtime
// folder holding "missing" is runtime_missing; a model ID holding "oom" is
// out_of_memory. Otherwise it answers the methods in order: the runtime
// must be loaded before a model, a model before its requests.
//
// An embedding and the tags are made from the input (Vector, Tags): a warp
// input, which a model reading images takes, gives each matrix of a picture
// its own; a matrix that is not six numbers with an inverse is bad_request.
// detect is answered by a model of DetectorFamily alone, which answers
// nothing else, for an image input: a picture size and the outputs
// load_model named (DetectOutputs when none), made from the path (Detected);
// an output named as one of YuNet's grids has the grid's shape for the
// model's input size (DetectedAt).
package workertest

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// The variables that make a test binary the fake and set it up.
const (
	Env       = "REFLIB_TEST_FAKE_WORKER"     // the mode; set, the binary is the fake
	DirEnv    = "REFLIB_TEST_FAKE_DIR"        // where it logs requests and keeps crash-once markers
	GoldenEnv = "REFLIB_TEST_FAKE_TRANSCRIPT" // the transcript ModeGolden answers from
)

// The modes.
const (
	ModeScripted = "scripted" // as the package says
	ModeDies     = "dies"     // exits with code 3 at once
	ModeGolden   = "golden"   // answers the n-th request with the transcript's n-th response
	ModeProtocol = "protocol" // as scripted, but its hello says the protocol version after the app's
)

// The names that script it.
const (
	Crash      = "crash"
	CrashOnce  = "crash-once"
	CrashAgain = "crash-again"
	Hang       = "hang"
	Busy       = "busy"
	Slow       = "slow"
	// Animated is an animation of AnimFrames frames that play for AnimMs,
	// read as a GIF: the probe and the header say so, and a thumbnail
	// asked for with frames is made of it. Any other file has one frame.
	Animated = "animated"
)

// What the fake says of an Animated file.
const (
	AnimFrames = 6
	AnimMs     = 700
)

// SlowFor is how long a Slow name's answer takes: long enough for a test to
// see the request in the log and act before the answer.
const SlowFor = 500 * time.Millisecond

// Main runs the fake and reports true when Env is set; a TestMain calls it
// first and returns when it does.
func Main() bool {
	switch os.Getenv(Env) {
	case "":
		return false
	case ModeDies:
		os.Exit(3)
	case ModeGolden:
		golden(os.Getenv(GoldenEnv))
	default:
		newFake().serve()
	}
	return true
}

// Log is what the fakes logging into dir were sent (Fake.Dir), a list per
// process in the order started: each line "method name", the name as it
// scripts the fake.
func Log(t *testing.T, dir string) [][]string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, "requests.log"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	var out [][]string
	at := map[string]int{}
	for _, line := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		id, rest, ok := strings.Cut(line, " ")
		if !ok {
			continue
		}
		i, seen := at[id]
		if !seen {
			i = len(out)
			at[id] = i
			out = append(out, nil)
		}
		out[i] = append(out[i], strings.TrimSpace(rest))
	}
	return out
}

// Fake is the running test binary set to start as the fake. Prepare gives
// a command the fake's variables, so nothing is set in the test's own
// environment and tests that start fakes may run in parallel.
type Fake struct {
	Exe string // the test binary
	Dir string // where its processes log their requests (Log) and keep their markers
	env []string
}

// Exe is the running test binary as the fake in mode, logging into a
// folder of the test's: every process started with the same Fake shares
// it, so a crash-once name crashes only the first of them.
func Exe(t *testing.T, mode string) Fake {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	return Fake{Exe: self, Dir: dir, env: []string{Env + "=" + mode, DirEnv + "=" + dir}}
}

// Golden is the fake in ModeGolden, answering from the transcript at path.
func Golden(t *testing.T, path string) Fake {
	t.Helper()
	f := Exe(t, ModeGolden)
	f.env = append(f.env, GoldenEnv+"="+path)
	return f
}

// Prepare gives cmd the fake's variables, over what it has.
func (f Fake) Prepare(cmd *exec.Cmd) {
	cmd.Env = append(cmd.Environ(), f.env...)
}

// After is a preparation that runs prev, when not nil, then the fake's:
// for a caller whose commands are prepared already.
func (f Fake) After(prev func(*exec.Cmd)) func(*exec.Cmd) {
	return func(cmd *exec.Cmd) {
		if prev != nil {
			prev(cmd)
		}
		f.Prepare(cmd)
	}
}

// serveLines reads requests a line at a time until stdin closes, as the
// real worker does, and hands each to answer.
func serveLines(answer func(c.Request, []byte)) {
	in := bufio.NewReaderSize(os.Stdin, 1<<20)
	for {
		line, err := in.ReadBytes('\n')
		if err != nil {
			return
		}
		var req c.Request
		if json.Unmarshal(line, &req) != nil {
			reply(0, nil, &c.WorkerError{Code: c.ErrBadRequest, Message: "not a request"})
			continue
		}
		answer(req, line)
	}
}

// reply writes one response line.
func reply(id int64, result any, werr *c.WorkerError) {
	resp := map[string]any{"id": id}
	if werr != nil {
		resp["error"] = werr
	} else {
		resp["result"] = result
	}
	b, err := json.Marshal(resp)
	if err != nil {
		b = fmt.Appendf(nil, `{"id":%d,"error":{"code":"internal","message":"fake: %s"}}`, id, err)
	}
	_, _ = os.Stdout.Write(append(b, '\n'))
}

// scripted is what a name asks of the fake: to crash, to hang, or nothing.
// A crash-once name crashes when its marker is not there yet.
func scripted(name string) (crash, hang bool) {
	name = filepath.Base(name) // a test's folder holds its name, which may hold a script word
	switch {
	case strings.Contains(name, CrashOnce):
		return !seenBefore(name), false
	case strings.Contains(name, CrashAgain):
		return seenBefore(name), false
	}
	return strings.Contains(name, Crash), strings.Contains(name, Hang) || strings.Contains(name, Busy)
}

// seenBefore reports whether a fake of this test saw the name before, and
// marks it seen.
func seenBefore(name string) bool {
	dir := os.Getenv(DirEnv)
	if dir == "" {
		return false
	}
	marker := dir + string(os.PathSeparator) + "seen-" + fmt.Sprintf("%x", hashOf(name))
	f, err := os.OpenFile(marker, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return true
	}
	_ = f.Close()
	return false
}
