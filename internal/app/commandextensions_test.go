package app

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"

	"reflib/internal/app/base"
	"reflib/internal/app/feature/extensions"
	extdefs "reflib/internal/extensions"
	"reflib/internal/extensions/call"
	"reflib/internal/extensions/exttest"
	"reflib/internal/instance"
	"reflib/internal/mcp"
	"reflib/internal/shape"
)

// extensionRig is the assistant rig with the extensions, and the fake
// added by its address and switched on.
func extensionRig(t *testing.T) (*assistantRig, *exttest.Fake, string) {
	t.Helper()
	r := newAssistantRig(t)
	r.k.UseExtensions()
	slow := 30 * time.Second
	r.k.Extensions.Timeouts = map[string]time.Duration{extdefs.Handshake: slow, extdefs.HookAction: slow}
	m := exttest.Manifest()
	m.Permissions = []string{
		extdefs.PermFacts, extdefs.PermClaim, extdefs.PermCommand, "ui.viewer", extdefs.PermEventsFiles, extdefs.PermEventsTags,
	}
	f := exttest.New()
	f.SetManifest(m)
	f.SetKey("")
	e, err := r.k.Extensions.AddAddress(tctx, f.Serve(t))
	must(t, err)
	must(t, r.k.Extensions.Switch(tctx, e.ID, true))
	return r, f, e.ID
}

func TestCLIListsAndSwitchesTheExtensions(t *testing.T) {
	t.Parallel()
	r, _, id := extensionRig(t)
	cl := NewCommandLine(r.k)
	l := runCmd[shape.Extensions](t, cl, instance.Request{Command: instance.CmdExtensions})
	if !l.On || len(l.Extensions) != 1 || l.Extensions[0].ID != id || !l.Extensions[0].On || l.Extensions[0].Form != "address" {
		t.Fatalf("list %+v", l)
	}
	l = runCmd[shape.Extensions](t, cl, instance.Request{Command: instance.CmdExtensionsOff, Extension: id})
	if !l.On || l.Extensions[0].On || l.Extensions[0].Off != "owner" {
		t.Fatalf("after off %s: %+v", id, l)
	}
	l = runCmd[shape.Extensions](t, cl, instance.Request{Command: instance.CmdExtensionsOff})
	if l.On {
		t.Fatalf("after off: %+v", l)
	}
	if _, err := cl.Run(tctx, instance.Request{Command: instance.CmdExtensionsOn, Extension: "none"}); mcp.ErrorOf(err).Code != mcp.CodeNotFound {
		t.Fatalf("an unknown extension: %v", err)
	}
}

// smidja run by the tool during a call, with SMIDJA_CALL, writes as the
// extension; after the call, or from within one switching extensions on,
// it is refused.
func TestCLIDuringAnExtensionsCallWritesAsTheExtension(t *testing.T) {
	t.Parallel()
	r, f, id := extensionRig(t)
	f.Script(extdefs.HookAction, exttest.Script{Delay: time.Minute})
	ctx, cancel := context.WithCancel(tctx)
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		in := call.Call[map[string]any]{Hook: extdefs.HookAction, Data: map[string]any{"place": "panel", "view": "v1", "action": "a1", "refs": []int64{1}}}
		_, _ = extensions.Do[map[string]any, json.RawMessage](ctx, r.k.Extensions, id, in, 1)
	}()
	callID := callUnderway(t, f)
	cl := NewCommandLine(r.k)
	write := instance.Request{Command: instance.CmdTagAdd, Tag: "dog", Files: []string{filepath.Join(r.root, "a.png")}, Call: callID}
	runCmd[mcp.WriteAnswer](t, cl, write)
	hist, err := newUndo(r.k).History(10)
	if err != nil || hist.Undo.Args[StepBy] != base.StepByExtension || hist.Undo.Args[base.StepExtension] != id || hist.Undo.Args[base.StepCall] != callID {
		t.Fatalf("the step: %+v, %v", hist.Undo, err)
	}
	if _, err := cl.Run(tctx, instance.Request{Command: instance.CmdExtensionsOn, Call: callID}); mcp.ErrorOf(err).Code != mcp.CodeInvalid {
		t.Fatalf("switched on from a call: %v", err)
	}
	cancel()
	<-ended
	if _, err := cl.Run(tctx, write); mcp.ErrorOf(err).Code != mcp.CodeInvalid {
		t.Fatalf("a call ended: %v", err)
	}
}

// callUnderway is the ID of the action call the fake holds, once it has it.
func callUnderway(t *testing.T, f *exttest.Fake) string {
	t.Helper()
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		for _, req := range f.Requests() {
			if req.Path == "/hooks/"+extdefs.HookAction {
				return req.Header.Get("X-Smidja-Call")
			}
		}
	}
	t.Fatal("the call never came")
	return ""
}
