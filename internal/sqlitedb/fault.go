package sqlitedb

import (
	"errors"

	"modernc.org/sqlite"
)

// Fault is what kind of failure a store's error is, for the app to stop
// the background work on it (board 28): a full drive, a write that cannot
// succeed however often it is tried, or neither.
type Fault int

const (
	// NoFault is an error that may pass, or no error.
	NoFault Fault = iota
	// DiskFull is a write that found the drive full.
	DiskFull
	// WriteFailed is a file that is read-only, locked out, damaged or gone.
	WriteFailed
)

// The primary result codes of SQLite (sqlite.org/rescode.html) that say a
// file cannot be written.
const (
	codePerm     = 3
	codeReadOnly = 8
	codeIOErr    = 10
	codeCorrupt  = 11
	codeFull     = 13
	codeCantOpen = 14
	codeNotADB   = 26
)

// FaultOf says what kind of failure err is. Busy and locked are not faults:
// they pass when the other writer finishes.
func FaultOf(err error) Fault {
	var e *sqlite.Error
	if !errors.As(err, &e) {
		return NoFault
	}
	switch e.Code() & 0xff { // the extended codes keep the primary one in the low byte
	case codeFull:
		return DiskFull
	case codePerm, codeReadOnly, codeIOErr, codeCorrupt, codeCantOpen, codeNotADB:
		return WriteFailed
	default:
		return NoFault
	}
}
