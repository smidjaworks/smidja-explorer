package extensions

import (
	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/extensions"
	"reflib/internal/extensions/call"
	"reflib/internal/extensions/runtime"
)

// The refusals of the extensions, as the UI words them.

// storeError is a store's error as the UI gets it; no row is an unknown
// extension.
func storeError(err error) error {
	return apierr.Store(err, apierr.New(api.APINotFound, api.ReasonExtensionUnknown, "No such extension", nil))
}

func errAllOff() error {
	return apierr.New(api.APIUnavailable, api.ReasonExtensionsOff, "Extensions are switched off", nil)
}

func errOff(id string) error {
	return apierr.New(api.APIUnavailable, api.ReasonExtensionOff, "The extension "+id+" is off", map[string]string{"id": id})
}

func errNoAddress(id string) error {
	return apierr.New(api.APIUnavailable, api.ReasonExtensionNoAddress, "The extension "+id+" is not running", map[string]string{"id": id})
}

func errAddress(address string) error {
	return apierr.New(api.APIInvalid, api.ReasonExtensionAddress, "Not an address of a tool on this computer: "+address, map[string]string{"address": address})
}

func errExists(id string) error {
	return apierr.New(api.APIInvalid, api.ReasonExtensionExists, "An extension "+id+" is added already", map[string]string{"id": id})
}

func errChanged(id string) error {
	return apierr.New(api.APIInvalid, api.ReasonExtensionChanged, "The extension "+id+" changed: review it first", map[string]string{"id": id})
}

func errScope() error {
	return apierr.New(api.APIInvalid, api.ReasonExtensionScope, "A folder of the scope is not a library folder", nil)
}

// errRefused refuses a manifest or a package: code is a finding's code or
// a package's reason.
func errRefused(code, path, detail string) error {
	return apierr.New(api.APIInvalid, api.ReasonExtensionRefused, "The extension is refused: "+code+" "+path+" "+detail,
		map[string]string{valCode: code, "path": path, "detail": detail})
}

// errFindings refuses a manifest by its first refusing finding.
func errFindings(findings []extensions.Finding) error {
	for _, f := range findings {
		if !f.Warning {
			return errRefused(f.Code, f.Path, f.Detail)
		}
	}
	return errRefused(extensions.CodeSchema, "", "")
}

// errRuntime refuses to start a tool whose runtime is not ready.
func errRuntime(id string, r runtime.Result) error {
	return apierr.New(api.APIUnavailable, api.ReasonExtensionRuntime, "The runtime of "+id+" is not ready: "+string(r.Status),
		map[string]string{"id": id, "runtime": r.Runtime, "status": string(r.Status), "requires": r.Requires, "download": r.Download})
}

// Why a tool did not start (ReasonExtensionStart's why).
const (
	whyStart    = "start"     // it could not be started
	whyExited   = "exited"    // it exited before it answered
	whyNotReady = "not_ready" // it did not answer within 15 s
	whyNeeds    = "needs"     // a program it needs is not there
	whyPull     = "pull"      // docker could not pull its image
)

// errStart refuses a call whose tool did not start: why, and the cause.
func errStart(id, why string, cause error) error {
	return apierr.New(api.APIUnavailable, api.ReasonExtensionStart, "The tool of "+id+" did not start ("+why+"): "+errText(cause),
		map[string]string{"id": id, "why": why})
}

// errUnreachable refuses an add whose handshake failed.
func errUnreachable(err error) error {
	values := map[string]string{"kind": string(call.KindInvalid), valCode: ""}
	if f := call.AsFailure(err); f != nil {
		values["kind"], values["code"] = string(f.Kind), string(f.Code)
	}
	return apierr.New(api.APIUnavailable, api.ReasonExtensionUnreachable, "The extension did not answer: "+err.Error(), values)
}

func errDenied(id, permission string) error {
	return apierr.New(api.APIInvalid, api.ReasonExtensionDenied, "The extension "+id+" is not granted "+permission,
		map[string]string{"id": id, "permission": permission})
}

func errCommandUnknown(id, command string) error {
	return apierr.New(api.APINotFound, api.ReasonExtensionCommandUnknown, "The extension "+id+" has no command "+command,
		commandValues(id, command))
}

func errNeedsNewer(id, command string) error {
	return apierr.New(api.APIUnavailable, api.ReasonExtensionNeedsNewer, "The command "+command+" of "+id+" needs a newer app",
		commandValues(id, command))
}

func errRunning(id, command string) error {
	return apierr.New(api.APIInvalid, api.ReasonExtensionCommandRunning, "The command "+command+" of "+id+" is running already",
		commandValues(id, command))
}

func errTooMany(id, command string, most int) error {
	return apierr.New(api.APIInvalid, api.ReasonExtensionTooMany, "The command "+command+" of "+id+" takes at most "+itoa(most)+" files",
		withValue(commandValues(id, command), "max", itoa(most)))
}

func errNoFiles(id, command string) error {
	return apierr.New(api.APIInvalid, api.ReasonExtensionNoFiles, "No file the extension "+id+" may be given",
		commandValues(id, command))
}

// commandValues are the values of a refusal of a command.
func commandValues(id, command string) map[string]string {
	return map[string]string{"id": id, "command": command}
}

// withValue is values with one more.
func withValue(values map[string]string, key, value string) map[string]string {
	values[key] = value
	return values
}
