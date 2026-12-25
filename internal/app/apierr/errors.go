// Package apierr makes the errors the UI gets: an error is built in one
// place per reason, so its code, its reason and the values of its
// sentence cannot drift apart. The English message is for the log and for
// a UI that does not know the reason.
//
// It holds what every feature refuses with: New, the turns of a store's,
// a disk's and the system's error (Store, Disk, WithDetail), and the
// refusals more than one feature gives; and SentGot, what a request of a
// download got as the sent list names it (sent.go). A refusal of one feature is
// declared beside that feature. It imports nothing of internal/app
// (ADR 0069 §3).
package apierr

import (
	"context"
	"errors"
	"io/fs"
	"strconv"

	"reflib/internal/api"
	"reflib/internal/applog"

	c "reflib/internal/contracts"
)

// logger is the log of the errors the UI is not told the cause of.
var logger = applog.For("app")

// FileFault says whether the worker refused the file itself: it is not
// there, it cannot be decoded, its format is not one the worker reads, or
// a stand-in adapter found no embedded preview in it.
// Asking again cannot help. Any other error (no worker, a deadline, the
// card) may pass. bad_request is not among them: the worker sends it for
// a request Go made wrong (a relative path, a missing field, a model
// loaded with other parameters), which says nothing of the file.
func FileFault(err error) bool {
	var w *c.WorkerError
	if !errors.As(err, &w) {
		return false
	}
	switch w.Code {
	case c.ErrNotFound, c.ErrDecodeFailed, c.ErrUnsupported, c.ErrNoPreview:
		return true
	}
	return false
}

// New is an error for the UI: its code, the reason the UI words it by,
// the English message and the values of the sentence.
func New(code, reason, message string, values map[string]string) error {
	return &api.APIError{Code: code, Reason: reason, Message: message, Values: values}
}

// NameTaken refuses a name a file or folder has already: a rename, an
// export or a saved list never replaces one.
func NameTaken(name string) error {
	return New(api.APIInvalid, api.ReasonNameTaken, "A file has this name already", map[string]string{api.ValueName: name})
}

// FolderUnknown is the refusal of a folder the library no longer has.
func FolderUnknown() error {
	return New(api.APINotFound, api.ReasonFolderUnknown, "This folder is no longer known", nil)
}

// TagUnknown is the refusal of a tag the library no longer has.
func TagUnknown() error {
	return New(api.APINotFound, api.ReasonTagUnknown, "This tag is no longer known", nil)
}

// TagNameEmpty refuses a tag without a name.
func TagNameEmpty() error {
	return New(api.APIInvalid, api.ReasonTagNameEmpty, "A tag needs a name", nil)
}

// TagNameTaken refuses a name another tag of the kind has: other.
func TagNameTaken(other c.Tag) error {
	return New(api.APIInvalid, api.ReasonTagNameTaken, "Another tag of this kind is called "+other.Name,
		map[string]string{api.ValueTag: strconv.FormatInt(int64(other.ID), 10), api.ValueName: other.Name, api.ValueKind: string(other.Type)})
}

// TagNameAmbiguous refuses a name typed without a kind that is an other
// name of tags of several kinds: the tag field lists them to choose from.
func TagNameAmbiguous(name string) error {
	return New(api.APIInvalid, api.ReasonTagNameAmbiguous, "Several tags have the other name "+name,
		map[string]string{api.ValueName: name})
}

// TagKindUnknown refuses a kind of tag the app does not have.
func TagKindUnknown(kind string) error {
	return New(api.APIInvalid, api.ReasonTagKindUnknown, "There is no kind of tag called "+kind, map[string]string{api.ValueKind: kind})
}

// TagNotCharacter refuses a series for a tag that is not a character.
func TagNotCharacter() error {
	return New(api.APIInvalid, api.ReasonTagNotCharacter, "Only a character belongs to a series", nil)
}

// AliasEmpty refuses an other name with no letter or digit in it.
func AliasEmpty() error {
	return New(api.APIInvalid, api.ReasonAliasEmpty, "Another name needs a letter or a digit", nil)
}

// NsfwHidden refuses what is marked NSFW while the settings do not show
// it: path is the marked folder's, "" for something not asked for by its
// path, which the window is told no name of.
func NsfwHidden(path string) error {
	var values map[string]string
	if path != "" {
		values = map[string]string{api.ValuePath: path}
	}
	return New(api.APIDenied, api.ReasonNsfwHidden, "This is marked NSFW and hidden", values)
}

// TagBuiltin refuses a change of a tag that comes with the app.
func TagBuiltin(name string) error {
	return New(api.APIInvalid, api.ReasonTagBuiltin, "The app uses this tag", map[string]string{api.ValueName: name})
}

// FileUnknown is the refusal of a file the library no longer has.
func FileUnknown() error {
	return New(api.APINotFound, api.ReasonFileUnknown, "This file is no longer known", nil)
}

// PathNotFull refuses a typed path that is not a full one.
func PathNotFull() error {
	return New(api.APIInvalid, api.ReasonPathNotFull, `Type a full path, such as C:\Pictures`, nil)
}

// NotBuilt is the answer of a service whose part the app was started
// without.
func NotBuilt() error {
	return New(api.APIUnavailable, api.ReasonNotBuilt, "Not built yet", nil)
}

// CopyFailed says the clipboard did not take what was copied.
func CopyFailed() error {
	return New(api.APIInternal, api.ReasonCopyFailed, "Could not copy to the clipboard", nil)
}

// ModelNotReady refuses a model that is in another state than ready.
func ModelNotReady(id, state string) error {
	return New(api.APIInvalid, api.ReasonModelState, "The model "+id+" is "+state+", not ready", map[string]string{"id": id, "state": state})
}

// AuditUnwritten is a change the file log refused: it could not be
// written, so nothing was changed (ADR 0050 §3).
func AuditUnwritten() error {
	return New(api.APIFileSystem, api.ReasonAuditUnwritten, "The file log cannot be written, so nothing was changed", nil)
}

// AuditRefused is the error the UI words for a change the file log
// refused; false for any other error.
func AuditRefused(err error) (error, bool) {
	if errors.Is(err, c.ErrAuditUnwritten) {
		return AuditUnwritten(), true
	}
	return nil, false
}

// WithDetail is an error whose sentence ends in what the system said.
func WithDetail(code, reason, message string, err error) error {
	if refused, ok := AuditRefused(err); ok {
		return refused
	}
	return New(code, reason, message+": "+err.Error(), map[string]string{api.ValueDetail: err.Error()})
}

// Disk turns an error from reading a folder into what the UI shows.
func Disk(path string, err error) error {
	at := map[string]string{api.ValuePath: path}
	switch {
	case errors.Is(err, context.Canceled):
		return err
	case errors.Is(err, c.ErrAuditUnwritten):
		return AuditUnwritten()
	case errors.Is(err, fs.ErrNotExist):
		return New(api.APINotFound, api.ReasonFolderMissing, "This folder does not exist: "+path, at)
	case errors.Is(err, fs.ErrPermission):
		return New(api.APIFileSystem, api.ReasonFolderUnreadable, "This folder cannot be read: "+path, at)
	}
	at["detail"] = err.Error()
	return New(api.APIFileSystem, api.ReasonReadFailed, "Could not read "+path+": "+err.Error(), at)
}

// Store turns an error from the library into what the UI shows. missing
// is the error for a row that is not there. Anything unexpected is logged and
// reported as internal, without its text. No error gives none.
func Store(err, missing error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, context.Canceled):
		return err
	case errors.Is(err, c.ErrNoRow):
		return missing
	case errors.Is(err, c.ErrNotSupported):
		return New(api.APIUnavailable, api.ReasonSearchUnavailable, "This search is not available yet", nil)
	case errors.As(err, new(*api.APIError)):
		return err // already the UI's: its code and reason stand
	}
	logger.Error("library", "err", err)
	return New(api.APIInternal, "", "internal error; see the log", nil)
}

// EmbedderNotInUse refuses a search by likeness while no embedding model
// is in use.
func EmbedderNotInUse() error {
	return New(api.APIUnavailable, api.ReasonNoEmbedder, "No embedding model is in use", nil)
}

// BadChoice refuses an answer to a name that is taken that is none of the
// answers (a copy's, a move's and the copy from subfolders').
func BadChoice(choice string) error {
	return New(api.APIInvalid, api.ReasonBadChoice, "Not an answer to a name that is taken: "+choice, map[string]string{"choice": choice})
}

// NotInLibrary refuses a folder that is not inside a library folder (the
// exclusions' and the assistants' scope).
func NotInLibrary(path string) error {
	return New(api.APIInvalid, api.ReasonNotInLibrary, path+" is not inside a library folder", map[string]string{api.ValuePath: path})
}

// NoFaceModels refuses the faces while the face models are not in use.
func NoFaceModels() error {
	return New(api.APIUnavailable, api.ReasonNoFaceModels, "The face models are not in use", nil)
}

// NotEmbedded refuses a search by likeness from files the model has not
// read.
func NotEmbedded() error {
	return New(api.APIUnavailable, api.ReasonNotEmbedded, "None of these files has been looked at by the model yet", nil)
}

// SequenceUnknown refuses a sequence that is no longer there.
func SequenceUnknown() error {
	return New(api.APINotFound, api.ReasonSequenceUnknown, "This sequence is no longer there", nil)
}

// StepUnknown refuses a step that is no longer in the history.
func StepUnknown() error {
	return New(api.APINotFound, api.ReasonStepUnknown, "This step is no longer in the history", nil)
}

// MoveMeetsLibrary refuses the data or the models folder moved to path
// when path lies in one of the library folders or holds one (board 160):
// the app's own folders hold only the app's files, removed by name, and a
// folder of the owner's never meets them (ADR 0033). nil when it meets
// none.
func MoveMeetsLibrary(path string, libraries []string) error {
	library, how := c.FirstOverlap(path, libraries)
	values := map[string]string{api.ValuePath: path, api.ValueLibrary: library}
	switch how {
	case c.Inside:
		return New(api.APIInvalid, api.ReasonMoveInLibrary, path+" is inside the library folder "+library, values)
	case c.Holds:
		return New(api.APIInvalid, api.ReasonMoveHoldsLibrary, path+" holds the library folder "+library, values)
	}
	return nil
}

// ExtensionUnknown refuses an extension that is not added.
func ExtensionUnknown() error {
	return New(api.APINotFound, api.ReasonExtensionUnknown, "No such extension", nil)
}

// ExtensionRefused refuses an extension's manifest or package: code is a
// finding's code or a package's reason.
func ExtensionRefused(code, path, detail string) error {
	return New(api.APIInvalid, api.ReasonExtensionRefused, "The extension is refused: "+code+" "+path+" "+detail,
		map[string]string{"code": code, "path": path, "detail": detail})
}

// ExtensionPublisher refuses the extension name, a package's or a market
// item's, for the installed one of the same id by another publisher, before.
func ExtensionPublisher(id, before, name string) error {
	return New(api.APIInvalid, api.ReasonExtensionPublisher, name+" is another publisher's than "+before+", installed as "+id,
		map[string]string{"id": id, "before": before, "name": name})
}

// ExtensionSigner refuses a package of id signed by another key, signer,
// than the one before.
func ExtensionSigner(id, before, signer string) error {
	return New(api.APIInvalid, api.ReasonExtensionSigner, "The package of "+id+" is signed by someone else",
		map[string]string{"id": id, "before": before, "signer": signer})
}
