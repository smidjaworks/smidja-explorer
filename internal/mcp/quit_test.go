package mcp

import (
	"bufio"
	"context"
	"net"
	"os"
	"testing"

	"reflib/internal/instance"
)

// ask sends one hello and reads the answer, the way the installer's
// helper does.
func ask(t *testing.T, srv *Server, mode string) instance.Answer {
	t.Helper()
	client, server := net.Pipe()
	defer client.Close()
	go srv.handle(context.Background(), server)
	if err := instance.WriteLine(client, instance.Hello{Mode: mode}); err != nil {
		t.Fatal(err)
	}
	var ans instance.Answer
	if err := instance.ReadLine(bufio.NewReader(client), &ans); err != nil {
		t.Fatal(err)
	}
	return ans
}

// The installer's helper asks the app to quit: the app answers with its
// process and quits, whatever the assistants' access.
func TestQuitAnswersAndQuits(t *testing.T) {
	srv, _, _ := newTestServer(AccessOff)
	quit := make(chan struct{}, 1)
	srv.Quit = func() { quit <- struct{}{} }
	ans := ask(t, srv, instance.ModeQuit)
	if !ans.OK || ans.PID != os.Getpid() {
		t.Fatalf("the answer = %+v, want OK with this process", ans)
	}
	<-quit
}

// Without Quit the mode is refused and nothing quits.
func TestQuitRefusedWithoutQuit(t *testing.T) {
	srv, _, _ := newTestServer(AccessRead)
	if ans := ask(t, srv, instance.ModeQuit); ans.OK || ans.Code != CodeInvalid {
		t.Fatalf("the answer = %+v, want %s", ans, CodeInvalid)
	}
}
