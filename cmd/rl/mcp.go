package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"reflib/internal/instance"
)

// firstMax is the longest first line rl reads before the session: the
// client's initialize, which names it.
const firstMax = 1 << 20

// relayMCP reads the client's first line to learn its name, asks the app
// for an MCP session, and relays the lines both ways until either side
// ends.
func relayMCP(in io.Reader, out, errs io.Writer, r reach) int {
	stdin := bufio.NewReaderSize(in, 64<<10)
	first, err := readFirst(stdin)
	if err != nil {
		_, _ = fmt.Fprintf(errs, "rl: reading the client's first message: %v\n", err)
		return exitFailed
	}
	conn, err := r.connect()
	if err != nil {
		_, _ = fmt.Fprintf(errs, "rl: %v\n", err)
		return exitFailed
	}
	defer conn.Close()
	app := bufio.NewReader(conn)
	if code := hello(conn, app, clientOf(first), errs); code != exitOK {
		return code
	}
	if _, err := conn.Write(first); err != nil {
		_, _ = fmt.Fprintf(errs, "rl: %v\n", err)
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
		_, _ = fmt.Fprintf(errs, "rl: %v\n", err)
		return exitFailed
	}
	var a instance.Answer
	if err := instance.ReadLine(r, &a); err != nil {
		_, _ = fmt.Fprintf(errs, "rl: reflib did not answer: %v\n", err)
		return exitFailed
	}
	switch {
	case a.OK:
		return exitOK
	case a.Code == instance.CodeOff:
		_, _ = fmt.Fprintln(errs, "rl: assistants are off in reflib. Turn them on in Settings › Assistants (MCP).")
		return exitOff
	}
	_, _ = fmt.Fprintf(errs, "rl: reflib refused the session: %s\n", a.Code)
	return exitFailed
}

// relay copies the client's lines to the app and the app's to the client
// until either side ends; the app's end ends rl.
func relay(stdin io.Reader, stdout io.Writer, conn io.WriteCloser, app io.Reader) {
	go func() {
		_, _ = io.Copy(conn, stdin)
		_ = conn.Close() // the client left: the session ends
	}()
	_, _ = io.Copy(stdout, app)
}
