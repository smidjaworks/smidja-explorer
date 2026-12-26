// Package api is the call surface between the Preact UI and the Go app (ADR 0019).
//
// The service structs registered with Wails v3 (internal/app) implement the
// interfaces here; its generator writes the TypeScript for every method and DTO.
//
// Rules for everything in this package:
//   - DTOs use only int64, int, float64, bool, string, slices and nested DTOs.
//     Times are Unix milliseconds. IDs are int64. No store type crosses.
//   - Names: a DTO is named for what it is, without a DTO suffix (the
//     package says it: api.Tag, api.Batch). A DTO's own ID is ID; a field
//     that holds another's ID is named for the thing (Dir, Tag, File), and
//     one that holds a path ends in Path (DirPath). Paged calls take the
//     context first, then the query, then offset and limit. The searches
//     by likeness share their scope as an embedded ScopeQuery.
//   - A method is a few lines over the core. No logic lives in a service.
//   - Errors returned to the UI are *APIError. The app's MarshalError hook
//     sends it as JSON, which the UI finds in the rejected error's cause.
//   - A read that can be slow takes a context first and passes it down:
//     the listings (NavAPI.Open, OpenDir, Children, Stored), LibraryAPI.Query,
//     PinAPI.Pins, the pages of groups (DuplicateGroups, ReviewAPI.Groups,
//     LookalikeGroups), the searches by vector (FindSimilar,
//     FindSimilarOutside, FindImages) and by palette (PaletteLike). Wails ends the context when the UI
//     cancels the call; the UI cancels a one-call read that a newer one
//     replaces (frontend/src/latest.ts). Work that runs on in the
//     background has a Cancel or Stop call of its own instead.
//   - Slices are never nil: a nil slice would reach the UI as null.
//   - The UI names files and folders by ID. A path crosses only where the
//     owner gave one: typed in the address bar (NavAPI.Open, the one typed
//     path), or picked with the system's dialog or from a list Go sent (the
//     library folders and exclusions, a pin's PointAt, the data and models
//     folders, an export file, a folder to import).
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
	APIFileSystem  = "file_system" // the disk refused: a read, a delete, a move or a rename failed
	APIInternal    = "internal"    // anything else; details are in the log
)

// Reasons: what exactly went wrong, finer than the code. The UI writes the
// sentence for a reason from its message catalogue, in the user's language,
// with the error's Values (ADR 0030). A new reason needs a message there.
const (
	ReasonFolderMissing      = "folder_missing"        // values: path
	ReasonFolderUnreadable   = "folder_unreadable"     // values: path
	ReasonReadFailed         = "read_failed"           // values: path, detail
	ReasonFolderUnknown      = "folder_unknown"        // an ID the library no longer has
	ReasonFileUnknown        = "file_unknown"          //
	ReasonPathNotFull        = "path_not_full"         //
	ReasonNotLocalDrive      = "not_local_drive"       //
	ReasonNetworkDrive       = "network_drive"         // values: path
	ReasonRemovableDrive     = "removable_drive"       // values: path
	ReasonLibraryInData      = "library_in_data"       // values: path; the data folder, inside it or above it
	ReasonLibraryInModels    = "library_in_models"     // values: path; the models folder, inside it or above it (board 160)
	ReasonAlreadyLibrary     = "already_library"       // values: path, library
	ReasonNotInLibrary       = "not_in_library"        // values: path; only a folder inside a library folder can be excluded
	ReasonIsLibraryRoot      = "is_library_root"       // values: path; a library folder is removed, not excluded
	ReasonPatternHasPath     = "pattern_has_path"      // values: pattern; an excluded name holds \ or /
	ReasonDataFolderNotSaved = "data_folder_not_saved" // values: detail; the bootstrap file could not be written
	ReasonMoveSameFolder     = "move_same_folder"      // values: path; the data folder is there already
	ReasonMoveInside         = "move_inside"           // values: path; a folder inside the data folder
	ReasonMoveHasLibrary     = "move_has_library"      // values: path; a library is there; the start-up window can use it
	ReasonMoveNoSpace        = "move_no_space"         // values: path, need, free (bytes)
	ReasonMoveNotEmpty       = "move_not_empty"        // values: path; the folder holds files or folders not the app's
	ReasonMoveCopies         = "move_copies"           // values: path; the library's copies go or went there
	ReasonMoveInLibrary      = "move_in_library"       // values: path, library; the data or models folder moved into a library folder (board 160)
	ReasonMoveHoldsLibrary   = "move_holds_library"    // values: path, library; the data or models folder moved above a library folder (board 160)
	ReasonSearchUnavailable  = "search_unavailable"    //
	ReasonNotBuilt           = "not_built"             //
	ReasonRevealFailed       = "reveal_failed"         // values: detail
	ReasonLibraryNotReplaced = "library_not_replaced"  // values: detail, when there is one; a choice for a damaged library.db failed
	ReasonNewLibraryFailed   = "new_library_failed"    // values: detail; the new library of the start-up window could not be made in the folder chosen
	ReasonDrivesFailed       = "drives_failed"         // values: detail
	ReasonOpenFailed         = "open_failed"           // values: detail
	ReasonOpenTooLong        = "open_too_long"         // the path is too long for Windows to hand to a program
	ReasonCopyFailed         = "copy_failed"           // the clipboard refused the text
	ReasonNoClipFiles        = "no_clip_files"         // the clipboard holds no files to paste
	ReasonDeleteOff          = "delete_off"            // deleting is switched off in the settings
	ReasonNoRecycleBin       = "no_recycle_bin"        // the drive has none; nothing was deleted
	ReasonTooLargeForBin     = "too_large_for_bin"     // nothing was deleted
	ReasonTooLongForBin      = "too_long_for_bin"      // a path too long for the recycle bin; nothing was deleted
	ReasonDeleteFailed       = "delete_failed"         // values: detail
	ReasonAuditUnwritten     = "audit_unwritten"       // the file log cannot be written, so the change was refused and nothing changed (ADR 0050 §3)
	ReasonLookStopped        = "look_stopped"          // the look through a folder before a copy was stopped (boards 54, 55)
	ReasonLookBusy           = "look_busy"             // a look through a folder runs already
	ReasonPlanGone           = "plan_gone"             // the plan is not the last one made: look again
	ReasonTagUnknown         = "tag_unknown"           // a tag the library no longer has
	ReasonTagNameEmpty       = "tag_name_empty"        // a new tag needs a name
	ReasonNameEmpty          = "name_empty"            // a name needs more than spaces
	ReasonNameChars          = "name_chars"            // values: chars; empty when only control characters
	ReasonNameEnd            = "name_end"              // a name cannot end in a dot or a space
	ReasonNameReserved       = "name_reserved"         // values: name; one Windows keeps, such as CON
	ReasonNameLong           = "name_long"             // longer than Windows allows
	ReasonNameTaken          = "name_taken"            // values: name; a rename never replaces
	ReasonInUse              = "in_use"                // values: name; another program has it open
	ReasonRenameDenied       = "rename_denied"         // values: name
	ReasonRenameFailed       = "rename_failed"         // values: name, detail
	ReasonRenameUnrecorded   = "rename_unrecorded"     // values: name, detail; renamed on disk, and the library could not record it
	ReasonDriveName          = "drive_name"            // a drive is not renamed here
	ReasonTransferUnknown    = "transfer_unknown"      // a transfer that ended long ago, or never was
	ReasonNotAsking          = "not_asking"            // the clash was answered already
	ReasonBadChoice          = "bad_choice"            // values: choice; an answer to a clash that is none of skip, keep both, replace
	ReasonNothingToMove      = "nothing_to_move"       // no files or folders, or a drive among them
	ReasonThumbSetting       = "thumb_setting"         // values: size, quality; a thumbnail size or quality the settings do not offer
	ReasonCleanupSetting     = "cleanup_setting"       // values: every; an interval of the thumbnail clean-up the settings do not offer
	ReasonCopySetting        = "copy_setting"          // values: every, keep; an interval or a count of the library's scheduled copies the settings do not offer
	ReasonCopiesInData       = "copies_in_data"        // values: path; the copies' folder inside the data folder
	ReasonCopiesInLibrary    = "copies_in_library"     // values: path, library; the copies' folder inside a library folder
	ReasonCopiesUnwritable   = "copies_unwritable"     // values: path; no file can be made in the copies' folder
	ReasonCopiesNoSpace      = "copies_no_space"       // values: path; no room for a copy
	ReasonCopiesNotSaved     = "copies_not_saved"      // values: detail; the copies' folder could not be recorded
	ReasonNoSuchCopy         = "no_such_copy"          // values: path; a restore of a file that is no copy of library.db
	ReasonRestoreNotWritten  = "restore_not_written"   // values: detail; the restore for the next start could not be written or cleared
	ReasonCopiesUnread       = "copies_unread"         // values: detail; the copies beside library.db could not be listed
	ReasonRestoreNotRemoved  = "restore_not_removed"   // values: detail; the library as it was before a restore could not be removed
	ReasonTileSize           = "tile_size"             // values: size; a tile size the grids do not offer (board 66)
	ReasonDescriptionsView   = "descriptions_view"     // values: view; a view the Descriptions tab does not offer (board 239)
	ReasonGridSpacing        = "grid_spacing"          // values: spacing; a spacing the grids do not offer (board 154)
	ReasonItemOrder          = "item_order"            // values: list, sort; an order of rows the settings do not keep (board 123)
	ReasonNotColour          = "not_colour"            // values: value; a colour that is not a hex code (board 78)
	ReasonTagDisplaySetting  = "tag_display_setting"   // values: kind, sidebar, tiles, viewer; where tags show, a value the settings do not offer (ADR 0054)
	ReasonTagNameTaken       = "tag_name_taken"        // values: tag (the other tag's ID), name, kind; the UI offers to merge into it
	ReasonTagNameIsAlias     = "tag_name_is_alias"     // values: tag (the tag whose other name it is), name, kind, alias; one text, one tag (ADR 0049 §3)
	ReasonTagNameAmbiguous   = "tag_name_ambiguous"    // values: name; an other name of tags of several kinds, typed without a kind
	ReasonTagKindUnknown     = "tag_kind_unknown"      // values: kind
	ReasonTagMediaUnknown    = "tag_media_unknown"     // values: media; a tag is for any, image or video (ADR 0053)
	ReasonTagFaceNotPerson   = "tag_face_not_person"   // values: name; only a person tag is recognised by face (ADR 0065 §6)
	ReasonTagFaceOff         = "tag_face_off"          // values: name; an answer for a face of a tag with Recognise by face off (board 147)
	ReasonTagFaceRefused     = "tag_face_refused"      // a face's box lies in the picture and its answer is yes or no (board 147)
	ReasonTagPictureRefused  = "tag_picture_refused"   // a tag's picture is cut from one file, by a box in it (board 231)
	ReasonTagPictureGone     = "tag_picture_gone"      // values: name; the file on disk a tag's picture was cut from is no longer there
	ReasonTagPictureNotHeld  = "tag_picture_not_held"  // the file chosen on disk is no longer held: choose it again
	ReasonTagLinkRefused     = "tag_link_refused"      // values: url; a tag's link is an http or https address, at most ten (board 111)
	ReasonTagNotCharacter    = "tag_not_character"     // only a character has a series
	ReasonTagNotSeries       = "tag_not_series"        // values: name; a character's parent must be a series
	ReasonMediumVideo        = "medium_video"          // a video takes no other medium (ADR 0082 §4)
	ReasonTagNotMedium       = "tag_not_medium"        // values: name; only a tag of the medium kind is a file's medium (board 104)
	ReasonTagMergeSelf       = "tag_merge_self"        // a tag cannot be merged into itself
	ReasonAliasEmpty         = "alias_empty"           // an alias needs more than spaces, '#' and '_'
	ReasonAliasTaken         = "alias_taken"           // values: alias, tag (the other tag's ID), name; another tag has this alias
	ReasonAliasIsTag         = "alias_is_tag"          // values: alias, tag, name, kind (of the tag so named); the name of a tag of another kind
	ReasonAliasKindStated    = "alias_kind_stated"     // values: alias, kind (stated), count (files); the sources state the text as another kind
	ReasonAliasKindMismatch  = "alias_kind_mismatch"   // values: key, kind (stated), tag, name, tagKind; a stated name onto a tag of another kind
	ReasonTagMergeKind       = "tag_merge_kind"        // values: tag, name, kind, into, intoName, intoKind; a merge of two kinds
	ReasonAliasUnknown       = "alias_unknown"         // values: alias; an other name the tag no longer has
	ReasonTrayText           = "tray_text"             // the text of the tray menu came without its items
	ReasonLanguage           = "language"              // values: language; not a choice of Settings › Language
	ReasonLanguageNotSaved   = "language_not_saved"    // values: detail; the language file could not be written
	ReasonAutostartFailed    = "autostart_failed"      // values: detail; Windows refused to start the app with it, or to stop
	ReasonPinUnknown         = "pin_unknown"           // a pin that was removed
	ReasonPinIcon            = "pin_icon"              // values: icon, tint; one the sidebar does not offer
	ReasonReviewKind         = "review_kind"           // values: kind; not one of suggested, unsure, conflict, unresolved, recheck
	ReasonReviewPick         = "review_pick"           // values: key, tag; a pick that is not one of the conflict's candidates
	ReasonCollectionUnknown  = "collection_unknown"    // a collection that was deleted
	ReasonCollectionBuiltin  = "collection_builtin"    // Favourites is not renamed, moved or deleted
	ReasonCollectionTaken    = "collection_name_taken" // values: name; another collection has it, in any case
	ReasonCollectionNameless = "collection_name_empty" // a collection needs a name
	ReasonViewUnknown        = "view_unknown"          // a saved view that was deleted
	ReasonSequenceUnknown    = "sequence_unknown"      // a sequence that went, or a file not a step of it
	ReasonSequenceBad        = "sequence_bad"          // fewer than two pictures, more than 50, a role not of the list, or no name
	ReasonGroupBad           = "group_bad"             // a group by hand: fewer than two files, more than 100, not all in one folder, or outside the library
	ReasonViewTaken          = "view_name_taken"       // values: name; another view has it, in any case
	ReasonViewNameless       = "view_name_empty"       // a view needs a name
	ReasonViewNotLibrary     = "view_not_library"      // values: path; a view's folder must be in the library
	ReasonViewScope          = "view_scope"            // values: scope; not one of library, folder, below, or a folder scope without a folder
	ReasonStepUnknown        = "step_unknown"          // a step of undo dropped from the history
)

// APIError is what a rejected call carries. MarshalAPIError is installed as
// the Wails MarshalError hook, so the UI receives it as an object. Screens
// branch on Code; the text shown comes from Reason and Values. Message is the
// English sentence, for the log and for a reason the UI does not know.
type APIError struct {
	Code    string            `json:"code"`
	Reason  string            `json:"reason,omitempty"`
	Message string            `json:"message"`
	Values  map[string]string `json:"values,omitempty"`
}

func (e *APIError) Error() string { return e.Code + ": " + e.Message }

// The names of the values most errors and steps carry (APIError.Values,
// an undo step's arguments), as the UI's sentences name them: {path},
// {name}, {tag}, ...
const (
	ValuePath   = "path"
	ValueName   = "name"
	ValueTag    = "tag" // a tag's ID
	ValueKind   = "kind"
	ValueDetail = "detail"
	ValueAlias  = "alias"
	ValueCount  = "count"
	ValueInto   = "into"
	// ValueLibrary is the library folder a path is in or holds.
	ValueLibrary = "library"
)

// AsAPIError is the error as the UI words it: an *APIError as it is, any
// other as internal, without its text.
func AsAPIError(err error) *APIError {
	if e, ok := errors.AsType[*APIError](err); ok {
		return e
	}
	return &APIError{Code: APIInternal, Message: "internal error; see the log"}
}

// MarshalAPIError has the shape of Wails' MarshalError option: the error as
// AsAPIError has it.
func MarshalAPIError(err error) []byte {
	b, _ := json.Marshal(AsAPIError(err))
	return b
}
