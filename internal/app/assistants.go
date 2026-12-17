package app

import (
	"context"
	"slices"
	"sync"
	"time"

	"reflib/internal/app/feature/datafolder"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/instance"
	"reflib/internal/mcp"

	c "reflib/internal/contracts"
)

// Assistants is the MCP server's state as Settings › Assistants shows it
// (board 105): who is connected, the latest calls, the last attempt
// refused while access was off. The shell sets its fields before the
// server runs.
type Assistants struct {
	// Calls is the call log; nil means calls are not kept.
	Calls *datafolder.CallFile
	// Sessions are the sessions open now, told when the access changes;
	// nil means no server runs.
	Sessions interface {
		Connected() []mcp.Connected
		AccessChanged()
	}
	// Program is smidja.exe beside the app, and Found whether it is there.
	Program string
	Found   bool

	mu      sync.Mutex
	refused api.AssistantAttempt
	revs    sequence
}

// AssistantsChanged sends assistant.changed with the state as it is now.
// The MCP server calls it after each call and when a session opens or
// ends.
func (k *Core) AssistantsChanged() {
	ctx := context.Background()
	k.Assistants.revs.Send(k.Emit, api.EvAssistantChanged, func(rev api.Rev) (any, bool) {
		st, err := k.assistantState(ctx)
		st.Rev = rev
		return st, err == nil
	})
	if k.Tray != nil {
		client := ""
		if s := k.Assistants.Sessions; s != nil {
			if open := s.Connected(); len(open) > 0 {
				client = open[0].Client
			}
		}
		k.Tray.Assistants(k.assistantsOn(ctx), client)
	}
}

// ShowAssistants shows the window at Settings › Assistants: the tray's
// assistants line.
func (k *Core) ShowAssistants() {
	k.Lifetime.ShowWindow()
	k.Request(api.ShowAssistants)
}

// AssistantRefused keeps the last program refused while access was off,
// for the banner of Settings › Assistants.
func (k *Core) AssistantRefused(client string, at time.Time) {
	k.Assistants.mu.Lock()
	k.Assistants.refused = api.AssistantAttempt{Client: client, AtMs: at.UnixMilli()}
	k.Assistants.mu.Unlock()
	k.AssistantsChanged()
}

// assistantsOn says access is not off, for the tray's line.
func (k *Core) assistantsOn(ctx context.Context) bool {
	a, err := k.assistantAccess(ctx)
	return err == nil && a.Level != mcp.AccessOff
}

// assistantState is the section's state now.
func (k *Core) assistantState(ctx context.Context) (api.AssistantState, error) {
	a, err := k.assistantAccess(ctx)
	if err != nil {
		return api.AssistantState{}, err
	}
	st := api.AssistantState{
		Access: a.Level, Off: a.Off, Connected: []api.AssistantClient{},
		Tools: conv.Map(mcp.Tools, func(t mcp.Tool) api.AssistantTool { return api.AssistantTool{Name: t.Name, Write: t.Write} }),
	}
	if s := k.Assistants.Sessions; s != nil {
		for _, cl := range s.Connected() {
			st.Connected = append(st.Connected, api.AssistantClient{Name: cl.Client, SinceMs: cl.Since.UnixMilli()})
		}
	}
	k.Assistants.mu.Lock()
	st.Refused = k.Assistants.refused
	k.Assistants.mu.Unlock()
	return st, nil
}

// setAccess changes the level or a tool's switch and says so; the next
// call of a connected program reads it.
func (k *Core) setAccess(ctx context.Context, change func(a *mcp.Access)) error {
	k.edits.Lock()
	defer k.edits.Unlock()
	a, err := k.assistantAccess(ctx)
	if err != nil {
		return err
	}
	change(&a)
	if err := k.Put(ctx, keyAssistantAccess, a); err != nil {
		return err
	}
	if a.Level != mcp.AccessOff {
		k.Assistants.mu.Lock()
		k.Assistants.refused = api.AssistantAttempt{}
		k.Assistants.mu.Unlock()
	}
	if s := k.Assistants.Sessions; s != nil {
		s.AccessChanged()
	}
	k.AssistantsChanged()
	return nil
}

// AssistantService is api.AssistantAPI.
type AssistantService struct{ core *Core }

var _ api.AssistantAPI = (*AssistantService)(nil)

func NewAssistantService(k *Core) *AssistantService { return &AssistantService{core: k} }

// State is the section's state.
func (s *AssistantService) State() (api.AssistantState, error) {
	st, err := s.core.assistantState(context.Background())
	st.Rev = s.core.Assistants.revs.Last()
	return st, err
}

// SetAccess sets the level.
func (s *AssistantService) SetAccess(access string) error {
	if access != api.AssistantOff && access != api.AssistantRead && access != api.AssistantTag {
		return fail(api.APIInvalid, api.ReasonAssistantAccess, "No such access", map[string]string{"access": access})
	}
	return s.core.setAccess(context.Background(), func(a *mcp.Access) { a.Level = access })
}

// SetTool switches one tool on or off.
func (s *AssistantService) SetTool(tool string, on bool) error {
	if !slices.ContainsFunc(mcp.Tools, func(t mcp.Tool) bool { return t.Name == tool }) {
		return fail(api.APIInvalid, api.ReasonAssistantTool, "No such tool", map[string]string{"tool": tool})
	}
	return s.core.setAccess(context.Background(), func(a *mcp.Access) {
		a.Off = slices.DeleteFunc(a.Off, func(n string) bool { return n == tool })
		if !on {
			a.Off = append(a.Off, tool)
		}
	})
}

// Calls are the latest calls, newest first.
func (s *AssistantService) Calls() ([]api.AssistantCall, error) {
	out := []api.AssistantCall{}
	if s.core.Assistants.Calls == nil {
		return out, nil
	}
	for _, call := range s.core.Assistants.Calls.Latest() {
		values := call.Values
		if values == nil {
			values = map[string]string{}
		}
		out = append(out, api.AssistantCall{
			AtMs: call.At.UnixMilli(), Client: call.Client, Tool: call.Tool, Files: call.Files, Result: call.Result, Values: values,
		})
	}
	return out, nil
}

// Connect is what the snippets are written from.
func (s *AssistantService) Connect() (api.AssistantConnect, error) {
	a := &s.core.Assistants
	return api.AssistantConnect{Program: a.Program, Name: instance.AppName, Arg: "mcp", Found: a.Found}, nil
}

// RevealCalls shows the call log in Explorer, or the logs folder before
// the first call. The log is the app's own file: not recorded.
func (s *AssistantService) RevealCalls() error {
	if s.core.Assistants.Calls == nil {
		return errNotBuilt()
	}
	ctx := s.core.Owner(c.ByOpen)
	path := s.core.Assistants.Calls.Path()
	if _, err := s.core.Files.Stat(ctx, path); err != nil {
		path = datafolder.LogDir(s.core.DataDir)
	}
	if err := s.core.Files.Reveal(ctx, path); err != nil {
		return withDetail(api.APIFileSystem, api.ReasonRevealFailed, "Could not show the call log", err)
	}
	return nil
}

// DismissRefused closes the banner of the last refused attempt.
func (s *AssistantService) DismissRefused() error {
	s.core.Assistants.mu.Lock()
	s.core.Assistants.refused = api.AssistantAttempt{}
	s.core.Assistants.mu.Unlock()
	s.core.AssistantsChanged()
	return nil
}

// CopyText puts a snippet on the clipboard.
func (s *AssistantService) CopyText(text string) error {
	if s.core.Clip == nil || !s.core.Clip(text) {
		return errCopyFailed()
	}
	return nil
}
