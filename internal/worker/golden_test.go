package worker

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// The golden transcripts (docs/design/protocol/golden) marked "replay" are
// sent line by line to the built worker, which has no runtime and no models.
// The rules for comparing are in the golden folder's README: each response
// must carry the transcript's id, and its error code where the transcript
// shows an error, or a result where it shows one. Messages and result values
// are not compared.

var goldenDir = filepath.Join("..", "..", "docs", "design", "protocol", "golden")

// goldenManifest is the part of golden/manifest.json the runner reads.
type goldenManifest struct {
	Transcripts []goldenTranscript `json:"transcripts"`
}

type goldenTranscript struct {
	File      string `json:"file"`
	Mode      string `json:"mode"`
	SendHello *bool  `json:"send_hello"`
}

// goldenReply is a response line as the runner compares it.
type goldenReply struct {
	ID     *int64          `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Code string `json:"code"`
	} `json:"error"`
}

// rawWorker is a worker process spoken to a line at a time, without the
// client, so that lines which are not requests can be sent.
type rawWorker struct {
	in  io.WriteCloser
	out *bufio.Reader
}

func TestGoldenTranscriptsReplay(t *testing.T) {
	t.Parallel()
	exe := builtWorker(t)
	var m goldenManifest
	if err := json.Unmarshal(readGolden(t, "manifest.json"), &m); err != nil {
		t.Fatal(err)
	}
	replayed := 0
	for _, tr := range m.Transcripts {
		if tr.Mode != "replay" {
			continue
		}
		replayed++
		t.Run(strings.TrimSuffix(tr.File, ".jsonl"), func(t *testing.T) {
			replayTranscript(t, exe, tr)
		})
	}
	if replayed == 0 {
		t.Fatal("the manifest lists no replay transcript")
	}
}

// replayTranscript starts a worker of its own, says hello unless the
// manifest says not to, and checks every pair of lines.
func replayTranscript(t *testing.T, exe string, tr goldenTranscript) {
	lines := goldenLines(t, tr.File)
	w := startRaw(t, exe)
	if tr.SendHello == nil || *tr.SendHello {
		hello := w.exchange(t, fmt.Sprintf(`{"id":1000000,"method":"hello","params":{"protocol":%d}}`, c.ProtocolVersion))
		if hello.Error != nil {
			t.Fatalf("hello failed: %s", hello.Error.Code)
		}
	}
	for n := 0; n+1 < len(lines); n += 2 {
		var want goldenReply
		if err := json.Unmarshal([]byte(lines[n+1]), &want); err != nil {
			t.Fatalf("line %d: %v", n+2, err)
		}
		got := w.exchange(t, lines[n])
		if problem := compareReply(want, got); problem != "" {
			t.Errorf("%s:%d: %s\n  sent: %s", tr.File, n+1, problem, lines[n])
		}
	}
}

// compareReply says what differs between the transcript's response and the
// worker's, or "" when they agree.
func compareReply(want, got goldenReply) string {
	switch {
	case got.ID == nil:
		return "the response has no id"
	case *got.ID != *want.ID:
		return "id " + strconv.FormatInt(*got.ID, 10) + ", want " + strconv.FormatInt(*want.ID, 10)
	case want.Error != nil && got.Error == nil:
		return "a result, want error " + want.Error.Code
	case want.Error != nil && got.Error.Code != want.Error.Code:
		return "error " + got.Error.Code + ", want " + want.Error.Code
	case want.Error == nil && got.Error != nil:
		return "error " + got.Error.Code + ", want a result"
	case want.Error == nil && got.Result == nil:
		return "neither a result nor an error"
	}
	return ""
}

// builtWorker is the path of the built smidja-worker.exe; the test is skipped
// when it has not been built (`wails3 task test` builds it first).
func builtWorker(t *testing.T) string {
	t.Helper()
	exe, err := filepath.Abs(filepath.Join("..", "..", "bin", ExeName))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(exe); err != nil {
		t.Skip("the worker is not built: ", exe)
	}
	return exe
}

func readGolden(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(goldenDir, name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// goldenLines splits a transcript into its lines. The files end with a line
// feed and hold pairs, so the count must be even.
func goldenLines(t *testing.T, name string) []string {
	t.Helper()
	text := readGolden(t, name)
	if bytes.ContainsRune(text, '\r') || !bytes.HasSuffix(text, []byte("\n")) {
		t.Fatalf("%s: line endings must be LF, with one after the last line", name)
	}
	lines := strings.Split(strings.TrimSuffix(string(text), "\n"), "\n")
	if len(lines)%2 != 0 {
		t.Fatalf("%s: %d lines, want request and response pairs", name, len(lines))
	}
	return lines
}

// startRaw starts the worker with its stdin and stdout as plain pipes. It is
// stopped by closing its stdin when the test ends.
func startRaw(t *testing.T, exe string) *rawWorker {
	t.Helper()
	cmd := exec.Command(exe, "--log=error")
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { stopRaw(cmd, in) })
	return &rawWorker{in: in, out: bufio.NewReader(out)}
}

// stopRaw closes the worker's input, and kills it if it does not exit.
func stopRaw(cmd *exec.Cmd, in io.Closer) {
	_ = in.Close()
	done := make(chan struct{})
	go func() { _ = cmd.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		_ = cmd.Process.Kill()
		<-done
	}
}

// exchange writes one line and reads the response to it. Requests go one at
// a time, so the next line out is that response.
func (w *rawWorker) exchange(t *testing.T, line string) goldenReply {
	t.Helper()
	if _, err := io.WriteString(w.in, line+"\n"); err != nil {
		t.Fatalf("writing %q: %v", line, err)
	}
	reply := make(chan []byte, 1)
	go func() {
		b, _ := w.out.ReadBytes('\n')
		reply <- b
	}()
	var b []byte
	select {
	case b = <-reply:
	case <-time.After(30 * time.Second):
		t.Fatalf("no response to %q in 30 seconds", line)
	}
	var got goldenReply
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("response to %q is not JSON: %q", line, b)
	}
	return got
}
