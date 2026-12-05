package app

import "reflib/internal/app/apierr"

// The names of the shared leaves as this package has always called them
// (ADR 0069, Risks): a leaf's move changes no other file here. A file
// drops them when it moves to its feature's package, and a forward goes
// when its last user has.

// Of apierr: the errors the UI gets.
var (
	fail              = apierr.New
	withDetail        = apierr.WithDetail
	storeError        = apierr.Store
	diskError         = apierr.Disk
	fileFault         = apierr.FileFault
	errAuditUnwritten = apierr.AuditUnwritten

	errNameTaken        = apierr.NameTaken
	errFolderUnknown    = apierr.FolderUnknown
	errTagUnknown       = apierr.TagUnknown
	errTagNameEmpty     = apierr.TagNameEmpty
	errTagNameTaken     = apierr.TagNameTaken
	errTagNameAmbiguous = apierr.TagNameAmbiguous
	errTagKindUnknown   = apierr.TagKindUnknown
	errTagNotCharacter  = apierr.TagNotCharacter
	errAliasEmpty       = apierr.AliasEmpty
	errFileUnknown      = apierr.FileUnknown
	errPathNotFull      = apierr.PathNotFull
	errNotBuilt         = apierr.NotBuilt
	errCopyFailed       = apierr.CopyFailed
	errModelNotReady    = apierr.ModelNotReady
)
