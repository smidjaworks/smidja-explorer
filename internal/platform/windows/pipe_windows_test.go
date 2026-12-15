//go:build windows

package windows

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"
	"time"

	"reflib/internal/testkit"

	"reflib/internal/contracts"
)

// pipeName is a name no other test or copy of the app uses.
func pipeName(t *testing.T) string {
	return fmt.Sprintf("reflib-test-%d-%d", os.Getpid(), time.Now().UnixNano())
}

// A client reaches the server, both directions run at once, and the end of
// either side is the end of the other's reads.
func TestThePipeCarriesBothWaysAtOnce(t *testing.T) {
	name := pipeName(t)
	l, err := native{}.ListenLocal(name)
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	served := make(chan error, 1)
	go func() { served <- echoOnce(l) }()
	conn, err := native{}.DialLocal(name)
	if err != nil {
		t.Fatal(err)
	}
	lines := bufio.NewReader(conn)
	// A read waits while the write goes on: overlapped handles.
	got := make(chan string, 1)
	go func() {
		line, _ := lines.ReadString('\n')
		got <- line
	}()
	// The read must be pending before the write starts, or the test does
	// not prove the two overlap on one handle; nothing says a read is
	// pending, so the test gives it a moment.
	time.Sleep(20 * time.Millisecond)
	if _, err := io.WriteString(conn, "hello\n"); err != nil {
		t.Fatal(err)
	}
	select {
	case line := <-got:
		if line != "hello\n" {
			t.Errorf("echoed %q", line)
		}
	case <-time.After(testkit.Patience):
		t.Fatal("no echo")
	}
	_ = conn.Close()
	if err := <-served; err != nil {
		t.Errorf("the server: %v", err)
	}
}

// echoOnce takes one client and sends each line back until it leaves.
func echoOnce(l contracts.LocalListener) error {
	conn, err := l.Accept()
	if err != nil {
		return err
	}
	defer conn.Close()
	r := bufio.NewReader(conn)
	for {
		line, err := r.ReadString('\n')
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		if _, err := io.WriteString(conn, line); err != nil {
			return err
		}
	}
}

// Nothing served is ErrNoListener; a second server of the same name is
// refused; Close ends a waiting Accept.
func TestThePipeIsOneServerAndCloses(t *testing.T) {
	name := pipeName(t)
	if _, err := (native{}).DialLocal(name); !errors.Is(err, contracts.ErrNoListener) {
		t.Errorf("a pipe no one serves: %v", err)
	}
	l, err := native{}.ListenLocal(name)
	if err != nil {
		t.Fatal(err)
	}
	if other, err := (native{}).ListenLocal(name); err == nil {
		_ = other.Close()
		t.Error("a second server of the same name was let in")
	}
	accepted := make(chan error, 1)
	go func() {
		_, err := l.Accept()
		accepted <- err
	}()
	// Accept must be blocked in the pipe's wait before Close, or the test
	// proves only that Accept after Close fails, not that Close ends a
	// waiting Accept; nothing says Accept is waiting, so it gets a moment.
	time.Sleep(20 * time.Millisecond)
	_ = l.Close()
	select {
	case err := <-accepted:
		if !errors.Is(err, contracts.ErrListenerClosed) {
			t.Errorf("Accept after Close: %v", err)
		}
	case <-time.After(testkit.Patience):
		t.Fatal("Close did not end Accept")
	}
	if _, err := l.Accept(); !errors.Is(err, contracts.ErrListenerClosed) {
		t.Errorf("a second Accept after Close: %v", err)
	}
}
