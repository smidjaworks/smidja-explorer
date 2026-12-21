// smidja-explorer is the desktop app: a Wails v3 window over the Go core. The shell
// is internal/shell; this only starts it.
package main

import "reflib/internal/shell"

func main() {
	shell.Main()
}
