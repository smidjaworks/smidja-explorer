// Package windows is the Windows implementation of the platform: the
// machine (contracts.Platform), the owner's files (contracts.Files) and the
// desktop (contracts.Desktop), handed over whole by System. Processes are
// bound to job objects: the app's own (lifetime_windows.go) and one per
// extension's tool, capped and started suspended so nothing escapes it
// (jobs_windows.go); who listens on a port is read from the system's table
// (listener_windows.go); programs are found with the Store's stand-ins told
// apart (programs_windows.go, appexeclink.go). Only
// internal/platform imports it, and it is the only package that may import
// golang.org/x/sys/windows and go-ole (depguard in .golangci.yml).
//
// The files that call Windows carry its build tag (a name ending in
// _windows.go, or the tag itself); the parts that only compute (the
// clipboard's bitmap and file list, the zone stream, the proxy list, the
// card's counters, an alias's reparse data, the Run key's command lines,
// the VC++ runtime's DLLs) carry none, so their tests run on any system.
// They stay here, not in anyos: each reads or writes a form only Windows
// has, which no other system's implementation would share.
package windows
