package browse

import (
	"context"
	"path/filepath"
	"slices"
	"sync"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/transfer"

	c "reflib/internal/contracts"
)

// Files on the system's clipboard (board 23): Ctrl+C and Ctrl+X put the
// files and folders there as the file manager does, so Explorer pastes
// them, and Ctrl+V pastes what Explorer copied or cut. The clipboard is the
// platform's (contracts.Platform); the app remembers what it put there
// last, so the page knows whether a cut it dims still waits.

// ownClip is what the app last put on the clipboard.
type ownClip struct {
	mu    sync.Mutex
	files c.ClipboardFiles
}

func (o *ownClip) set(files c.ClipboardFiles) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.files = files
}

// is says whether the clipboard holds what the app put there last.
func (o *ownClip) is(now c.ClipboardFiles) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	return len(now.Paths) > 0 && now.Cut == o.files.Cut && slices.Equal(now.Paths, o.files.Paths)
}

// errNoClipFiles says the clipboard holds no files to paste.
func errNoClipFiles() error {
	return apierr.New(api.APIInvalid, api.ReasonNoClipFiles, "The clipboard holds no files", nil)
}

// ClipFiles puts files and folders on the system's clipboard, copied, or
// cut to be moved where they are pasted, with the files of the groups they
// lead, which another program would not know of (ADR 0083). ReasonCopyFailed when the
// clipboard did not take them: the page then keeps them itself.
func (s *FileOpsService) ClipFiles(files, dirs []int64, cut bool) error {
	k := s.core
	paths, err := k.sourcePaths(context.Background(), files, dirs)
	if err != nil {
		return err
	}
	put := c.ClipboardFiles{Paths: k.withParts(context.Background(), paths), Cut: cut}
	if err := k.Plat.SetClipboardFiles(put); err != nil {
		logger.Error("set the clipboard", "err", err)
		return apierr.CopyFailed()
	}
	k.clip.set(put)
	return nil
}

// withParts are the paths, each lead of a group followed by its parts; one
// among them already stands once.
func (k *Browser) withParts(ctx context.Context, paths []string) []string {
	parts := k.PartPaths(ctx, paths)
	if len(parts) == 0 {
		return paths
	}
	out, seen := make([]string, 0, len(paths)), map[string]bool{}
	for _, p := range paths {
		for _, f := range append([]string{p}, parts[c.PathKey(p)]...) {
			if key := c.PathKey(f); !seen[key] {
				seen[key] = true
				out = append(out, f)
			}
		}
	}
	return out
}

// Clipboard says what files the system's clipboard holds: how many,
// whether they were cut, and whether the app put them there.
func (s *FileOpsService) Clipboard() (api.ClipboardFiles, error) {
	now, err := s.core.Plat.ClipboardFiles()
	if err != nil {
		logger.Warn("read the clipboard", "err", err)
		return api.ClipboardFiles{}, nil // a clipboard another program holds open says nothing
	}
	return api.ClipboardFiles{Files: len(now.Paths), Cut: now.Cut, Own: s.core.clip.is(now)}, nil
}

// PasteFiles copies the files and folders on the system's clipboard into a
// folder, or moves them when they were cut, and returns the transfer's ID.
// A cut is pasted once: the clipboard is emptied of it, as Explorer does.
// ReasonNoClipFiles when it holds none.
func (s *FileOpsService) PasteFiles(dest int64) (int64, error) {
	k := s.core
	ctx := context.Background()
	to, err := k.Dir(ctx, dest)
	if err != nil {
		return 0, err
	}
	now, err := k.Plat.ClipboardFiles()
	if err != nil {
		logger.Error("read the clipboard", "err", err)
		return 0, errNoClipFiles()
	}
	sources := absolute(now.Paths)
	if len(sources) == 0 {
		return 0, errNoClipFiles()
	}
	op := transfer.Copy
	if now.Cut {
		op = transfer.Move
		k.clip.set(c.ClipboardFiles{})
		if err := k.Plat.SetClipboardFiles(c.ClipboardFiles{}); err != nil {
			logger.Warn("clear the clipboard", "err", err)
		}
	}
	logger.Info("paste from the clipboard", "n", len(sources), "to", to.Path, "op", op)
	return k.Transfers.Start(transfer.Request{Op: op, Sources: sources, Dest: to.Path}), nil
}

// absolute are the paths that name a place on their own, cleaned.
func absolute(paths []string) []string {
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		if filepath.IsAbs(p) {
			out = append(out, filepath.Clean(p))
		}
	}
	return out
}
