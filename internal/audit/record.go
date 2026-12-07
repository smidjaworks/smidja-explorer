package audit

import (
	"errors"
	"io/fs"

	c "reflib/internal/contracts"
)

// record is one line of the file log (ADR 0050 §3).
type record struct {
	T      int64          `json:"t"`
	Seq    int64          `json:"seq"`
	Phase  string         `json:"phase,omitempty"`
	Op     string         `json:"op"`
	Area   string         `json:"area,omitempty"`
	Root   int64          `json:"root,omitempty"`
	Path   string         `json:"path,omitempty"`
	Paths  []string       `json:"paths,omitempty"`
	From   string         `json:"from,omitempty"`
	To     string         `json:"to,omitempty"`
	Size   int64          `json:"size,omitempty"`
	By     string         `json:"by,omitempty"`
	Action string         `json:"action,omitempty"`
	Job    string         `json:"job,omitempty"`
	Step   int64          `json:"step,omitempty"`   // a step line: the undo step the action was stored as
	Begin  int64          `json:"begin,omitempty"`  // an end line: the seq of its begin line
	Counts map[string]int `json:"counts,omitempty"` // a reads line: how many of each op
	Bytes  int64          `json:"bytes,omitempty"`  // a reads line: the bytes read from opened files
	Was    int64          `json:"was,omitempty"`    // a seen line of a file changed: its size before
	Seen   string         `json:"seen,omitempty"`   // a seen line: how the app saw it, a contracts.SeenBy constant
	Result string         `json:"result,omitempty"`
	Err    string         `json:"err,omitempty"`
	Ms     *int64         `json:"ms,omitempty"`

	rootPath string // the root's full path, for its root line
}

// The phases of a line.
const (
	phaseBegin = "begin"
	phaseEnd   = "end"
	phaseRead  = "read"
	phaseSeen  = "seen" // a change made outside the app that the app saw (ADR 0050 §12)
)

// The results of a change.
const (
	resultOK      = "ok"
	resultRefused = "refused" // a guard said no
	resultFailed  = "failed"
	resultStopped = "stopped"
)

// AreaOwner is the area of the owner's files, the only one written for now
// (ADR 0050 §6).
const AreaOwner = "owner"

// codes name the errors a line records, never a sentence; refused marks
// those that are a guard's no.
var codes = []struct {
	err     error
	code    string
	refused bool
}{
	{c.ErrAuditUnwritten, "audit_unwritten", true},
	{c.ErrNameTaken, "name_taken", true},
	{c.ErrNoRecycleBin, "no_recycle_bin", true},
	{c.ErrTooLargeForBin, "too_large_for_bin", true},
	{c.ErrTooLongForBin, "too_long_for_bin", true},
	{c.ErrNotAFile, "not_a_file", true},
	{c.ErrNotEmpty, "not_empty", true},
	{c.ErrNotInBin, "not_in_bin", true},
	{c.ErrTooLong, "too_long", true},
	{c.ErrOtherDrive, "other_drive", true},
	{c.ErrNotRecycled, "not_recycled", false},
	{c.ErrNotRestored, "not_restored", false},
	{c.ErrInUse, "in_use", false},
	{c.ErrDenied, "denied", false},
	{c.ErrDiskFull, "disk_full", false},
	{c.ErrNoIcons, "no_icons", false},
	{c.ErrWatchNotSupported, "not_supported", false},
	{fs.ErrNotExist, "not_found", false},
	{fs.ErrExist, "exists", false},
	{fs.ErrPermission, "denied", false},
}

// outcome is the result and error code of err.
func outcome(err error) (result, code string) {
	if err == nil {
		return resultOK, ""
	}
	if errors.Is(err, c.ErrCancelled) {
		return resultStopped, "cancelled"
	}
	for _, k := range codes {
		if errors.Is(err, k.err) {
			if k.refused {
				return resultRefused, k.code
			}
			return resultFailed, k.code
		}
	}
	return resultFailed, "error"
}
