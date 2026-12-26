package pack

import (
	"errors"
	"fmt"
)

// Reason is a stable code for why a package is refused: the codes of the
// family's shared package vectors (smidja-extensions,
// testdata/packages/verdicts.json), which smidja-marketplace gives too.
type Reason string

// The reasons.
const (
	ReasonZip             Reason = "zip"              // not a zip
	ReasonLimits          Reason = "limits"           // size, entries or unpacked size over the limits
	ReasonPath            Reason = "path"             // a path climbing out, absolute, with \ : NUL, an empty part or one ending in . or a space
	ReasonCaseTwin        Reason = "case-twin"        // a path in the zip twice, letter case ignored
	ReasonLink            Reason = "link"             // an entry that is neither a folder nor a regular file
	ReasonListFormat      Reason = "list-format"      // META/files.sha256 missing, not LF, not sorted or malformed
	ReasonUnlisted        Reason = "unlisted-file"    // a file the list does not name
	ReasonMissingFile     Reason = "missing-file"     // a file the list names that is not in the zip
	ReasonHashMismatch    Reason = "hash-mismatch"    // a file whose bytes do not match its hash
	ReasonSignature       Reason = "signature"        // META/signature unreadable or not verifying
	ReasonManifest        Reason = "manifest"         // a manifest missing, unreadable or failing the checks
	ReasonManifestsDiffer Reason = "manifests-differ" // the apps' manifests differ in id, version or publisher
	ReasonIcon            Reason = "icon"             // the icon's picture missing or failing its checks
)

// ErrInvalid is wrapped by every refusal.
var ErrInvalid = errors.New("invalid package")

// Error is a refusal with its reason; it unwraps to ErrInvalid.
type Error struct {
	Reason Reason
	Err    error
}

func (e *Error) Error() string { return e.Err.Error() }

// Unwrap is the wrapped error.
func (e *Error) Unwrap() error { return e.Err }

// ReasonOf is err's reason; "" when err carries none.
func ReasonOf(err error) Reason {
	if e, ok := errors.AsType[*Error](err); ok {
		return e.Reason
	}
	return ""
}

// refuse is a refusal for reason, with the detail.
func refuse(reason Reason, format string, args ...any) error {
	return &Error{Reason: reason, Err: fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, args...))}
}
