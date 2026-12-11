// Command smidja is smidja explorer's command-line program (ADR 0028): the owner's own
// tool at a terminal, and the relay of the assistants' MCP server. It
// holds no database code: every command asks the running app over its
// local channel, starting the app in the tray when no copy runs. Its
// commands are those internal/capabilities gives smidja, and are not governed
// by Settings › Assistants (MCP); only smidja mcp is. smidja help lists the
// commands with their lines from the capabilities file; --json prints the
// app's answer in the shape of ADR 0062. smidja extension check never asks
// the app: it checks an extension's folder or its running tool
// for the author (internal/extensions/conform); nor do smidja extension pack
// and keygen, which pack and sign an extension's folder (extpack.go). A tool the app called
// sets SMIDJA_CALL for the smidja it runs during the call; smidja hands it on,
// and the app makes those writes the extension's (ADR 0072).
//
// Exit codes: 0 done, 1 failed (the app could not be reached, or failed;
// a check of smidja extension check failed), 2 wrong use, 3 assistants are
// off in Settings › Assistants (MCP) (smidja mcp only), 4 a file, folder or
// tag that is not in the library, 5 not available yet (no image model for
// similar, a palette not read).
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"reflib/internal/capabilities"
	"reflib/internal/platform"
)

// The exit codes.
const (
	exitOK          = 0
	exitFailed      = 1
	exitUsage       = 2
	exitOff         = 3
	exitNotFound    = 4
	exitUnavailable = 5
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, systemReach(platform.New())))
}

// usage is smidja help's text.
func usage() string {
	var b strings.Builder
	b.WriteString("Usage: smidja <command>\n\nCommands:\n")
	for _, cmd := range commands {
		b.WriteString("  " + cmd.usage + "\n")
		if c, ok := capabilities.Named(capabilities.CLI, cmd.name); ok {
			b.WriteString("      " + c.About + "\n")
		}
	}
	b.WriteString("  smidja mcp\n      Serves the library to an assistant over standard input and output, as\n")
	b.WriteString("      Settings > Assistants (MCP) allows. The other commands are yours: it does not govern them.\n")
	b.WriteString("  smidja help\n      This list.\n\n")
	b.WriteString("Files and folders are named by their paths. Plain output is one full path a line;\n")
	b.WriteString("--json prints the app's answer as JSON. Exit codes: 0 done, 1 failed, 2 wrong use,\n")
	b.WriteString("3 assistants off (smidja mcp), 4 not in the library, 5 not available yet.\n")
	return b.String()
}

// run runs one command and says how it ended.
func run(args []string, in io.Reader, out, errs io.Writer, r reach) int {
	if len(args) == 0 {
		_, _ = fmt.Fprint(errs, usage())
		return exitUsage
	}
	switch args[0] {
	case "mcp":
		if len(args) != 1 {
			_, _ = fmt.Fprint(errs, usage())
			return exitUsage
		}
		return relayMCP(in, out, errs, r)
	case "help", "-h", "--help", "/?":
		_, _ = fmt.Fprint(out, usage())
		return exitOK
	}
	cmd, rest, ok := commandOf(args)
	if !ok {
		_, _ = fmt.Fprintf(errs, "smidja: no command %q\n\n%s", strings.Join(args, " "), usage())
		return exitUsage
	}
	p, err := cmd.parse(rest)
	if err != nil {
		if errors.Is(err, errUsage) {
			_, _ = fmt.Fprintf(errs, "smidja: %v\n", err)
			return exitUsage
		}
		_, _ = fmt.Fprintf(errs, "smidja: %v\n", err)
		return exitFailed
	}
	return cmd.run(&call{parsed: p, in: in, out: out, errs: errs, reach: r})
}
