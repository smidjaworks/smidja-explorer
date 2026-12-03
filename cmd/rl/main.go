// Command rl is reflib's command-line program (ADR 0028). It holds no
// database code: every command asks the running app over its local
// channel, starting the app in the tray when no copy runs.
//
//	rl mcp    relay an MCP session between standard input and output and
//	          the app (Claude Desktop, Claude Code and other MCP clients
//	          start rl this way)
//
// Exit codes: 0 done, 1 failed, 2 wrong use, 3 assistants are off in
// Settings › Assistants (MCP).
package main

import (
	"fmt"
	"io"
	"os"

	"reflib/internal/platform"
)

// The exit codes.
const (
	exitOK     = 0
	exitFailed = 1
	exitUsage  = 2
	exitOff    = 3
)

const usage = `Usage: rl <command>

Commands:
  mcp    serve the library to an MCP client over standard input and output
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, systemReach(platform.New())))
}

// run runs one command and says how it ended.
func run(args []string, in io.Reader, out, errs io.Writer, r reach) int {
	if len(args) != 1 {
		_, _ = fmt.Fprint(errs, usage)
		return exitUsage
	}
	switch args[0] {
	case "mcp":
		return relayMCP(in, out, errs, r)
	case "help", "-h", "--help", "/?":
		_, _ = fmt.Fprint(out, usage)
		return exitOK
	}
	_, _ = fmt.Fprintf(errs, "rl: no command %q\n\n%s", args[0], usage)
	return exitUsage
}
