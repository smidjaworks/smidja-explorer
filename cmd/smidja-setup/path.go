package main

import (
	"encoding/json"
	"flag"
	"io"
	"path/filepath"
	"strings"

	"reflib/internal/smallfile"
	"reflib/internal/uninstall"
)

// path puts a folder on the user's own PATH, or takes it off. The rest of
// the value is kept as it is, in its order and spelling.
func (e env) path(args []string) int {
	if len(args) != 2 || (args[0] != "add" && args[0] != "remove") || args[1] == "" {
		return e.wrongUse()
	}
	value, err := e.plat.UserPath()
	if err != nil {
		return e.fail(err)
	}
	next := pathWithout(value, args[1])
	if args[0] == "add" {
		next = pathWith(value, args[1])
	}
	if next == value {
		return exitOK
	}
	if err := e.plat.SetUserPath(next); err != nil {
		return e.fail(err)
	}
	return exitOK
}

// pathWith is value with dir at its end, unless it holds it already.
func pathWith(value, dir string) string {
	for _, p := range strings.Split(value, ";") {
		if sameEntry(p, dir) {
			return value
		}
	}
	if value == "" {
		return dir
	}
	return strings.TrimSuffix(value, ";") + ";" + dir
}

// pathWithout is value without any entry that is dir.
func pathWithout(value, dir string) string {
	parts := strings.Split(value, ";")
	kept := parts[:0]
	changed := false
	for _, p := range parts {
		if sameEntry(p, dir) {
			changed = true
			continue
		}
		kept = append(kept, p)
	}
	if !changed {
		return value
	}
	return strings.Join(kept, ";")
}

// sameEntry says whether a PATH entry names dir: case and a closing
// backslash aside.
func sameEntry(entry, dir string) bool {
	clean := func(s string) string { return strings.TrimRight(strings.TrimSpace(s), `\/`) }
	return clean(entry) != "" && strings.EqualFold(clean(entry), clean(dir))
}

// result writes the installer's result in the data folder, whole, through
// the one writer of its small files, for the next start of the app after
// an update it started (ADR 0058, 0050 §6).
func (e env) result(args []string) int {
	fs := flag.NewFlagSet("result", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	code := fs.Int("code", -1, "the installer's exit code")
	version := fs.String("version", "", "the version the installer holds")
	if fs.Parse(args) != nil || *code < 0 || *version == "" || fs.NArg() != 0 {
		return e.wrongUse()
	}
	f, err := e.folders()
	if err != nil {
		return e.fail(err)
	}
	text, err := json.Marshal(struct {
		Code    int    `json:"code"`
		Version string `json:"version"`
		AtMs    int64  `json:"atMs"`
	}{*code, *version, e.now().UnixMilli()})
	if err != nil {
		return e.fail(err)
	}
	if err := smallfile.Write(f.Data, filepath.Join(f.Data, uninstall.ResultName), append(text, '\n')); err != nil {
		return e.fail(err)
	}
	return exitOK
}
