// Package windows is the Windows implementation of the platform: the
// machine (contracts.Platform), the owner's files (contracts.Files) and the
// desktop (contracts.Desktop), handed over whole by System. Only
// internal/platform imports it, and it is the only package that may import
// golang.org/x/sys/windows and go-ole (depguard in .golangci.yml).
//
// The files that call Windows carry its build tag (a name ending in
// _windows.go, or the tag itself); the parts that only compute (the
// clipboard's bitmap, the zone stream, the proxy list, the card's counters)
// carry none, so their tests run on any system.
package windows
