package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"reflib/internal/contracts"
	"reflib/internal/instance"
	"reflib/internal/shape"
	"reflib/internal/sqlitedb/dbcopy"
)

// smidja restore (board 122): the copies of library.db, and the restore at the
// next start, as Settings › Backup and transfer writes it. With the app
// running it asks the app, which shows the restore at once; otherwise it
// reads and writes the data folder itself and never starts the app, so it
// serves a library the app cannot open.

func runRestore(c *call) int {
	req := instance.Request{Command: instance.CmdRestore, Cancel: c.has("--cancel")}
	if len(c.words) == 1 {
		req.Query = c.words[0]
	}
	changes := req.Cancel || req.Query != ""
	if (req.Cancel && req.Query != "") || (c.has("--list") && changes) { // a list changes nothing
		c.say("smidja: %v: %s\n", errUsage, restoreUsage)
		return exitUsage
	}
	return answered(c, req, c.askRunning, func(c *call, copies shape.Copies) { showCopies(c, req, copies) })
}

// askRunning asks the app when it runs; otherwise answers from the data
// folder.
func (c *call) askRunning(req instance.Request) (reply, error) {
	dir, err := c.reach.dataDir()
	if err != nil {
		return reply{}, err
	}
	conn, err := c.reach.dial(instance.PipeName(dir))
	if err == nil {
		req.Call = c.reach.call
		return askOn(conn, req)
	}
	if !errors.Is(err, contracts.ErrNoListener) {
		return reply{}, err
	}
	return restoreHere(filepath.Join(dir, "library.db"), req)
}

// restoreHere answers the request from the data folder, as the app would.
func restoreHere(lib string, req instance.Request) (reply, error) {
	out := struct {
		Shape int           `json:"shape"`
		Data  *shape.Copies `json:"data,omitempty"`
		Error *shape.Error  `json:"error,omitempty"`
	}{Shape: shape.Version}
	copies, err := changeHere(lib, req)
	switch {
	case errors.Is(err, dbcopy.ErrNoCopy) || errors.Is(err, dbcopy.ErrSeveral):
		out.Error = &shape.Error{Code: shape.CodeNotFound, Message: err.Error(), Name: req.Query}
	case err != nil:
		return reply{}, err
	default:
		out.Data = &copies
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return reply{}, err
	}
	var rep reply
	err = json.Unmarshal(raw, &rep)
	rep.raw = raw
	return rep, err
}

// changeHere writes or clears the restore the request names, then lists.
func changeHere(lib string, req instance.Request) (shape.Copies, error) {
	dir := filepath.Dir(lib)
	switch {
	case req.Cancel:
		if err := dbcopy.WritePending(dir, dbcopy.Pending{}); err != nil {
			return shape.Copies{}, err
		}
	case req.Query != "":
		k, err := dbcopy.Find(lib, req.Query)
		if err != nil {
			return shape.Copies{}, err
		}
		if err := dbcopy.WritePending(dir, dbcopy.Pending{Path: k.Path, AskedMs: time.Now().UnixMilli()}); err != nil {
			return shape.Copies{}, err
		}
	}
	return dbcopy.Shaped(lib)
}

// showCopies prints the copies, newest first, and what waits.
func showCopies(c *call, req instance.Request, copies shape.Copies) {
	if req.Query == "" && !req.Cancel {
		for _, k := range copies.Copies {
			c.line(copyLine(k))
		}
		if len(copies.Copies) == 0 {
			c.line("no copies of the library yet")
		}
	}
	switch {
	case copies.Pending != nil:
		c.line(fmt.Sprintf("the copy of %s is used at the next start", localWhen(copies.Pending.Made)))
	case req.Cancel:
		c.line("no restore waits for the next start")
	}
}

// copyLine is one copy: when, its kind, its size.
func copyLine(k shape.Copy) string {
	kind := map[string]string{
		dbcopy.Scheduled: "scheduled", dbcopy.Update: "before an update", dbcopy.BeforeRestore: "before a restore",
	}[k.Kind]
	return strings.Join([]string{localWhen(k.Made), fmt.Sprintf("%-17s", kind), sizeOf(k.Bytes)}, "  ")
}

// sizeOf is a size in MB, or in kB under one MB.
func sizeOf(n int64) string {
	if n < 1<<20 {
		return fmt.Sprintf("%d kB", (n+1023)>>10)
	}
	return fmt.Sprintf("%d MB", n>>20)
}

// localWhen is a time of the shape in the local zone, to the second, as
// smidja restore takes it back.
func localWhen(rfc string) string {
	t, err := time.Parse(time.RFC3339, rfc)
	if err != nil {
		return rfc
	}
	return t.Local().Format("2006-01-02T15:04:05")
}
