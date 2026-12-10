package conform

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"reflib/internal/extensions"
	"reflib/internal/extensions/call"
	"reflib/internal/loopback"
)

// Name names a check (hooks.md §9).
type Name string

// The checks.
const (
	CheckHandshake   Name = "handshake"    // the manifest valid, its texts resolved
	CheckHook        Name = "hook"         // a hook point answers a generated request in time, validly
	CheckEvents      Name = "events"       // an event's batch, reset and gap answered 204
	CheckBadRequest  Name = "bad_request"  // data missing its fields answered invalid
	CheckUnknownHook Name = "unknown_hook" // a hook point not served answered unsupported
	CheckKey         Name = "key"          // a wrong key refused, when the manifest says checksKey
	CheckRetry       Name = "retry"        // the same call ID twice answered the same
	CheckViews       Name = "views"        // the views returned are whole
)

// Status is a check's outcome.
type Status string

// The outcomes.
const (
	Pass Status = "pass"
	Fail Status = "fail"
	Skip Status = "skip" // the manifest does not ask for it
)

// Result is one check's outcome: Hook names the hook point of CheckHook and
// CheckEvents; Kind and Code the failure's, when the tool's answer failed;
// Detail says why, for people.
type Result struct {
	Check  Name
	Hook   string
	Status Status
	Kind   call.Kind
	Code   extensions.ErrorCode
	Detail string
}

// Options are what Check calls with.
type Options struct {
	// Key is the caller's key the tool was given.
	Key string
	// AppVersion is the app's version in the envelope and the headers.
	AppVersion string
	// Resolver resolves a name; nil is net.DefaultResolver.
	Resolver loopback.Resolver
	// Timeouts replace hook points' times (call.Options.Timeouts).
	Timeouts map[string]time.Duration
}

// unknownHook is a hook point no profile has.
const unknownHook = "conformance.unknown"

// Check runs the conformance checks against the tool at address. A
// handshake that fails ends it, with that one result.
func Check(ctx context.Context, address string, o Options) []Result {
	c, err := client(address, o, o.Key)
	if err != nil {
		return []Result{failed(CheckHandshake, "", err)}
	}
	defer c.CloseIdle() // the check's own, dropped after
	hello, err := c.Handshake(ctx)
	if err != nil {
		return []Result{failed(CheckHandshake, "", err)}
	}
	r := &run{ctx: ctx, c: c, m: hello.Manifest, address: address, o: o}
	out := []Result{handshake(hello.Manifest)}
	out = append(out, r.hooks()...)
	out = append(out, r.events()...)
	return append(out, r.badRequest(), r.unknown(), r.key(), r.retry(), r.views())
}

// client is a client of address sending key.
func client(address string, o Options, key string) (*call.Client, error) {
	return call.New(call.Options{
		Address: address, Key: key, AppVersion: o.AppVersion,
		Resolver: o.Resolver, Timeouts: o.Timeouts,
	})
}

// run is one Check: the tool, its manifest, and how its view answered.
type run struct {
	ctx     context.Context
	c       *call.Client
	m       extensions.Manifest
	address string
	o       Options
	viewErr error
	dialog  *dialog // the first view a command's reply carried
}

// handshake checks what the schema cannot: every text resolved, in English
// at least.
func handshake(m extensions.Manifest) Result {
	texts := map[string]extensions.Localised{"name": m.Name, "about": m.About}
	for i, c := range m.Commands {
		texts[fmt.Sprintf("commands[%d].label", i)] = c.Label
	}
	for i, p := range m.Places {
		texts[fmt.Sprintf("places[%d].title", i)] = p.Title
	}
	for _, path := range sortedKeys(texts) {
		if l := texts[path]; l.Key != "" || l.Text[extensions.English] == "" {
			return Result{Check: CheckHandshake, Status: Fail, Detail: path + " is not resolved to English text"}
		}
	}
	return Result{Check: CheckHandshake, Status: Pass}
}

// hooks calls each hook point served but the events with its generated
// request; action last, so that a view a command returned can be acted on.
func (r *run) hooks() []Result {
	var out []Result
	for _, h := range r.m.Hooks {
		if !extensions.IsEvent(h) && h != extensions.HookAction {
			out = append(out, r.hook(h))
		}
	}
	if slices.Contains(r.m.Hooks, extensions.HookAction) {
		out = append(out, r.hook(extensions.HookAction))
	}
	return out
}

// hook calls h: a pass when it answers ok, or an error that is not the
// tool failing (internal) or refusing a hook point it serves (unsupported).
// files.command runs every command; action with no place presses a
// command's view.
func (r *run) hook(h string) Result {
	switch {
	case h == extensions.HookFilesCommand:
		return r.commands()
	case h == extensions.HookAction && len(r.m.Places) == 0:
		return r.pressDialog()
	}
	d, err := data(r.m, h)
	if err != nil {
		return Result{Check: CheckHook, Hook: h, Status: Fail, Detail: err.Error()}
	}
	_, err = call.Do[any, json.RawMessage](r.ctx, r.c, call.Call[any]{Hook: h, Data: d})
	if h == extensions.HookView {
		r.viewErr = err
	}
	if f := call.AsFailure(err); f != nil && !acceptable(f) {
		return failed(CheckHook, h, err)
	}
	return Result{Check: CheckHook, Hook: h, Status: Pass}
}

// acceptable is a tool's error that a generated request may fairly get.
func acceptable(f *call.Failure) bool {
	return f.Kind == call.KindError && f.Code != extensions.CodeInternal && f.Code != extensions.CodeUnsupported
}

// views checks the view the tool returned. The schema has checked it;
// drawing it, every block known and labelled, is the blocks' package's,
// added with it (step 4.1).
func (r *run) views() Result {
	switch {
	case !slices.Contains(r.m.Hooks, extensions.HookView):
		return Result{Check: CheckViews, Status: Skip, Detail: "view is not served"}
	case r.viewErr != nil:
		return failed(CheckViews, extensions.HookView, r.viewErr)
	}
	return Result{Check: CheckViews, Status: Pass, Detail: "checked against the schema"}
}

// failed is a failing result of check from err.
func failed(check Name, hook string, err error) Result {
	res := Result{Check: check, Hook: hook, Status: Fail, Detail: err.Error()}
	if f := call.AsFailure(err); f != nil {
		res.Kind, res.Code = f.Kind, f.Code
	}
	return res
}

// sortedKeys are m's keys in order.
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}
