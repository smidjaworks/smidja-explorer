package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

// "Save it to a folder…" (board 72), the one way an outside image stays:
// into a folder the owner picks, as a new file through the file log (ADR
// 0050), never over one. A pasted image is written as PNG; a dropped or
// chosen file is copied. And the route of the held pictures.

func errNotSavable() error {
	return fail(api.APIInvalid, api.ReasonOutsideGone, "Only one image from outside the library can be saved", nil)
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
	if o.core.Pick == nil {
		return api.OutsideSaved{}, errNotBuilt()
	}
	dir, err := o.core.Pick(title)
	if err != nil || dir == "" {
		if err != nil {
			log.Printf("find similar: folder dialog: %v", err)
		}
		return api.OutsideSaved{}, nil
	}
	ctx := owner(c.BySaveImage)
	dir = c.CleanDirPath(dir)
	path, err := o.write(ctx, e, dir, name)
	if err != nil {
		return api.OutsideSaved{}, err
	}
	out := api.OutsideSaved{Path: path, Name: filepath.Base(path), Folder: dir}
	if d, err := o.core.Lib.DirByPath(ctx, dir); err == nil {
		out.Dir = int64(d.ID)
	}
	log.Print("find similar: an image from outside the library saved to a folder")
	return out, nil
}

// write puts the image at the first free name in dir.
func (o *Outside) write(ctx context.Context, e *outsideEntry, dir, name string) (string, error) {
	if e.png == nil {
		src := e.paths[0]
		to, err := o.freePath(ctx, dir, filepath.Base(src))
		if err != nil {
			return "", err
		}
		return to, savedError(to, o.core.Files.CopyFile(ctx, src, to, nil))
	}
	name = strings.TrimSpace(name)
	if err := o.core.nameError(name + ".png"); err != nil {
		return "", err
	}
	to, err := o.freePath(ctx, dir, name+".png")
	if err != nil {
		return "", err
	}
	return to, savedError(to, o.writeNew(ctx, to, e.png))
}

// writeNew writes data as a new file at path.
func (o *Outside) writeNew(ctx context.Context, path string, data []byte) error {
	out, err := o.core.Files.CreateNew(ctx, path)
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
	ext := filepath.Ext(name)
	stem := strings.TrimSuffix(name, ext)
	for n := 1; n <= maxFreeName; n++ {
		try := name
		if n > 1 {
			try = fmt.Sprintf("%s (%d)%s", stem, n, ext)
		}
		path := filepath.Join(dir, try)
		_, err := o.core.Files.Stat(ctx, path)
		if errors.Is(err, fs.ErrNotExist) {
			return path, nil
		}
		if err != nil {
			return "", err
		}
	}
	return "", fail(api.APIInvalid, api.ReasonNameTaken, "A file has this name already", map[string]string{"name": name})
}

// savedError is what the UI is told of a write that failed.
func savedError(path string, err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, c.ErrNameTaken):
		return fail(api.APIInvalid, api.ReasonNameTaken, "A file has this name already", map[string]string{"name": filepath.Base(path)})
	case errors.Is(err, c.ErrAuditUnwritten):
		return errAuditUnwritten()
	}
	return diskError(filepath.Dir(path), err)
}

// serveOutside answers /outside/<id>/<n>: a small picture of an outside
// image held, from memory.
func (k *Core) serveOutside(w http.ResponseWriter, r *http.Request) {
	id, n, ok := outsideRoute(r.URL.Path)
	if !ok || k.Outside == nil {
		http.NotFound(w, r)
		return
	}
	pic, ok := k.Outside.picture(id, n)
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
