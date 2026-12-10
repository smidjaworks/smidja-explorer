package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"time"

	"reflib/internal/extensions"
	extcall "reflib/internal/extensions/call"
	"reflib/internal/extensions/conform"
	"reflib/internal/shape"
)

// rl extension check (ADR 0072, docs/design/extensions.md §4.5, §17): an
// extension checked for its author, here, without the app. A folder's
// manifest gets the checks the app makes when it is added; a tool at an
// address, the conformance check (internal/extensions/conform), as the
// app would call it with generated data only. A folder with --address
// gets both, and its served manifest is held to the file.

// checkVersion is the app's version the checks send: the app's own
// (internal/shell's version).
const checkVersion = "0.1.0"

// checkTimeouts replace the protocol's times in the checks; nil keeps
// them. The tests give a loaded machine more.
var checkTimeouts map[string]time.Duration

// keyEnv is the variable the app hands a tool its caller's key in; the
// check sends it unless --key names another.
const keyEnv = "SMIDJA_KEY"

// checkUsage is rl extension check's line in rl help.
const checkUsage = "rl extension check <folder>|<address> [--address <address>] [--key <key>] [--json]"

func runExtensionCheck(c *call) int {
	target, address := c.words[0], c.value("--address")
	key := c.value("--key")
	if !c.has("--key") {
		key = os.Getenv(keyEnv)
	}
	out := shape.Checks{Target: target, Checks: []shape.Check{}}
	if isFolder(target) {
		target = full(target)
		out.Target = target
		file, checks, err := checkFolder(target)
		if err != nil {
			c.say("rl: %v\n", err)
			return exitFailed
		}
		out.Checks = append(out.Checks, checks...)
		if address != "" {
			out.Checks = append(out.Checks, checkServed(context.Background(), addressOf(address), key, file)...)
		}
	} else {
		if c.has("--address") {
			c.say("rl: %v: --address goes with a folder: %s\n", errUsage, checkUsage)
			return exitUsage
		}
		out.Checks = append(out.Checks, checkServed(context.Background(), addressOf(target), key, nil)...)
	}
	return c.showChecks(out)
}

// isFolder says whether target is a folder here.
func isFolder(target string) bool {
	info, err := os.Stat(target)
	return err == nil && info.IsDir()
}

// addressOf is an address as the client takes it: http:// when it names
// no scheme.
func addressOf(s string) string {
	if strings.Contains(s, "://") {
		return s
	}
	return "http://" + s
}

// manifestNames are an extension's manifest in its folder: the app's
// own first, then the one for every app.
var manifestNames = []string{"extension." + extensions.AppID + ".json", "extension.json"}

// checkFolder checks the manifest in dir as the app does on add: the
// schema, then what it cannot say, with the folder's files.
func checkFolder(dir string) (*extensions.Manifest, []shape.Check, error) {
	files, ok := os.DirFS(dir).(fs.ReadFileFS)
	if !ok {
		return nil, nil, fmt.Errorf("%s cannot be read", dir)
	}
	for _, name := range manifestNames {
		raw, err := files.ReadFile(name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, nil, err
		}
		checked := extensions.CheckManifest(raw, files)
		rows := findings("manifest", checked.Findings)
		if checked.Refused() {
			return nil, rows, nil
		}
		return &checked.Manifest, rows, nil
	}
	return nil, nil, fmt.Errorf("%s has no %s", dir, strings.Join(manifestNames, " or "))
}

// checkServed runs the conformance check against the tool at address and,
// when it answers, holds its served manifest to the file's, or to itself
// for a tool known only by its address, as the app does on add.
func checkServed(ctx context.Context, address, key string, file *extensions.Manifest) []shape.Check {
	results := conform.Check(ctx, address, conform.Options{Key: key, AppVersion: checkVersion, Timeouts: checkTimeouts})
	rows := make([]shape.Check, 0, len(results)+1)
	for _, r := range results {
		rows = append(rows, shape.Check{
			Check: string(r.Check), Hook: r.Hook, Status: string(r.Status), Kind: string(r.Kind), Code: string(r.Code), Detail: r.Detail,
		})
	}
	if len(results) == 1 && results[0].Status == conform.Fail {
		return rows // the handshake failed: nothing was served
	}
	served, err := servedManifest(ctx, address, key)
	if err != nil {
		return append(rows, shape.Check{Check: "served", Status: string(conform.Fail), Detail: err.Error()})
	}
	var found []extensions.Finding
	if file == nil {
		file = &served
		found = extensions.Check(served, nil).Findings
	}
	return append(rows, findings("served", append(found, extensions.CheckServed(*file, served)...))...)
}

// servedManifest is the manifest the tool at address serves.
func servedManifest(ctx context.Context, address, key string) (extensions.Manifest, error) {
	cl, err := extcall.New(extcall.Options{Address: address, Key: key, AppVersion: checkVersion, Timeouts: checkTimeouts})
	if err != nil {
		return extensions.Manifest{}, err
	}
	hello, err := cl.Handshake(ctx)
	return hello.Manifest, err
}

// findings are the manifest's findings as checks of check: a pass when
// there are none.
func findings(check string, found []extensions.Finding) []shape.Check {
	if len(found) == 0 {
		return []shape.Check{{Check: check, Status: string(conform.Pass)}}
	}
	out := make([]shape.Check, len(found))
	for i, f := range found {
		status := string(conform.Fail)
		if f.Warning {
			status = "warn"
		}
		out[i] = shape.Check{Check: check, Path: f.Path, Status: status, Code: f.Code, Detail: f.Detail}
	}
	return out
}

// showChecks prints the checks, one a line, or with --json the reply; a
// failure exits 1.
func (c *call) showChecks(out shape.Checks) int {
	failed := 0
	for _, ch := range out.Checks {
		if ch.Status == string(conform.Fail) {
			failed++
		}
	}
	out.Passed = failed == 0
	if c.has("--json") {
		b, err := json.Marshal(shape.Reply{Shape: shape.Version, Data: out})
		if err != nil {
			c.say("rl: %v\n", err)
			return exitFailed
		}
		_, _ = fmt.Fprintf(c.out, "%s\n", b)
	} else {
		for _, ch := range out.Checks {
			c.line(checkLine(ch))
		}
	}
	if failed > 0 {
		c.say("rl: %d of %d checks failed\n", failed, len(out.Checks))
		return exitFailed
	}
	return exitOK
}

// checkLine is one check's line: its status, its name with the hook point
// or the manifest's path, and what failed.
func checkLine(ch shape.Check) string {
	what := strings.Join(nonEmpty(ch.Check, ch.Hook, ch.Path), " ")
	why := strings.Join(nonEmpty(ch.Kind, ch.Code), " ")
	if ch.Detail != "" {
		why = strings.Join(nonEmpty(why, ch.Detail), ": ")
	}
	return strings.Join(nonEmpty(ch.Status, what, why), "\t")
}
