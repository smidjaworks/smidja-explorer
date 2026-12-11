package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync/atomic"
	"time"

	"reflib/internal/instance"
)

// firstMax is the longest first line smidja reads before the session: the
// client's initialize, which names it.
const firstMax = 1 << 20

// relayMCP reads the client's first line to learn its name, asks the app
// for an MCP session, and relays the lines both ways until either side
// ends.
func relayMCP(in io.Reader, out, errs io.Writer, r reach) int {
	stdin := bufio.NewReaderSize(in, 64<<10)
	first, err := readFirst(stdin)
	if err != nil {
		_, _ = fmt.Fprintf(errs, "smidja: reading the client's first message: %v\n", err)
		return exitFailed
	}
	conn, err := r.connect()
	if err != nil {
		_, _ = fmt.Fprintf(errs, "smidja: %v\n", err)
		return exitFailed
	}
	defer conn.Close()
	app := bufio.NewReader(conn)
	if code := hello(conn, app, clientOf(first), errs); code != exitOK {
		return code
	}
	if _, err := conn.Write(first); err != nil {
		_, _ = fmt.Fprintf(errs, "smidja: %v\n", err)
		return exitFailed
	}
	relay(stdin, out, conn, app)
	return exitOK
}

// readFirst is the client's first line, with its line end.
func readFirst(r *bufio.Reader) ([]byte, error) {
	var line []byte
	for {
		part, err := r.ReadSlice('\n')
		line = append(line, part...)
		switch {
		case err == nil:
			return line, nil
		case !errors.Is(err, bufio.ErrBufferFull):
			return nil, err
		case len(line) > firstMax:
			return nil, fmt.Errorf("longer than %d bytes", firstMax)
		}
	}
}

// clientOf is the client's name as its initialize gives it: the title,
// else the name; "" when the line says neither.
func clientOf(line []byte) string {
	var m struct {
		Params struct {
			ClientInfo struct {
				Name  string `json:"name"`
				Title string `json:"title"`
			} `json:"clientInfo"`
		} `json:"params"`
	}
	if json.Unmarshal(line, &m) != nil {
		return ""
	}
	if m.Params.ClientInfo.Title != "" {
		return m.Params.ClientInfo.Title
	}
	return m.Params.ClientInfo.Name
}

// hello asks the app for an MCP session; while assistants are off it says
// so on standard error and gives exitOff.
func hello(w io.Writer, r *bufio.Reader, client string, errs io.Writer) int {
	if err := instance.WriteLine(w, instance.Hello{Mode: instance.ModeMCP, Client: client}); err != nil {
		_, _ = fmt.Fprintf(errs, "smidja: %v\n", err)
		return exitFailed
	}
	var a instance.Answer
	if err := instance.ReadLine(r, &a); err != nil {
		_, _ = fmt.Fprintf(errs, "smidja: smidja explorer did not answer: %v\n", err)
		return exitFailed
	}
	switch {
	case a.OK:
		return exitOK
	case a.Code == instance.CodeOff:
		_, _ = fmt.Fprintln(errs, "smidja: assistants are off in smidja explorer. Turn them on in Settings › Assistants (MCP).")
		return exitOff
	}
	_, _ = fmt.Fprintf(errs, "smidja: smidja explorer refused the session: %s\n", a.Code)
	return exitFailed
}

// drain is how long the app may stay silent, once the client has closed
// its side, before smidja ends the session: the answers to the client's last
// requests are still copied.
const drain = 2 * time.Second

// relay copies the client's lines to the app and the app's to the client
// until either side ends; the app's end ends smidja. When the client ends
// first, the connection is closed once the app has been silent for drain.
func relay(stdin io.Reader, stdout io.Writer, conn io.WriteCloser, app io.Reader) {
	out := &stamped{w: stdout}
	out.last.Store(time.Now().UnixNano())
	go func() {
		_, _ = io.Copy(conn, stdin)
		out.last.Store(time.Now().UnixNano())
		for time.Since(time.Unix(0, out.last.Load())) < drain {
			time.Sleep(drain / 10)
		}
		_ = conn.Close() // the client left and the app has answered: the session ends
	}()
	_, _ = io.Copy(out, app)
}

// stamped is a writer that notes when it was last written to.
type stamped struct {
	w    io.Writer
	last atomic.Int64 // Unix nanoseconds
}

func (s *stamped) Write(p []byte) (int, error) {
	s.last.Store(time.Now().UnixNano())
	return s.w.Write(p)
}
