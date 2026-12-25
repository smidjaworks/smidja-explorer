package worker

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/metrics"
	"reflib/internal/testkit"
	"reflib/internal/worker/workertest"
)

// The test binary doubles as the scripted fake worker (workertest): started
// with its variable set, it speaks enough of the protocol and never runs the
// tests.
func TestMain(m *testing.M) {
	if workertest.Main() {
		return
	}
	os.Exit(m.Run())
}

// The fake's scripts: a thumbnail of fakeCrash ends it as a crash would, and
// one of fakeHang is never answered; in fakeDies mode it exits at once.
const (
	fakeDies  = workertest.ModeDies
	fakeCrash = workertest.Crash
	fakeHang  = workertest.Hang
	scripted  = workertest.ModeScripted
)

// fake returns this test program, started as the fake worker in mode.
func fake(t *testing.T, mode string) workertest.Fake {
	t.Helper()
	return workertest.Exe(t, mode)
}

// hangingTag is a model request the fake never answers.
var hangingTag = c.TagParams{Model: "m", Input: c.InputParams{Kind: c.InputImage, Path: fakeHang}}

func start(t *testing.T) *Client {
	t.Helper()
	prepared := false
	f := fake(t, scripted)
	cl, err := Start(f.Exe, io.Discard, f.After(func(*exec.Cmd) { prepared = true }))
	if err != nil {
		t.Fatal(err)
	}
	if !prepared {
		t.Error("the command was started without being prepared")
	}
	return cl
}

func TestHelloErrorAndClose(t *testing.T) {
	t.Parallel()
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
	if _, err := cl.Tag(short, hangingTag); !errors.Is(err, context.DeadlineExceeded) {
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
	t.Parallel()
	cl := start(t)
	got := make(chan error, 1)
	go func() {
		_, err := cl.Tag(context.Background(), hangingTag)
		got <- err
	}()
	waitFor(t, func() bool { return cl.inFlight() == 1 })
	_ = cl.cmd.Process.Kill()
	select {
	case err := <-got:
		if !errors.Is(err, ErrStopped) {
			t.Errorf("got %v, want ErrStopped", err)
		}
	case <-time.After(testkit.Patience):
		t.Fatal("the request was still waiting after the worker died")
	}
}

func TestARequestPastItsDeadlineKillsTheWorker(t *testing.T) {
	t.Parallel()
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
	case <-time.After(testkit.Patience):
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

func TestCloseWithinKillsAWorkerThatDoesNotEnd(t *testing.T) {
	t.Parallel()
	cl := start(t)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, err := cl.Thumbnail(ctx, c.ThumbnailParams{Path: workertest.Busy}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("got %v, want the caller's deadline", err)
	}
	began := time.Now()
	if err := cl.CloseWithin(0); err == nil {
		t.Error("a worker that went on was not reported killed")
	}
	if took := time.Since(began); took > 3*time.Second {
		t.Errorf("CloseWithin(0) took %s", took)
	}
}

// hangingText is text the fake never answers: its IDs spell the script word.
func hangingText() c.InputParams {
	ids := make([]int32, 0, len(fakeHang))
	for _, r := range fakeHang {
		ids = append(ids, r)
	}
	return c.InputParams{Kind: c.InputTokens, IDs: ids}
}

func TestTextHasTheTimeOfALoadForOpeningTheTextHalf(t *testing.T) {
	t.Parallel()
	cl := start(t)
	cl.deadlines[c.MethodEmbed] = 100 * time.Millisecond
	cl.deadlines[c.MethodLoadModel] = 800 * time.Millisecond
	began := time.Now()
	_, err := cl.Embed(context.Background(), c.EmbedParams{Model: "m", Input: hangingText()})
	if !errors.Is(err, ErrHung) {
		t.Fatalf("got %v, want ErrHung once a load's time has passed", err)
	}
	if took := time.Since(began); took < 700*time.Millisecond {
		t.Errorf("the worker was killed after %v, inside a load's time: a slow open of the text half was taken for a hang", took)
	}

	cl = start(t)
	cl.deadlines[c.MethodEmbed] = 100 * time.Millisecond
	cl.deadlines[c.MethodLoadModel] = time.Minute
	_, err = cl.Embed(context.Background(), c.EmbedParams{Model: "m", Input: hangingTag.Input})
	if !errors.Is(err, ErrHung) {
		t.Errorf("an image: got %v, want ErrHung at the embed's own deadline", err)
	}
}

// opening starts a client whose embeds have 100 ms and whose loads have
// load, with a text of model m under way that is never answered, as one
// whose open of the text half goes on. The function ends that open: the
// text is answered.
func opening(t *testing.T, load time.Duration) (*Client, func()) {
	t.Helper()
	cl := start(t)
	t.Cleanup(func() { _ = cl.CloseWithin(0) })
	for _, method := range []string{c.MethodEmbed, c.MethodTag, c.MethodUnloadModel} {
		cl.deadlines[method] = 100 * time.Millisecond
	}
	cl.deadlines[c.MethodLoadModel] = load
	go func() { _, _ = cl.Embed(context.Background(), c.EmbedParams{Model: "m", Input: hangingText()}) }()
	waitFor(t, func() bool { return cl.inFlight() == 1 })
	return cl, func() {
		cl.mu.Lock()
		defer cl.mu.Unlock()
		for id, f := range cl.pending {
			if f.opens {
				f.timer.Stop()
				delete(cl.pending, id)
				f.free()
				cl.openEnded(f)
			}
		}
	}
}

// An image that waits behind the opening of its model's text half is not
// taken for a hang while the open has time left, and has its own time once
// the open ended.
func TestAnImageBehindAnOpenOfTheTextHalfIsNoHang(t *testing.T) {
	t.Parallel()
	cl, opened := opening(t, time.Minute)
	image := make(chan error, 1)
	go func() {
		_, err := cl.Embed(context.Background(), c.EmbedParams{Model: "m", Input: hangingTag.Input})
		image <- err
	}()
	select {
	case err := <-image:
		t.Fatalf("the image ended inside the open's time: %v", err)
	case <-time.After(500 * time.Millisecond):
	}
	began := time.Now()
	opened()
	if err := <-image; !errors.Is(err, ErrHung) {
		t.Errorf("an image never answered after the open: %v, want ErrHung", err)
	}
	if took := time.Since(began); took < 90*time.Millisecond {
		t.Errorf("the image had %v after the open, want its own time", took)
	}
}

// A worker that hangs in the open is killed at the open's own deadline, for
// the text and not for the image behind it.
func TestAHangInAnOpenEndsAtTheOpensDeadline(t *testing.T) {
	t.Parallel()
	cl, _ := opening(t, 600*time.Millisecond)
	_, err := cl.Embed(context.Background(), c.EmbedParams{Model: "m", Input: hangingTag.Input})
	if !errors.Is(err, ErrStopped) || errors.Is(err, ErrHung) || !cl.Hung() {
		t.Errorf("the image: %v, want ErrStopped, the worker killed for the text", err)
	}
}

// Only what waits for the open is held back: another model's request keeps
// its own deadline, and unload_model waits as the model's images do.
func TestOnlyTheModelsOwnRequestsWaitForAnOpen(t *testing.T) {
	t.Parallel()
	cl, _ := opening(t, time.Minute)
	if _, err := cl.Tag(context.Background(), c.TagParams{Model: "other", Input: hangingTag.Input}); !errors.Is(err, ErrHung) {
		t.Errorf("another model's request: %v, want ErrHung at its own deadline", err)
	}
	text := flight{method: c.MethodEmbed, model: "m", opens: true}
	for name, tc := range map[string]struct {
		f    flight
		want bool
	}{
		"an image":        {flight{method: c.MethodEmbed, model: "m"}, true},
		"unload_model":    {flight{method: c.MethodUnloadModel, model: "m"}, true},
		"another unload":  {flight{method: c.MethodUnloadModel, model: "n"}, false},
		"a second text":   {flight{method: c.MethodEmbed, model: "m", opens: true}, false},
		"a thumbnail":     {flight{method: c.MethodThumbnail}, false},
		"load_runtime":    {flight{method: c.MethodLoadRuntime}, false},
		"another's image": {flight{method: c.MethodTag, model: "n"}, false},
	} {
		if got := waitsBehind(tc.f, text); got != tc.want {
			t.Errorf("%s waits behind the open: %v, want %v", name, got, tc.want)
		}
	}
	// An unload is no work of the model's that an exit counts against.
	lost := lostOf(map[int64]flight{1: {method: c.MethodUnloadModel, model: "m"}})
	if len(lost.Models) != 0 {
		t.Errorf("an exit during an unload counts against %q", lost.Models)
	}
}

// However many texts follow each other, a request is given one load's time
// more and no longer.
func TestASteadyRunOfTextHidesNoHang(t *testing.T) {
	t.Parallel()
	cl := &Client{deadlines: map[string]time.Duration{c.MethodLoadModel: 5 * time.Minute}, pending: map[int64]flight{}}
	sent := time.Now()
	f := flight{method: c.MethodEmbed, model: "m", limit: time.Minute, sent: sent, freed: sent.Add(time.Hour)}
	cl.pending[1] = f
	cl.pending[2] = flight{method: c.MethodEmbed, model: "m", opens: true, limit: 5 * time.Minute, sent: sent.Add(time.Hour)}
	if got := cl.due(f).Sub(sent); got != 6*time.Minute {
		t.Errorf("due %v after it was sent, want 6m", got)
	}
}

func TestThumbnailsAndModelRequestsHaveTheirOwnLimits(t *testing.T) {
	t.Parallel()
	cl := start(t)
	defer func() { _ = cl.Close() }()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	hanging := c.ThumbnailParams{Path: fakeHang}
	for range MaxInFlight {
		go func() { _, _ = cl.Thumbnail(ctx, hanging) }()
	}
	for range MaxModelInFlight {
		go func() { _, _ = cl.Tag(ctx, hangingTag) }()
	}
	waitFor(t, func() bool { return cl.inFlight() == MaxInFlight+MaxModelInFlight })
	short, cancelShort := context.WithTimeout(ctx, 100*time.Millisecond)
	defer cancelShort()
	if _, err := cl.Thumbnail(short, hanging); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("a thumbnail over the cap: got %v, want it to wait", err)
	}
	if _, err := cl.Embed(short, c.EmbedParams{Model: "m", Input: hangingTag.Input}); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("a model request over the cap: got %v, want it to wait", err)
	}
	// Control methods take no slot: hello is answered beside them all.
	if _, err := cl.Hello(ctx, c.HelloParams{Protocol: c.ProtocolVersion}); err != nil {
		t.Errorf("a control method waited for a slot: %v", err)
	}
	if n := cl.inFlight(); n != MaxInFlight+MaxModelInFlight {
		t.Errorf("%d requests with the worker, want %d", n, MaxInFlight+MaxModelInFlight)
	}
}

func (cl *Client) inFlight() int {
	cl.mu.Lock()
	defer cl.mu.Unlock()
	return len(cl.pending)
}

// waitFor fails unless ok says true within ten seconds: the fake worker is
// a process of its own.
func waitFor(t *testing.T, ok func() bool) {
	t.Helper()
	testkit.Eventually(t, "the condition", ok)
}

func TestStderrIsLoggedALineAtATimeWithTheProcessID(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	s := newNamedLog(&out, workerName)
	s.pid = 42
	for _, part := range []string{"info started\r\nwarn ha", "lf a line\n", "\n", "error no newline"} {
		if _, err := s.Write([]byte(part)); err != nil {
			t.Fatal(err)
		}
	}
	s.flush()
	lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
	want := []string{`level=INFO msg=started area=worker program=worker pid=42`, `level=WARN msg="half a line" area=worker program=worker pid=42`, `level=ERROR msg="no newline" area=worker program=worker pid=42`}
	if len(lines) != len(want) {
		t.Fatalf("logged %q", out.String())
	}
	for i, line := range lines {
		if !strings.Contains(line, want[i]) {
			t.Errorf("line %d: %q, want it to hold %q", i, line, want[i])
		}
	}
}

// Every reply is counted under its method (ADR 0075), an error's too; a
// request with no reply is not. Serial: the counts are the process's, and
// the parallel tests' calls would move them.
func TestCallsAreCountedByMethod(t *testing.T) {
	cl := start(t)
	defer func() { _ = cl.Close() }()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	before := [3]int64{countOf(c.MethodHello), countOf(c.MethodThumbnail), countOf(c.MethodTag)}
	if _, err := cl.Hello(ctx, c.HelloParams{Protocol: c.ProtocolVersion}); err != nil {
		t.Fatal(err)
	}
	_, _ = cl.Thumbnail(ctx, c.ThumbnailParams{Path: "x"})
	short, cancelShort := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancelShort()
	_, _ = cl.Tag(short, hangingTag)
	after := [3]int64{countOf(c.MethodHello), countOf(c.MethodThumbnail), countOf(c.MethodTag)}
	if after != [3]int64{before[0] + 1, before[1] + 1, before[2]} {
		t.Errorf("counted before %v, after %v", before, after)
	}
}

// countOf is how many calls of a method the metrics counted.
func countOf(method string) int64 {
	for _, tv := range metrics.Default.View(time.Now()).Timings {
		if tv.Name == metrics.WorkerCall && tv.Label == method {
			return tv.Count
		}
	}
	return 0
}
