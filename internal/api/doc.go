// Package api is the call surface between the Preact UI and the Go app (ADR 0019).
//
// A first cut. The interfaces here become the service structs registered with
// Wails v3; its generator writes the TypeScript for every method and DTO.
//
// Rules for everything in this package:
//   - DTOs use only int64, int, float64, bool, string, slices and nested DTOs.
//     Times are Unix milliseconds. IDs are int64. No store type crosses.
//   - A method is a few lines over the core. No logic lives in a service.
//   - Errors returned to the UI are *APIError. The app's MarshalError hook
//     sends it as JSON, which the UI finds in the rejected error's cause.
//   - A method that can be slow takes a context first. Wails cancels it when
//     the UI cancels the call.
//   - Slices are never nil: a nil slice would reach the UI as null.
//   - The UI names files and folders by ID. Three methods take paths:
//     NavAPI.Open, LibraryAPI.AddLibraryDir and FileOpsAPI.Import.
//   - Nothing here carries image bytes. Those go through the asset routes.
package api

import (
	"encoding/json"
	"errors"
)

// Errors

const (
	APINotFound    = "not_found"   // the file, tag or job no longer exists
	APIInvalid     = "invalid"     // bad input from the UI
	APIBusy        = "busy"        // try again; something else holds it
	APIUnavailable = "unavailable" // the worker, a model or the endpoint is not ready
	APIDenied      = "denied"      // the privacy policy refused it
	APIFileSystem  = "file_system" // a delete, move or rename failed on disk
	APIInternal    = "internal"    // anything else; details are in the log
)

// APIError is what a rejected call carries. MarshalAPIError is installed as
// the Wails MarshalError hook, so the UI receives Code and Message as an
// object and screens can branch on Code.
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *APIError) Error() string { return e.Code + ": " + e.Message }

// MarshalAPIError has the shape of Wails' MarshalError option. Any error that
// is not an *APIError is reported as internal, without its text.
func MarshalAPIError(err error) []byte {
	var e *APIError
	if !errors.As(err, &e) {
		e = &APIError{Code: APIInternal, Message: "internal error; see the log"}
	}
	b, _ := json.Marshal(e)
	return b
}
