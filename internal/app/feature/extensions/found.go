package extensions

import (
	"context"
	"slices"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/extensions"

	c "reflib/internal/contracts"
)

// The Found by chip of the viewer's Source part (board 196; docs/design/
// extensions.md §11): Ask again runs source.find for one file through
// Find source online's path (findOne: the grant, the never-send rules,
// the folders, Sent), and Forget what was found drops the extension's
// results and evidence of the file, and keeps that it was asked, so the
// background line does not find the same again. Either has the file's sources read
// again, so the claim changes or leaves Source. Neither is a step of
// undo: what an extension found never was (Remove what it found has
// none either).

// AskAgain asks the extension id about the file again; how many claims
// were kept.
func (x *Extensions) AskAgain(ctx context.Context, id string, file c.FileID) (int, error) {
	e, err := x.callable(ctx, id)
	if err != nil {
		return 0, err
	}
	m := x.manifestOf(e)
	if !slices.Contains(m.Hooks, extensions.HookSourceFind) {
		return 0, apierr.New(api.APIInvalid, api.ReasonExtensionNoFind, "The extension "+id+" does not find sources",
			map[string]string{"id": id})
	}
	r := findRun(ctx, e, m, reasonAsked)
	if !extensions.Allowed(r.grant, extensions.PermClaim) {
		return 0, errDenied(id, extensions.PermClaim)
	}
	err = x.findOne(r, []c.FileID{file})
	x.readAgain(ctx, r.replyWriter)
	if _, refusal := failureOf(err); refusal != nil {
		return 0, refusal
	}
	if err != nil {
		return 0, errUnreachable(err)
	}
	if r.sent == 0 {
		return 0, errNoFiles(id, "")
	}
	return r.find.found, nil
}

// ForgetFound drops what the extension id found for the file: its
// results at every hook and its evidence, of every version; the file's
// sources are then read again. One source.find answered keeps an answer
// without a claim, so only Ask again and Find source online ask about it.
func (x *Extensions) ForgetFound(ctx context.Context, id string, file c.FileID) error {
	results, err := x.store.ExtensionResultsFor(ctx, []c.FileID{file})
	if err != nil {
		return storeError(err)
	}
	if _, err := x.store.DropExtensionResults(ctx, id, file); err != nil {
		return storeError(err)
	}
	if err := x.dropEvidence(ctx, id, []c.FileID{file}); err != nil {
		return storeError(err)
	}
	if version, ok := foundVersion(results[file], id); ok {
		if err := x.keepNothingFound(ctx, id, version, file); err != nil {
			return storeError(err)
		}
	}
	if x.Reread != nil {
		x.Reread(ctx, []c.FileID{file})
	}
	logger.Info("what an extension found for a file was forgotten", "extension", id, "file", file)
	return nil
}
