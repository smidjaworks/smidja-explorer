package outside

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"reflib/internal/api"
	"reflib/internal/app/apierr"

	c "reflib/internal/contracts"
	"reflib/internal/transfer"
)

// "Save it to a folder…" (board 72), the one way an outside image stays:
// into a folder the owner picks, as a new file through the file log (ADR
// 0050), never over one. A pasted image is written as PNG; a dropped or
// chosen file is copied. And the route of the held pictures.

func errNotSavable() error {
	return apierr.New(api.APIInvalid, api.ReasonOutsideGone, "Only one image from outside the library can be saved", nil)
}

// save writes the entry's one image into a folder the owner picks; an
// empty answer when the dialog was cancelled.
func (o *Outside) save(id int64, title, name string) (api.OutsideSaved, error) {
	e, err := o.entry(id)
	if err != nil {
		return api.OutsideSaved{}, err
	}
	if !e.img.Savable {
		return api.OutsideSaved{}, errNotSavable()
	}
	if o.Pick == nil {
		return api.OutsideSaved{}, apierr.NotBuilt()
	}
	dir, err := o.Pick(title)
	if err != nil || dir == "" {
		if err != nil {
			logger.Error("folder dialog", "err", err)
		}
		return api.OutsideSaved{}, nil
	}
	ctx := o.Owner(c.BySaveImage)
	dir = c.CleanDirPath(dir)
	path, err := o.write(ctx, e, dir, name)
	if err != nil {
		return api.OutsideSaved{}, err
	}
	out := api.OutsideSaved{Path: path, Name: filepath.Base(path), Folder: dir}
	out.Dir, out.File = o.landed(ctx, dir, path)
	logger.Info("an image from outside the library saved to a folder")
	return out, nil
}

// landed lists the folder the image went to, as a transfer's does, so the
// file has its row at once and the tab becomes its Find similar (board
// 72). The folder's and the file's IDs; 0 for one that has no row.
func (o *Outside) landed(ctx context.Context, dir, path string) (folder, file int64) {
	if d, err := o.Scan.ScanDir(ctx, dir); err != nil {
		logger.Warn("listing the folder an image was saved to", "err", err)
	} else {
		folder = int64(d.ID)
	}
	at, err := o.Lib.FilesAt(ctx, []string{path})
	if err != nil || len(at) == 0 {
		logger.Warn("the saved image has no row", "err", err)
		return folder, 0
	}
	if o.HidesFile(ctx, at[0].ID) { // saved into a folder hidden now: the tab stays with the image
		return 0, 0
	}
	return folder, int64(at[0].ID)
}

// write puts the image at the first free name in dir.
func (o *Outside) write(ctx context.Context, e *outsideEntry, dir, name string) (string, error) {
	if e.png == nil {
		src := e.paths[0]
		to, err := o.freePath(ctx, dir, filepath.Base(src))
		if err != nil {
			return "", err
		}
		return to, savedError(to, o.Files.CopyFile(ctx, src, to, nil))
	}
	name = strings.TrimSpace(name)
	if o.NameError != nil {
		if err := o.NameError(name + ".png"); err != nil {
			return "", err
		}
	}
	to, err := o.freePath(ctx, dir, name+".png")
	if err != nil {
		return "", err
	}
	return to, savedError(to, o.writeNew(ctx, to, e.png))
}

// writeNew writes data as a new file at path.
func (o *Outside) writeNew(ctx context.Context, path string, data []byte) error {
	out, err := o.Files.CreateNew(ctx, path)
	if err != nil {
		return err
	}
	if _, err := out.Write(data); err != nil {
		out.Abandon()
		return err
	}
	return out.Commit()
}

// freePath is name in dir, or the first free "name (2).ext", "name (3).ext".
func (o *Outside) freePath(ctx context.Context, dir, name string) (string, error) {
	path, err := transfer.FreeName(ctx, o.Files, filepath.Join(dir, name), transfer.MaxFreeName)
	if errors.Is(err, c.ErrNameTaken) {
		return "", apierr.NameTaken(name)
	}
	return path, err
}

// savedError is what the UI is told of a write that failed.
func savedError(path string, err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, c.ErrNameTaken):
		return apierr.NameTaken(filepath.Base(path))
	case errors.Is(err, c.ErrAuditUnwritten):
		return apierr.AuditUnwritten()
	}
	return apierr.Disk(filepath.Dir(path), err)
}

// ServePicture answers /outside/<id>/<n>: a small picture of an outside
// image held, from memory.
func (o *Outside) ServePicture(w http.ResponseWriter, r *http.Request) {
	id, n, ok := outsideRoute(r.URL.Path)
	if !ok {
		http.NotFound(w, r)
		return
	}
	pic, ok := o.picture(id, n)
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/webp")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(pic)
}

// outsideRoute reads the ID and the picture's place from the route's path.
func outsideRoute(path string) (id int64, n int, ok bool) {
	parts := strings.Split(strings.TrimPrefix(path, api.RouteOutside), "/")
	if len(parts) != 2 {
		return 0, 0, false
	}
	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return 0, 0, false
	}
	n, err = strconv.Atoi(parts[1])
	return id, n, err == nil
}

// picture is the entry's small picture n, while it is held and read.
func (o *Outside) picture(id int64, n int) ([]byte, bool) {
	e, err := o.entry(id)
	if err != nil {
		return nil, false
	}
	e.read.Lock()
	defer e.read.Unlock()
	if n < 0 || n >= len(e.pics) {
		return nil, false
	}
	return e.pics[n], true
}
