package app

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"strconv"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// fileFault says whether the worker refused the file itself: it is not
// there, it cannot be decoded, its format is not one the worker reads, or
// a stand-in adapter found no embedded preview in it.
// Asking again cannot help. Any other error (no worker, a deadline, the
// card) may pass. bad_request is not among them: the worker sends it for
// a request Go made wrong (a relative path, a missing field, a model
// loaded with other parameters), which says nothing of the file.
func fileFault(err error) bool {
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

// An error for the UI is built in one place per reason, so its code, its
// reason and the values of its sentence cannot drift apart. The English
// message is for the log and for a UI that does not know the reason.

func fail(code, reason, message string, values map[string]string) error {
	return &api.APIError{Code: code, Reason: reason, Message: message, Values: values}
}

// errNameTaken refuses a name a file or folder has already: a rename, an
// export or a saved list never replaces one.
func errNameTaken(name string) error {
	return fail(api.APIInvalid, api.ReasonNameTaken, "A file has this name already", map[string]string{api.ValueName: name})
}

func errFolderUnknown() error {
	return fail(api.APINotFound, api.ReasonFolderUnknown, "This folder is no longer known", nil)
}

func errTagUnknown() error {
	return fail(api.APINotFound, api.ReasonTagUnknown, "This tag is no longer known", nil)
}

func errTagNameEmpty() error {
	return fail(api.APIInvalid, api.ReasonTagNameEmpty, "A tag needs a name", nil)
}

func errTagNameTaken(other c.Tag) error {
	return fail(api.APIInvalid, api.ReasonTagNameTaken, "Another tag of this kind is called "+other.Name,
		map[string]string{api.ValueTag: strconv.FormatInt(int64(other.ID), 10), api.ValueName: other.Name, api.ValueKind: string(other.Type)})
}

// errTagNameIsAlias refuses a new tag's name that is another tag's other
// name, in any kind: one text, one tag (ADR 0049 §3).
func errTagNameIsAlias(alias string, owner c.Tag) error {
	return fail(api.APIInvalid, api.ReasonTagNameIsAlias, alias+" is another name of "+owner.Name,
		map[string]string{
			api.ValueAlias: alias, api.ValueTag: strconv.FormatInt(int64(owner.ID), 10), api.ValueName: owner.Name, api.ValueKind: string(owner.Type),
		})
}

// errTagNameAmbiguous refuses a name typed without a kind that is an other
// name of tags of several kinds: the tag field lists them to choose from.
func errTagNameAmbiguous(name string) error {
	return fail(api.APIInvalid, api.ReasonTagNameAmbiguous, "Several tags have the other name "+name,
		map[string]string{api.ValueName: name})
}

func errTagKindUnknown(kind string) error {
	return fail(api.APIInvalid, api.ReasonTagKindUnknown, "There is no kind of tag called "+kind, map[string]string{api.ValueKind: kind})
}

func errTagLinkRefused(url string) error {
	return fail(api.APIInvalid, api.ReasonTagLinkRefused, "A tag's link is an http or https address, at most ten",
		map[string]string{"url": url})
}

func errTagMediaUnknown(media string) error {
	return fail(api.APIInvalid, api.ReasonTagMediaUnknown, "A tag is for any file, images or videos, not "+media,
		map[string]string{"media": media})
}

func errTagFaceNotPerson(name string) error {
	return fail(api.APIInvalid, api.ReasonTagFaceNotPerson, "Only a person tag is recognised by face, not "+name,
		map[string]string{api.ValueName: name})
}

func errTagFaceOff(name string) error {
	return fail(api.APIInvalid, api.ReasonTagFaceOff, name+" is not recognised by face",
		map[string]string{api.ValueName: name})
}

func errTagFaceRefused() error {
	return fail(api.APIInvalid, api.ReasonTagFaceRefused, "A face's box lies in the picture and its answer is yes or no", nil)
}

func errTagDisplaySetting(kind string, show api.TagShow) error {
	return fail(api.APIInvalid, api.ReasonTagDisplaySetting, "Tags of "+kind+" cannot show so",
		map[string]string{api.ValueKind: kind, "sidebar": show.Sidebar, "tiles": show.Tiles, "viewer": show.Viewer})
}

func errTagNotCharacter() error {
	return fail(api.APIInvalid, api.ReasonTagNotCharacter, "Only a character belongs to a series", nil)
}

func errTagNotSeries(name string) error {
	return fail(api.APIInvalid, api.ReasonTagNotSeries, name+" is not a series", map[string]string{api.ValueName: name})
}

func errTagNotMedium(name string) error {
	return fail(api.APIInvalid, api.ReasonTagNotMedium, name+" is not a medium", map[string]string{api.ValueName: name})
}

func errTagMergeSelf() error {
	return fail(api.APIInvalid, api.ReasonTagMergeSelf, "A tag cannot be merged into itself", nil)
}

func errAliasEmpty() error {
	return fail(api.APIInvalid, api.ReasonAliasEmpty, "Another name needs a letter or a digit", nil)
}

func errAliasTaken(alias string, other c.Tag) error {
	return fail(api.APIInvalid, api.ReasonAliasTaken, alias+" is another name of "+other.Name,
		map[string]string{api.ValueAlias: alias, api.ValueTag: strconv.FormatInt(int64(other.ID), 10), api.ValueName: other.Name})
}

func errAliasIsTag(alias string, other c.Tag) error {
	return fail(api.APIInvalid, api.ReasonAliasIsTag, alias+" is the name of the "+string(other.Type)+" "+other.Name,
		map[string]string{api.ValueAlias: alias, api.ValueTag: strconv.FormatInt(int64(other.ID), 10), api.ValueName: other.Name, api.ValueKind: string(other.Type)})
}

func errAliasKindStated(alias string, stated c.NameKind) error {
	return fail(api.APIInvalid, api.ReasonAliasKindStated, alias+" is named as "+string(stated.Kind)+" by the sources",
		map[string]string{api.ValueAlias: alias, api.ValueKind: string(stated.Kind), api.ValueCount: strconv.Itoa(stated.Files)})
}

func errAliasKindMismatch(key string, stated c.TagType, tag c.Tag) error {
	return fail(api.APIInvalid, api.ReasonAliasKindMismatch, key+" is stated as "+string(stated)+", not as "+string(tag.Type),
		map[string]string{
			"key": key, api.ValueKind: string(stated), api.ValueTag: strconv.FormatInt(int64(tag.ID), 10),
			api.ValueName: tag.Name, "tagKind": string(tag.Type),
		})
}

func errAliasUnknown(alias string) error {
	return fail(api.APINotFound, api.ReasonAliasUnknown, alias+" is no longer an other name of the tag", map[string]string{api.ValueAlias: alias})
}

func errTagMergeKind(from, into c.Tag) error {
	return fail(api.APIInvalid, api.ReasonTagMergeKind, "Only tags of one kind are merged",
		map[string]string{
			api.ValueTag: strconv.FormatInt(int64(from.ID), 10), api.ValueName: from.Name, api.ValueKind: string(from.Type),
			api.ValueInto: strconv.FormatInt(int64(into.ID), 10), "intoName": into.Name, "intoKind": string(into.Type),
		})
}

func errFileUnknown() error {
	return fail(api.APINotFound, api.ReasonFileUnknown, "This file is no longer known", nil)
}

func errPathNotFull() error {
	return fail(api.APIInvalid, api.ReasonPathNotFull, `Type a full path, such as C:\Pictures`, nil)
}

func errNotLocalDrive() error {
	return fail(api.APIInvalid, api.ReasonNotLocalDrive, "Library folders must be on a drive inside this computer", nil)
}

// errOtherDrive is the refusal of a folder on a network or removable drive.
func errOtherDrive(reason, path string) error {
	return fail(api.APIInvalid, reason, "Library folders must be on a drive inside this computer: "+path, map[string]string{api.ValuePath: path})
}

func errDataFolder(path string) error {
	return fail(api.APIInvalid, api.ReasonLibraryInData,
		"The app keeps its own data here, so it cannot be a library folder: "+path, map[string]string{api.ValuePath: path})
}

func errAlreadyLibrary(path, library string) error {
	return fail(api.APIInvalid, api.ReasonAlreadyLibrary,
		path+" is already in the library, inside "+library, map[string]string{api.ValuePath: path, "library": library})
}

func errNotBuilt() error {
	return fail(api.APIUnavailable, api.ReasonNotBuilt, "Not built yet", nil)
}

func errCopyFailed() error {
	return fail(api.APIInternal, api.ReasonCopyFailed, "Could not copy to the clipboard", nil)
}

// withDetail is an error whose sentence ends in what the system said.
func withDetail(code, reason, message string, err error) error {
	if refused, ok := auditRefused(err); ok {
		return refused
	}
	return fail(code, reason, message+": "+err.Error(), map[string]string{api.ValueDetail: err.Error()})
}

// diskError turns an error from reading a folder into what the UI shows.
func diskError(path string, err error) error {
	at := map[string]string{api.ValuePath: path}
	switch {
	case errors.Is(err, context.Canceled):
		return err
	case errors.Is(err, c.ErrAuditUnwritten):
		return errAuditUnwritten()
	case errors.Is(err, fs.ErrNotExist):
		return fail(api.APINotFound, api.ReasonFolderMissing, "This folder does not exist: "+path, at)
	case errors.Is(err, fs.ErrPermission):
		return fail(api.APIFileSystem, api.ReasonFolderUnreadable, "This folder cannot be read: "+path, at)
	}
	at["detail"] = err.Error()
	return fail(api.APIFileSystem, api.ReasonReadFailed, "Could not read "+path+": "+err.Error(), at)
}

// storeError turns an error from the library into what the UI shows. missing
// is the error for a row that is not there. Anything unexpected is logged and
// reported as internal, without its text. No error gives none.
func storeError(err, missing error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, context.Canceled):
		return err
	case errors.Is(err, c.ErrNoRow):
		return missing
	case errors.Is(err, c.ErrNotSupported):
		return fail(api.APIUnavailable, api.ReasonSearchUnavailable, "This search is not available yet", nil)
	}
	log.Printf("library: %v", err)
	return fail(api.APIInternal, "", "internal error; see the log", nil)
}

func errCleanupSetting(every string) error {
	return fail(api.APIInvalid, api.ReasonCleanupSetting, "The settings do not offer this interval for the thumbnail clean-up",
		map[string]string{"every": every})
}

func errCopySetting(s api.CopySettings) error {
	return fail(api.APIInvalid, api.ReasonCopySetting, "The settings do not offer this interval or count of library copies",
		map[string]string{"every": s.Every, "keep": strconv.Itoa(s.Keep)})
}

func errThumbSetting(s ThumbSettings) error {
	return fail(api.APIInvalid, api.ReasonThumbSetting, "The settings do not offer this thumbnail size or quality",
		map[string]string{"size": strconv.Itoa(s.Size), "quality": strconv.Itoa(s.Quality)})
}

func errReviewKind(kind string) error {
	return fail(api.APIInvalid, api.ReasonReviewKind, "There is nothing to review of the kind "+kind, map[string]string{api.ValueKind: kind})
}

func errReviewPick(key string, tag int64) error {
	return fail(api.APIInvalid, api.ReasonReviewPick, "The tag is not one of the conflict's candidates",
		map[string]string{"key": key, api.ValueTag: strconv.FormatInt(tag, 10)})
}

func errModelNotReady(id, state string) error {
	return fail(api.APIInvalid, api.ReasonModelState, "The model "+id+" is "+state+", not ready", map[string]string{"id": id, "state": state})
}

func errCompareRunning() error {
	return fail(api.APIBusy, api.ReasonCompareRunning, "A comparison of the taggers runs already", nil)
}

func errCompareNoTagger() error {
	return fail(api.APIInvalid, api.ReasonCompareNoTagger, "No tagger is active", nil)
}

func errCompareSame(id string) error {
	return fail(api.APIInvalid, api.ReasonCompareSame, id+" is the active tagger", map[string]string{"id": id})
}

func errCompareNotTagger(id string) error {
	return fail(api.APIInvalid, api.ReasonCompareNotTagger, id+" is not a tagger", map[string]string{"id": id})
}

func errCompareFew(count, needed int) error {
	return fail(api.APIInvalid, api.ReasonCompareFew, "Too few files have answers to compare",
		map[string]string{api.ValueCount: strconv.Itoa(count), "needed": strconv.Itoa(needed)})
}

func errNoSuchCopy(path string) error {
	return fail(api.APINotFound, api.ReasonNoSuchCopy, "This is no copy of the library", map[string]string{api.ValuePath: path})
}
