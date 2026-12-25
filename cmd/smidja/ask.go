package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"

	"reflib/internal/instance"
	"reflib/internal/shape"
)

// call is one command being run: its words and flags, smidja's streams, and
// how to reach the app.
type call struct {
	parsed
	in        io.Reader
	out, errs io.Writer
	reach     reach
	// code is the exit code of a search that names what the library lacks
	// or cannot be read (unknown); exitOK otherwise.
	code int
}

// reply is the app's answer, its data kept as it came.
type reply struct {
	Shape int             `json:"shape"`
	Data  json.RawMessage `json:"data"`
	Error *shape.Error    `json:"error"`
	raw   []byte          // the line as it came, for --json
}

// ask sends one request to the app, starting it in the tray when no copy
// runs, and reads the reply.
func (c *call) ask(req instance.Request) (reply, error) {
	req.Call = c.reach.call
	conn, err := c.reach.connect()
	if err != nil {
		return reply{}, err
	}
	return askOn(conn, req)
}

// askOn sends one request on an open channel and reads the reply.
func askOn(conn io.ReadWriteCloser, req instance.Request) (reply, error) {
	defer conn.Close()
	r := bufio.NewReader(conn)
	if err := instance.WriteLine(conn, instance.Hello{Mode: instance.ModeCLI}); err != nil {
		return reply{}, err
	}
	var a instance.Answer
	if err := instance.ReadLine(r, &a); err != nil {
		return reply{}, fmt.Errorf("smidja explorer did not answer: %w", err)
	}
	if !a.OK {
		return reply{}, fmt.Errorf("smidja explorer refused the command: %s", a.Code)
	}
	if err := instance.WriteLine(conn, req); err != nil {
		return reply{}, err
	}
	var raw json.RawMessage
	if err := json.NewDecoder(r).Decode(&raw); err != nil {
		return reply{}, fmt.Errorf("reading smidja explorer's answer: %w", err)
	}
	var rep reply
	if err := json.Unmarshal(raw, &rep); err != nil {
		return reply{}, fmt.Errorf("reading smidja explorer's answer: %w", err)
	}
	rep.raw = raw
	return rep, nil
}

// do runs a request and hands its data to show, or says why it failed:
// with --json the reply as it came, the error too.
func do[T any](c *call, req instance.Request, show func(c *call, data T)) int {
	return answered(c, req, c.ask, show)
}

// answered asks with ask and hands the data to show, as do.
func answered[T any](c *call, req instance.Request, ask func(instance.Request) (reply, error), show func(c *call, data T)) int {
	rep, err := ask(req)
	if err != nil {
		c.say("smidja: %v\n", err)
		return exitFailed
	}
	if rep.Shape != shape.Version {
		c.say("smidja: smidja explorer answers in shape %d, this smidja reads %d; use the smidja beside the app\n", rep.Shape, shape.Version)
		return exitFailed
	}
	if c.has("--json") {
		_, _ = fmt.Fprintf(c.out, "%s\n", rep.raw)
	}
	if rep.Error != nil {
		return c.failed(rep.Error)
	}
	var data T
	if err := json.Unmarshal(rep.Data, &data); err != nil {
		c.say("smidja: reading smidja explorer's answer: %v\n", err)
		return exitFailed
	}
	if hits, ok := any(data).(shape.Hits); ok {
		c.unknown(hits.Unknown)
	}
	if !c.has("--json") {
		show(c, data)
	}
	return c.code
}

// failed says why the app refused a command, and gives its exit code.
func (c *call) failed(e *shape.Error) int {
	msg := e.Message
	if e.Name != "" {
		msg += ": " + e.Name
	}
	c.say("smidja: %s\n", msg)
	if len(e.Closest) > 0 {
		c.say("smidja: the closest names: %s\n", joinNames(e.Closest))
	}
	switch e.Code {
	case shape.CodeNotFound, shape.CodeUnknownTag:
		return exitNotFound
	case shape.CodeInvalid:
		return exitUsage
	case shape.CodeUnavailable:
		return exitUnavailable
	}
	return exitFailed
}

// say writes to standard error.
func (c *call) say(format string, args ...any) { _, _ = fmt.Fprintf(c.errs, format, args...) }
