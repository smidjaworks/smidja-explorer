// Command smidja-setup is the installer's helper (ADR 0058, board 121): NSIS
// runs it from its own temporary folder for what it cannot do itself. It
// is never installed.
//
//	smidja-setup running                          exit 0 when a copy of the app runs on the data folder, 1 when none
//	smidja-setup quit                             asks it to quit over its pipe, as the tray's Quit, and waits for
//	                                         its process to end; exit 0 when none runs now, 1 when it still does
//	smidja-setup folders -program DIR -lang L -out FILE
//	                                         writes the data and models folders, with the size of the app's own
//	                                         files in each, as an INI file the uninstaller's page reads
//	smidja-setup remove-data DIR                  deletes the app's own files in the data folder, by name
//	smidja-setup remove-models DIR                deletes the models and packs in the models folder
//	smidja-setup path add|remove DIR              puts DIR on the user's own PATH, or takes it off
//	smidja-setup result -code N -version V        writes the installer's result in the data folder after an update
//
// Exit codes: 0 done, 1 failed or (running) none runs, 2 wrong use, 3 a
// removal left files that are not the app's, so the folder stays.
package main

import (
	"fmt"
	"io"
	"os"
	"time"

	"reflib/internal/contracts"
	"reflib/internal/instance"
	"reflib/internal/platform"
)

// The exit codes.
const (
	exitOK     = 0
	exitFailed = 1
	exitUsage  = 2
	exitLeft   = 3
)

// quitWait is how long quit waits for the app's process to end: it
// finishes what it writes first (board 121, 4).
const quitWait = time.Minute

const quitPoll = 250 * time.Millisecond

// system is what the helper asks of the system: the user's PATH, the
// app's channel and whether its process still runs.
type system interface {
	contracts.Install
	contracts.LocalChannel
	contracts.Processes
}

// env is what the helper reaches: the system and the data folder.
type env struct {
	plat    system
	folders func() (instance.Folders, error)
	out     io.Writer
	errs    io.Writer
	wait    time.Duration
	poll    time.Duration
	now     func() time.Time
}

func main() {
	plat := platform.New()
	e := env{
		plat: plat, out: os.Stdout, errs: os.Stderr, wait: quitWait, poll: quitPoll, now: time.Now,
		folders: func() (instance.Folders, error) { return instance.FindFolders(plat.DataDir, os.ReadFile) },
	}
	os.Exit(e.run(os.Args[1:]))
}

// usage is the commands, for a wrong use.
const usage = "usage: smidja-setup running | quit | folders -program DIR -lang en|cs -out FILE | " +
	"remove-data DIR | remove-models DIR | path add|remove DIR | result -code N -version V\n"

// run runs one command and says how it ended.
func (e env) run(args []string) int {
	if len(args) == 0 {
		_, _ = fmt.Fprint(e.errs, usage)
		return exitUsage
	}
	cmds := map[string]func([]string) int{
		"running": e.running, "quit": e.quit, "folders": e.writeFolders,
		"remove-data": e.removeData, "remove-models": e.removeModels, "path": e.path, "result": e.result,
	}
	cmd, ok := cmds[args[0]]
	if !ok {
		_, _ = fmt.Fprint(e.errs, usage)
		return exitUsage
	}
	return cmd(args[1:])
}

// fail says what went wrong and gives exitFailed.
func (e env) fail(err error) int {
	_, _ = fmt.Fprintln(e.errs, "smidja-setup:", err)
	return exitFailed
}

// wrongUse says how to use it and gives exitUsage.
func (e env) wrongUse() int {
	_, _ = fmt.Fprint(e.errs, usage)
	return exitUsage
}
