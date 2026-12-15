package app

import (
	"context"
	"slices"

	"reflib/internal/app/feature/extensions"
	"reflib/internal/app/setting"
	"reflib/internal/formats"
	"reflib/internal/previews"

	c "reflib/internal/contracts"
)

// The ties of file.preview to the rest of the app (ADR 0056, 0072): the
// registry its formats go in, the files its lines ask about, and what
// follows a picture kept, a version done and kinds that changed.

// settingPreviewsRead is the prefix of an extension's setting: the version
// of its previews its files were last read for.
const settingPreviewsRead = "extensions.previewsRead."

// previewFilesChunk is how many file rows are read at once.
const previewFilesChunk = 1000

// useExtensionPreviews opens the pictures kept in the data folder and hands
// them to the extensions and the stand-ins. A folder that cannot be read
// leaves the extensions' formats as the app has them without.
func (k *Core) useExtensionPreviews(x *extensions.Extensions) {
	if k.DataDir == "" {
		return
	}
	kept, err := previews.Open(k.DataDir)
	if err != nil {
		logger.Error("extensions: open the pictures they made", "err", err)
		return
	}
	if k.HeldStandIns() != nil {
		k.Thumbs.StandIns.Kept = kept
	}
	x.Previews = extensions.PreviewParts{
		Formats: formats.App(), Kept: kept,
		Files: k.extensionPreviewFiles, Made: k.previewMade, CaughtUp: k.previewsCaughtUp,
		Changed: k.previewFormatsChanged,
	}
	k.Scans.OnFound(func(context.Context, string, []c.DirID) { x.WakePreviewers() })
}

// previewFormatsChanged has the files shown read again, and the backlog take
// the thumbnails that went back as their format left.
func (k *Core) previewFormatsChanged() {
	k.Scans.Changed(nil, true)
	if k.Backlog != nil {
		k.Backlog.Kick()
	}
}

// LookAtPreviewFormats registers the formats of the extensions installed
// and has the files' kinds follow. Run it at the start, before the library
// folders are scanned.
func (k *Core) LookAtPreviewFormats(ctx context.Context) error {
	if k.Extensions == nil {
		return nil
	}
	return k.Extensions.LookAtFormats(ctx)
}

// extensionPreviewFiles are the files an extension's line of file.preview
// asks about: those of exts in its scope's library folders, newest first,
// less those the never-send rules hold back or the window hides as NSFW.
func (k *Core) extensionPreviewFiles(ctx context.Context, scope []c.DirID, exts []string) ([]c.File, error) {
	s, err := k.extensionScope(ctx)
	if err != nil {
		return nil, err
	}
	dirs, some := extensionDirs(s, scope)
	if !some || len(exts) == 0 {
		return nil, nil
	}
	ids, err := k.Lib.QueryIDs(ctx, s.limited(c.Query{Dirs: dirs, Recursive: true, Exts: exts}))
	if err != nil {
		return nil, err
	}
	out := make([]c.File, 0, len(ids))
	for chunk := range slices.Chunk(ids, previewFilesChunk) {
		files, err := k.Lib.Files(ctx, chunk)
		if err != nil {
			return nil, err
		}
		out = append(out, files...)
	}
	return out, nil
}

// previewMade has the thumbnail of a file made, or failed with the reason,
// now that an extension answered about it. Its row is read again at once:
// an answer that there is none stores no thumbnail that would say so.
func (k *Core) previewMade(ctx context.Context, file c.FileID) {
	if k.ThumbsReady != nil {
		k.ThumbsReady.Add(int64(file))
	}
	if err := k.queueThumbnails(ctx, []c.FileID{file}, c.PriorityNew); err != nil {
		logger.Error("the thumbnail of a picture an extension made", "file", file, "err", err)
	}
}

// previewsCaughtUp has the files of exts read again, once, when extension
// made their pictures anew by a later version of its previews: their size
// and hashes were read of the pictures before.
func (k *Core) previewsCaughtUp(ctx context.Context, extension string, exts []string, version int) error {
	key := settingPreviewsRead + extension
	was, err := setting.Read[int](ctx, k.Lib, key)
	if err != nil || was == version {
		return err
	}
	if was != 0 {
		if _, err := k.Lib.RetryFailedByExtension(ctx, exts); err != nil {
			return err
		}
		files, err := k.Lib.QueryIDs(ctx, c.Query{Exts: exts, Unprobed: true, ShowHidden: true, Nsfw: c.NsfwAll})
		if err != nil {
			return err
		}
		if err := k.queueThumbnails(ctx, files, c.PriorityBacklog); err != nil {
			return err
		}
	}
	return setting.Write(ctx, k.Lib, key, version)
}

// queueThumbnails gives the backlog a thumbnail job of each file, a failed
// one from nothing.
func (k *Core) queueThumbnails(ctx context.Context, files []c.FileID, priority c.Priority) error {
	if len(files) == 0 {
		return nil
	}
	jobs := make([]c.Job, len(files))
	for i, f := range files {
		jobs[i] = c.Job{File: f, Kind: c.JobThumbnail, Priority: priority}
	}
	if err := k.Lib.Ensure(ctx, jobs, true); err != nil {
		return err
	}
	if k.Backlog != nil {
		k.Backlog.Kick()
	}
	return nil
}
