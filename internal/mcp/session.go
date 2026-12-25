package mcp

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"reflib/internal/conv"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// session is one client's MCP session.
type session struct {
	srv    *Server
	lib    Library
	server *sdk.Server
	open   atomic.Pointer[sdk.ServerSession] // set once Connect returns; the tools run before
	hello  string                            // the client's name as smidja read it
	since  time.Time
}

// knownClients are the display names of the clients whose initialize
// gives only a short name.
var knownClients = map[string]string{
	"claude-ai":   "Claude Desktop",
	"claude-code": "Claude Code",
}

// name is the client's name: its initialize's title or name, else what smidja
// read.
func (ss *session) name() string {
	if open := ss.open.Load(); open != nil {
		if p := open.InitializeParams(); p != nil && p.ClientInfo != nil {
			return displayName(p.ClientInfo.Title, p.ClientInfo.Name)
		}
	}
	return ss.hello
}

// displayName is a client's name as the app shows it.
func displayName(title, name string) string {
	if title != "" {
		return clientName(title)
	}
	if known, ok := knownClients[strings.ToLower(name)]; ok {
		return known
	}
	return clientName(name)
}

// guard runs one call: access and the tool's switch first, checked in Go
// at every call; then the tool; then every file the answer names into
// the sent list, before it leaves; and the call into the log.
func (ss *session) guard(ctx context.Context, t Tool, args any, run func(context.Context) (any, error)) error {
	start := ss.srv.Now()
	client := ss.name()
	ctx = WithClient(ctx, client)
	call := Call{At: start, Client: client, Tool: t.Name, Args: argsOf(args)}
	var out any
	err := ss.allowed(ctx, t)
	if err == nil {
		out, err = run(ctx)
	}
	named := namedIn(out)
	if err == nil {
		if err = ss.record(ctx, client, out, sends(t, args)); err != nil {
			err = &unsentError{err}
		}
	}
	call.Files, call.Values = filesOf(out, named), valuesOf(out)
	call.Result = "ok"
	if err != nil {
		e := ErrorOf(err)
		if e.Code == CodeInternal && ctx.Err() == nil { // the client is sent here for the cause
			logger.Error("an assistant's call failed", "tool", t.Name, "client", client, "err", err)
		}
		call.Result, call.Values = e.Code, refusalValues(e)
		err = wireError{e}
		if e.Code == CodeOff {
			ss.cutOff()
		}
	}
	call.Ms = ss.srv.Now().Sub(start).Milliseconds()
	ss.srv.keep(call)
	return err
}

// unsentError is an answer kept back, as the sent list could not be written:
// the client is told so, the app's log why.
type unsentError struct{ cause error }

func (e *unsentError) Error() string { return "the sent list could not be written: " + e.cause.Error() }

func (e *unsentError) Unwrap() []error {
	return []error{Fail(CodeInternal, "the sent list could not be written; nothing was sent"), e.cause}
}

// record notes in the sent list what an answer sends of each file it names:
// what of the files it is about, and of a file's group and the steps of its
// sequence only that they are there.
func (ss *session) record(ctx context.Context, client string, out any, what []string) error {
	if named := namedIn(out); len(named) > 0 {
		if err := ss.lib.RecordSent(ctx, client, named, what); err != nil {
			return err
		}
	}
	if a, ok := out.(FileAnswer); ok && len(a.Named) > 0 {
		return ss.lib.RecordSent(ctx, client, a.Named, []string{PartFacts})
	}
	return nil
}

// allowed is nil when access and the tool's switch let the tool run.
func (ss *session) allowed(ctx context.Context, t Tool) error {
	access, err := ss.lib.Access(ctx)
	if err != nil {
		return err
	}
	if ok, code := access.Allows(t); !ok {
		return Fail(code, refusals[code])
	}
	return nil
}

// listAllowed keeps a list of the tools to those the owner allows now. A
// client that calls another all the same is refused by guard, with the
// reason.
func (ss *session) listAllowed(next sdk.MethodHandler) sdk.MethodHandler {
	return func(ctx context.Context, method string, req sdk.Request) (sdk.Result, error) {
		res, err := next(ctx, method, req)
		list, ok := res.(*sdk.ListToolsResult)
		if err != nil || !ok {
			return res, err
		}
		access, err := ss.lib.Access(ctx)
		if err != nil {
			return nil, err
		}
		list.Tools = slices.DeleteFunc(list.Tools, func(def *sdk.Tool) bool {
			return !slices.ContainsFunc(Tools, func(t Tool) bool {
				allowed, _ := access.Allows(t)
				return allowed && t.Name == def.Name
			})
		})
		return list, nil
	}
}

// refusals are the messages of the refusals, in English, for the client's
// assistant to word.
var refusals = map[string]string{
	CodeOff:      "assistants are switched off in the app's settings",
	CodeReadOnly: "the owner allows reading only",
	CodeToolOff:  "this tool is switched off in the app's settings",
}

// cutOff ends the session soon after the refusal has gone: access went
// to Off while it was open.
func (ss *session) cutOff() {
	if open := ss.open.Load(); open != nil {
		time.AfterFunc(cutOffAfter, func() { _ = open.Close() })
	}
}

// cutOffAfter lets the refusal reach the client before the session ends.
const cutOffAfter = 200 * time.Millisecond

// wireError is an Error as the client reads it: its JSON.
type wireError struct{ e *Error }

func (w wireError) Error() string {
	b, err := json.Marshal(w.e)
	if err != nil {
		return w.e.Error()
	}
	return string(b)
}

func (w wireError) Unwrap() error { return w.e }

// argsOf is a call's arguments as the log keeps them.
func argsOf(args any) map[string]any {
	out := map[string]any{}
	if b, err := json.Marshal(args); err == nil {
		_ = json.Unmarshal(b, &out)
	}
	return out
}

// sends is what an answer of the tool sends of each file it names.
func sends(t Tool, args any) []string {
	a, ok := args.(FileArgs)
	if t.Name != toolFile.Name || !ok {
		return t.Sends
	}
	parts := a.Parts
	if len(parts) == 0 {
		parts = FileParts
	}
	return append([]string{PartFacts}, parts...)
}

// namedIn are the files an answer is about.
func namedIn(out any) []int64 {
	refs := func(files []FileRef) []int64 {
		ids := make([]int64, len(files))
		for i, f := range files {
			ids[i] = f.Ref
		}
		return ids
	}
	switch a := out.(type) {
	case SearchAnswer:
		return refs(a.Files)
	case FileAnswer:
		return []int64{a.File.Ref}
	case Picture:
		return []int64{a.File.Ref}
	case SimilarAnswer:
		ids := make([]int64, len(a.Files))
		for i, f := range a.Files {
			ids[i] = f.Ref
		}
		return ids
	case SuggestionPage:
		ids := []int64{}
		for _, s := range a.Suggestions {
			ids = append(ids, s.File.Ref)
		}
		return ids
	}
	return nil
}

// filesOf is how many files a call is about: those it named, or those a
// write changed.
func filesOf(out any, named []int64) int {
	if w, ok := out.(WriteAnswer); ok {
		return w.Files
	}
	if d, ok := out.(DescribeAnswer); ok {
		return d.Queued
	}
	if w, ok := out.(CollectionOut); ok {
		return w.Files
	}
	return len(conv.Distinct(named))
}

// valueCount is the value a call's result counts with.
const valueCount = "count"

// valuesOf are the numbers and names the latest calls word an answer with.
func valuesOf(out any) map[string]string {
	switch a := out.(type) {
	case SearchAnswer:
		return map[string]string{"total": strconv.Itoa(a.Total)}
	case TagPage:
		return map[string]string{valueCount: strconv.Itoa(len(a.Tags))}
	case WriteAnswer:
		return map[string]string{"tags": strings.Join(a.Tags, ", "), valueCount: strconv.Itoa(len(a.Tags))}
	case FileAnswer:
		return map[string]string{"parts": strings.Join(partsOf(a), ",")}
	case CollectionOut:
		return map[string]string{"collection": a.Collection, valueCount: strconv.Itoa(a.Files)}
	case Collections:
		return map[string]string{valueCount: strconv.Itoa(len(a.Collections))}
	}
	return nil
}

// partsOf are the parts a file's answer holds.
func partsOf(a FileAnswer) []string {
	parts := []string{}
	add := func(has bool, part string) {
		if has {
			parts = append(parts, part)
		}
	}
	add(len(a.Tags) > 0, PartTags)
	add(len(a.Suggestions) > 0, PartSuggestions)
	add(a.Description != nil, PartDescription)
	add(len(a.Palette) > 0, PartPalette)
	add(len(a.Metadata) > 0, PartMetadata)
	add(a.Sources != nil, PartSources)
	add(a.Note != "", PartNote)
	add(a.Sequence != nil, PartSequence)
	add(a.Group != nil, PartGroup)
	return parts
}

// refusalValues are the names a refusal words its reason with.
func refusalValues(e *Error) map[string]string {
	if e.Name == "" {
		return nil
	}
	return map[string]string{"name": e.Name}
}
