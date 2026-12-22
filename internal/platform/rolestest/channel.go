package rolestest

import (
	"errors"
	"fmt"
	"io"
	"os"
	"sync/atomic"
	"testing"
	"time"

	c "reflib/internal/contracts"
	"reflib/internal/suite"
)

// RunLocalChannel runs the tests every LocalChannel passes, each on a
// channel named for the test alone.
func RunLocalChannel(t *testing.T, l c.LocalChannel) {
	run(t, l, suite.Tests[c.LocalChannel]{
		"DialReachesTheListener":    testDialReachesTheListener,
		"AClientGoneBeforeAccept":   testAClientGoneBeforeAccept,
		"DialFindsNoneWhereNoneIs":  testDialFindsNoneWhereNoneIs,
		"AcceptAfterCloseIsAnError": testAcceptAfterCloseIsAnError,
	})
}

// channels counts the names channelName gave.
var channels atomic.Int64

// channelName is a name no other test or program uses.
func channelName() string {
	return fmt.Sprintf("rolestest-%d-%d-%d", os.Getpid(), time.Now().UnixNano(), channels.Add(1))
}

func testDialReachesTheListener(t *testing.T, l c.LocalChannel) {
	name := channelName()
	listener, err := l.ListenLocal(name)
	if !supported(t, err) || err != nil {
		t.Fatalf("ListenLocal: %v", err)
	}
	defer func() { _ = listener.Close() }()
	got := make(chan string, 1)
	go func() { got <- acceptOne(listener) }()
	conn, err := l.DialLocal(name)
	if err != nil {
		t.Fatalf("DialLocal: %v", err)
	}
	_, err = io.WriteString(conn, "hello")
	_ = conn.Close()
	if err != nil {
		t.Fatal(err)
	}
	if text := <-got; text != "hello" {
		t.Errorf("the listener read %q", text)
	}
}

// A client that wrote and left before anyone accepted is still a client: its
// words are read, not an error that would end who serves the channel.
func testAClientGoneBeforeAccept(t *testing.T, l c.LocalChannel) {
	name := channelName()
	listener, err := l.ListenLocal(name)
	if !supported(t, err) || err != nil {
		t.Fatalf("ListenLocal: %v", err)
	}
	defer func() { _ = listener.Close() }()
	conn, err := l.DialLocal(name)
	if err != nil {
		t.Fatalf("DialLocal: %v", err)
	}
	_, err = io.WriteString(conn, "hello")
	_ = conn.Close()
	if err != nil {
		t.Fatal(err)
	}
	if text := acceptOne(listener); text != "hello" {
		t.Errorf("the listener read %q", text)
	}
}

// acceptOne takes one connection and reads it to its end.
func acceptOne(listener c.LocalListener) string {
	conn, err := listener.Accept()
	if err != nil {
		return err.Error()
	}
	defer func() { _ = conn.Close() }()
	b, _ := io.ReadAll(conn)
	return string(b)
}

func testDialFindsNoneWhereNoneIs(t *testing.T, l c.LocalChannel) {
	if _, err := l.DialLocal(channelName()); !supported(t, err) || !errors.Is(err, c.ErrNoListener) {
		t.Errorf("DialLocal where nothing listens: %v", err)
	}
}

func testAcceptAfterCloseIsAnError(t *testing.T, l c.LocalChannel) {
	listener, err := l.ListenLocal(channelName())
	if !supported(t, err) || err != nil {
		t.Fatalf("ListenLocal: %v", err)
	}
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := listener.Accept(); !errors.Is(err, c.ErrListenerClosed) {
		t.Errorf("Accept after Close: %v", err)
	}
}
