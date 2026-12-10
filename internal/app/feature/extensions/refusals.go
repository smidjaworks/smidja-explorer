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
		map[string]string{"code": code, "path": path, "detail": detail})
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
)

// errStart refuses a call whose tool did not start: why, and the cause.
func errStart(id, why string, cause error) error {
	return apierr.New(api.APIUnavailable, api.ReasonExtensionStart, "The tool of "+id+" did not start ("+why+"): "+errText(cause),
		map[string]string{"id": id, "why": why})
}

// errUnreachable refuses an add whose handshake failed.
func errUnreachable(err error) error {
	values := map[string]string{"kind": string(call.KindInvalid), "code": ""}
	if f := call.AsFailure(err); f != nil {
		values["kind"], values["code"] = string(f.Kind), string(f.Code)
	}
	return apierr.New(api.APIUnavailable, api.ReasonExtensionUnreachable, "The extension did not answer: "+err.Error(), values)
}
