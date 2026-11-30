package worker

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	c "reflib/internal/contracts"
)

// The test binary doubles as a stand-in worker: started with this variable
// set, it speaks just enough of the protocol and never runs the tests.
const fakeEnv = "REFLIB_TEST_FAKE_WORKER"

func TestMain(m *testing.M) {
	if os.Getenv(fakeEnv) != "" {
		fakeWorker()
		return
	}
	os.Exit(m.Run())
}

// The fake's modes: it exits at once with fakeDies; a thumbnail of
// fakeCrash ends it as a crash would, and one of fakeHang is never answered.
const (
	fakeDies  = "dies"
	fakeCrash = "crash"
	fakeHang  = "hang"
)

func fakeWorker() {
	if os.Getenv(fakeEnv) == fakeDies {
		os.Exit(3)
	}
	in := bufio.NewReader(os.Stdin)
	for {
		line, err := in.ReadBytes('\n')
		if err != nil {
			return // stdin closed: exit, as the real worker does
		}
		var req c.Request
		if json.Unmarshal(line, &req) != nil {
			continue
		}
		var thumb c.ThumbnailParams
		_ = json.Unmarshal(req.Params, &thumb)
		switch {
		case req.Method == c.MethodThumbnail && thumb.Path == fakeCrash:
			os.Exit(3)
		case req.Method == c.MethodThumbnail && thumb.Path == fakeHang:
		case req.Method == c.MethodHello:
			fmt.Printf(`{"id":%d,"result":{"protocol":%d,"version":"fake","formats":["jpeg"],"ort_version":""}}`+"\n", req.ID, c.ProtocolVersion)
		case req.Method == c.MethodTag: // never answered, to test waiting
		default:
			fmt.Printf(`{"id":%d,"error":{"code":"unsupported","message":"not in the fake"}}`+"\n", req.ID)
		}
	}
}

// fake returns this test program, started as the fake worker in mode.
func fake(t *testing.T, mode string) string {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(fakeEnv, mode)
	return self
}

func start(t *testing.T) *Client {
	t.Helper()
	prepared := false
	cl, err := Start(fake(t, "1"), io.Discard, func(*exec.Cmd) { prepared = true })
	if err != nil {
		t.Fatal(err)
	}
	if !prepared {
		t.Error("the command was started without being prepared")
	}
	return cl
}

func TestHelloErrorAndClose(t *testing.T) {
	cl := start(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	hello, err := cl.Hello(ctx, c.HelloParams{Protocol: c.ProtocolVersion})
	if err != nil || hello.Protocol != c.ProtocolVersion || hello.Version != "fake" {
		t.Fatalf("hello: %+v, %v", hello, err)
	}

	_, err = cl.Thumbnail(ctx, c.ThumbnailParams{Path: "x"})
	var werr *c.WorkerError
	if !errors.As(err, &werr) || werr.Code != c.ErrUnsupported {
		t.Errorf("thumbnail: got %v, want an unsupported error", err)
	}

	short, cancelShort := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancelShort()
	if _, err := cl.Tag(short, c.TagParams{}); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("a request with no reply: got %v, want a deadline error", err)
	}

	if err := cl.Close(); err != nil {
		t.Errorf("close: %v", err)
	}
	if _, err := cl.Hello(ctx, c.HelloParams{}); !errors.Is(err, ErrStopped) {
		t.Errorf("after close: got %v, want ErrStopped", err)
	}
}

func TestWaitingRequestEndsWhenTheWorkerDies(t *testing.T) {
	cl := start(t)
	got := make(chan error, 1)
	go func() {
		_, err := cl.Tag(context.Background(), c.TagParams{})
		got <- err
	}()
	time.Sleep(100 * time.Millisecond)
	_ = cl.cmd.Process.Kill()
	select {
	case err := <-got:
		if !errors.Is(err, ErrStopped) {
			t.Errorf("got %v, want ErrStopped", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the request was still waiting after the worker died")
	}
}

func TestARequestPastItsDeadlineKillsTheWorker(t *testing.T) {
	cl := start(t)
	cl.deadlines[c.MethodThumbnail] = 200 * time.Millisecond
	// The caller stops waiting first; the deadline holds all the same.
	short, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := cl.Thumbnail(short, c.ThumbnailParams{Path: fakeHang}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want the caller's deadline", err)
	}
	select {
	case <-cl.Done():
	case <-time.After(10 * time.Second):
		t.Fatal("the worker was not killed for a request past its deadline")
	}

	cl = start(t)
	cl.deadlines[c.MethodThumbnail] = 200 * time.Millisecond
	_, err := cl.Thumbnail(context.Background(), c.ThumbnailParams{Path: fakeHang})
	if !errors.Is(err, ErrHung) || !errors.Is(err, ErrStopped) {
		t.Errorf("the request it hung on: got %v, want ErrHung", err)
	}
	if !cl.Hung() {
		t.Error("the client does not say it was killed for a hang")
	}
}

func TestAtMostMaxInFlightRequestsAreWithTheWorker(t *testing.T) {
	cl := start(t)
	defer func() { _ = cl.Close() }()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for range MaxInFlight {
		go func() { _, _ = cl.Tag(ctx, c.TagParams{}) }()
	}
	waitFor(t, func() bool { return cl.inFlight() == MaxInFlight })
	short, cancelShort := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancelShort()
	if _, err := cl.Hello(short, c.HelloParams{Protocol: c.ProtocolVersion}); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("a request over the cap: got %v, want it to wait", err)
	}
	if n := cl.inFlight(); n != MaxInFlight {
		t.Errorf("%d requests with the worker, want %d", n, MaxInFlight)
	}
}

func (cl *Client) inFlight() int {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	return len(cl.pending)
}

func waitFor(t *testing.T, ok func() bool) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); !ok(); {
		if time.Now().After(deadline) {
			t.Fatal("timed out")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestStderrIsLoggedALineAtATimeWithTheProcessID(t *testing.T) {
	var out bytes.Buffer
	s := newStderrLog(&out)
	s.pid = 42
	for _, part := range []string{"info started\r\nwarn ha", "lf a line\n", "\n", "error no newline"} {
		if _, err := s.Write([]byte(part)); err != nil {
			t.Fatal(err)
		}
	}
	s.flush()
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	want := []string{"worker 42: info started", "worker 42: warn half a line", "worker 42: error no newline"}
	if len(lines) != len(want) {
		t.Fatalf("logged %q", out.String())
	}
	for i, line := range lines {
		if !strings.HasSuffix(line, want[i]) {
			t.Errorf("line %d: %q, want it to end %q", i, line, want[i])
		}
	}
}
