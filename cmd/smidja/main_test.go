package main

import (
	"bufio"
	"bytes"
	"io"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"reflib/internal/contracts"
	"reflib/internal/instance"
)

const initialize = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"clientInfo":{"name":"claude-ai","version":"1"}}}` + "\n"

// fakeApp answers smidja's hello with answer, then echoes every line back
// with "echo:" in front; it records the hello.
func fakeApp(t *testing.T, answer instance.Answer) (reach, chan instance.Hello) {
	t.Helper()
	hellos := make(chan instance.Hello, 1)
	dial := func(string) (io.ReadWriteCloser, error) {
		smidja, app := net.Pipe()
		go func() {
			defer app.Close()
			r := bufio.NewReader(app)
			var h instance.Hello
			if instance.ReadLine(r, &h) != nil {
				return
			}
			hellos <- h
			if instance.WriteLine(app, answer) != nil || !answer.OK {
				return
			}
			for {
				line, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if _, err := io.WriteString(app, "echo:"+line); err != nil {
					return
				}
			}
		}()
		return smidja, nil
	}
	return reach{dataDir: func() (string, error) { return t.TempDir(), nil }, dial: dial, start: func() error { return nil }}, hellos
}

func TestMCPRelaysBothWaysAndNamesTheClient(t *testing.T) {
	t.Parallel()
	r, hellos := fakeApp(t, instance.Answer{OK: true})
	var out, errs bytes.Buffer
	code := run([]string{"mcp"}, strings.NewReader(initialize+"second\n"), &out, &errs, r)
	if code != exitOK {
		t.Fatalf("exit %d, stderr %q", code, errs.String())
	}
	if h := <-hellos; h.Mode != instance.ModeMCP || h.Client != "claude-ai" {
		t.Fatalf("hello %+v", h)
	}
	if want := "echo:" + initialize + "echo:second\n"; out.String() != want {
		t.Fatalf("relayed %q, want %q", out.String(), want)
	}
}

func TestMCPWhileOffExitsWithThree(t *testing.T) {
	t.Parallel()
	r, _ := fakeApp(t, instance.Answer{Code: instance.CodeOff})
	var out, errs bytes.Buffer
	if code := run([]string{"mcp"}, strings.NewReader(initialize), &out, &errs, r); code != exitOff {
		t.Fatalf("exit %d, want %d", code, exitOff)
	}
	if !strings.Contains(errs.String(), "Settings") || out.Len() != 0 {
		t.Fatalf("stderr %q, stdout %q", errs.String(), out.String())
	}
}

// The app's start and the polls run on the clock of a bubble\n(testing/synctest).
func TestMCPStartsTheAppAndWaits(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		r, _ := fakeApp(t, instance.Answer{OK: true})
		var running atomic.Bool
		dial := r.dial
		r.dial = func(name string) (io.ReadWriteCloser, error) {
			if !running.Load() {
				return nil, contracts.ErrNoListener
			}
			return dial(name)
		}
		r.start = func() error {
			go func() { time.Sleep(30 * time.Millisecond); running.Store(true) }()
			return nil
		}
		r.wait, r.poll = time.Second, 5*time.Millisecond
		var out, errs bytes.Buffer
		if code := run([]string{"mcp"}, strings.NewReader(initialize), &out, &errs, r); code != exitOK {
			t.Fatalf("exit %d, stderr %q", code, errs.String())
		}
	})
}

func TestMCPGivesUpWhenTheAppNeverAnswers(t *testing.T) {
	t.Parallel()
	r := reach{
		dataDir: func() (string, error) { return t.TempDir(), nil },
		dial:    func(string) (io.ReadWriteCloser, error) { return nil, contracts.ErrNoListener },
		start:   func() error { return nil },
		wait:    20 * time.Millisecond, poll: 5 * time.Millisecond,
	}
	var out, errs bytes.Buffer
	if code := run([]string{"mcp"}, strings.NewReader(initialize), &out, &errs, r); code != exitFailed {
		t.Fatalf("exit %d, want %d", code, exitFailed)
	}
}

func TestWrongUse(t *testing.T) {
	t.Parallel()
	var out, errs bytes.Buffer
	for _, args := range [][]string{nil, {"nope"}, {"mcp", "x"}, {"info"}, {"ls", "--bogus"}, {"tag", "add", "cat"}, {"similar", "a.png", "-n", "0"}} {
		if code := run(args, strings.NewReader(""), &out, &errs, reach{}); code != exitUsage {
			t.Fatalf("%v: exit %d", args, code)
		}
	}
}
