package shell

import (
	"context"
	"errors"

	"reflib/internal/app"
	"reflib/internal/app/feature/datafolder"
	"reflib/internal/contracts"
	"reflib/internal/instance"
	"reflib/internal/mcp"
)

// assistants is the MCP server inside the app (ADR 0028): the local
// channel smidja.exe connects to, named after the instance, and the server
// that answers on it: MCP sessions, and the command line's commands.
type assistants struct {
	pipe   contracts.LocalListener // nil when the channel could not be made
	server *mcp.Server
	calls  *datafolder.CallFile
	cancel context.CancelFunc
	done   chan struct{}
}

// useAssistants makes the call log and the server, and the channel when
// it can: without it the app runs and no program can connect.
func (sh *shell) useAssistants(plat contracts.LocalChannel, core *app.Core) {
	a := &sh.mcp
	calls, err := datafolder.OpenCalls(datafolder.LogDir(sh.dataDir))
	if err != nil {
		logger.Error("assistants: open the call log", "err", err)
	}
	a.calls = calls
	var kept mcp.CallLog = noCalls{}
	if calls != nil {
		kept = calls
	}
	a.server = mcp.NewServer(app.NewAssistant(core), kept, version)
	a.server.Changed = core.AssistantsChanged
	a.server.Refused = core.AssistantRefused
	a.server.Commands = app.NewCommandLine(core).Serve
	a.server.Quit = func() { core.Leave(sh.quit) } // the installer's helper, before it replaces the files (ADR 0058)
	core.Assistants.Calls, core.Assistants.Sessions = calls, a.server
	core.Assistants.Program, core.Assistants.Found = besideApp(instance.CLI)
	a.pipe = listenLocal(plat, sh.dataDir)
}

// listenLocal makes the instance's local channel; nil when it cannot.
func listenLocal(plat contracts.LocalChannel, dataDir string) contracts.LocalListener {
	l, err := plat.ListenLocal(instance.PipeName(dataDir))
	if err != nil {
		logger.Error("assistants: the local channel", "err", err)
		return nil
	}
	return l
}

// noCalls keeps no call: the log could not be opened.
type noCalls struct{}

func (noCalls) Write(mcp.Call) error { return errors.New("the call log is not open") }

// startAssistants serves the channel, and tells the tray whether
// assistants are on.
func (sh *shell) startAssistants() {
	a := &sh.mcp
	sh.core.AssistantsChanged()
	if a.pipe == nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel, a.done = cancel, make(chan struct{})
	go func() {
		defer close(a.done)
		if err := a.server.Serve(ctx, a.pipe); err != nil {
			logger.Error("assistants: the local channel", "err", err)
		}
	}()
}

// stopAssistants closes the channel and every session, before the parts
// they read stop.
func (sh *shell) stopAssistants() {
	a := &sh.mcp
	if a.pipe != nil {
		_ = a.pipe.Close()
	}
	if a.done != nil {
		<-a.done
		a.cancel()
	}
	if a.server != nil {
		a.server.Close()
	}
	if a.calls != nil {
		_ = a.calls.Close()
	}
}
