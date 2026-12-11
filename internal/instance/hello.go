package instance

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
)

// The first exchange on the local channel (ADR 0028): smidja says what it
// wants in one line of JSON, the app answers in one line, and then the
// channel carries that mode's own protocol: for "mcp", MCP's JSON lines,
// relayed as they are.

// ModeMCP is the MCP server's mode.
const ModeMCP = "mcp"

// ModeQuit asks the app to quit, as the tray's Quit does: the installer's
// helper sends it before files are replaced (ADR 0058). The answer names
// the app's process, for the helper to wait until it has ended.
const ModeQuit = "quit"

// Hello is smidja's first line.
type Hello struct {
	Mode string `json:"mode"`
	// Client is the MCP client's name, as its initialize named it, read
	// by smidja before the session starts: a refused attempt names it.
	Client string `json:"client,omitempty"`
}

// CodeOff is the answer's code while assistants are off in Settings: smidja
// says so and exits with code 3.
const CodeOff = "mcp_off"

// Answer is the app's first line: OK, or the code of why not.
type Answer struct {
	OK   bool   `json:"ok"`
	Code string `json:"code,omitempty"`
	// PID is the app's process, in the answer to ModeQuit.
	PID int `json:"pid,omitempty"`
}

// helloMax is the longest first line read: a hello is short.
const helloMax = 4 << 10

// ErrHelloTooLong is a first line past helloMax.
var ErrHelloTooLong = errors.New("the first line is too long")

// WriteLine writes v as one line of JSON.
func WriteLine(w io.Writer, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = w.Write(append(b, '\n'))
	return err
}

// ReadLine reads one line of JSON into v, at most helloMax bytes.
func ReadLine(r *bufio.Reader, v any) error {
	var line []byte
	for {
		part, more, err := r.ReadLine()
		if err != nil {
			return err
		}
		line = append(line, part...)
		if len(line) > helloMax {
			return ErrHelloTooLong
		}
		if !more {
			return json.Unmarshal(line, v)
		}
	}
}
