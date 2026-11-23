package worker

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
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

func fakeWorker() {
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
		switch req.Method {
		case c.MethodHello:
			fmt.Printf(`{"id":%d,"result":{"protocol":1,"version":"fake","formats":[],"ort_version":""}}`+"\n", req.ID)
		case c.MethodTag: // never answered, to test waiting
		default:
			fmt.Printf(`{"id":%d,"error":{"code":"unsupported","message":"not in the fake"}}`+"\n", req.ID)
		}
	}
}

func start(t *testing.T) *Client {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(fakeEnv, "1")
	cl, err := Start(self, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	return cl
}

func TestHelloErrorAndClose(t *testing.T) {
	cl := start(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	hello, err := cl.Hello(ctx, c.HelloParams{Protocol: c.ProtocolVersion})
	if err != nil || hello.Protocol != 1 || hello.Version != "fake" {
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
