package base

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	"reflib/internal/api"
	"reflib/internal/app/apierr"
	"reflib/internal/conv"

	c "reflib/internal/contracts"
)

// The rows of files as the UI gets them, and the reads of a file and a
// folder the UI names.

// thumbVersion is the version of a file's thumbnail the row names, ""
// for none or without thumbnails (ThumbVersion).
func (k *Base) thumbVersion(f c.File) string {
	if k.ThumbVersion == nil {
		return ""
	}
	return k.ThumbVersion(f)
}

// TimeOfMs is a time in Unix milliseconds; the zero time for 0.
func TimeOfMs(ms int64) time.Time {
	if ms == 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms)
}

// Ms is t in Unix milliseconds, as the DTOs carry times; 0 for the zero time.
func Ms(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}

// shownByWebview lists the image formats the webview draws by itself. Every
// other image needs a preview made by the worker.
var shownByWebview = map[string]bool{
	".jpg": true, ".jpeg": true, ".jpe": true, ".jfif": true, ".png": true, ".gif": true,
	".webp": true, ".bmp": true, ".avif": true, ".svg": true, ".ico": true,
}

func (k *Base) FileRow(f c.File) api.FileRow {
	var drawnBy, undrawn string
	if k.Drawn != nil {
		drawnBy, undrawn = k.Drawn(f)
	}
	return api.FileRow{
		DrawnBy:    drawnBy,
		Undrawn:    undrawn,
		Tags:       []int64{},
		Suggested:  []int64{},
		ID:         int64(f.ID),
		Name:       f.Name,
		Dir:        int64(f.Dir),
		Kind:       string(f.Kind),
		Width:      f.Width,
		Height:     f.Height,
		Size:       f.Size,
		CreatedMs:  Ms(f.CreatedAt),
		ModifiedMs: Ms(f.ModifiedAt),
		Missing:    f.Missing,
		Turn:       f.Turn,
		StandIn:    f.StandIn.Source,
		ThumbV:     k.thumbVersion(f),
		AnimMs:     animMs(f),
		VideoMs:    videoMs(f),
		Previewed:  f.Kind == c.KindImage && !shownByWebview[strings.ToLower(filepath.Ext(f.Name))],
	}
}

// animMs is how long an animated image plays; 0 for any other file.
func animMs(f c.File) int64 {
	if !f.Animated() {
		return 0
	}
	return f.DurationMs
}

// videoMs is how long a video plays; 0 for any other file.
func videoMs(f c.File) int64 {
	if f.Kind != c.KindVideo {
		return 0
	}
	return f.DurationMs
}

// Dir is the folder the UI names by its ID; one the library no longer
// knows is apierr.FolderUnknown, and one hidden now apierr.NsfwHidden.
func (k *Base) Dir(ctx context.Context, id int64) (c.Dir, error) {
	d, err := k.Lib.Dir(ctx, c.DirID(id))
	if err != nil {
		return d, apierr.Store(err, apierr.FolderUnknown())
	}
	return d, k.ShownDir(d)
}

// File is the row of a file the UI names; one the library no longer knows
// is apierr.FileUnknown, and one hidden now apierr.NsfwHidden.
func (k *Base) File(ctx context.Context, id c.FileID) (c.File, error) {
	files, err := k.Lib.Files(ctx, []c.FileID{id})
	if err == nil && len(files) == 0 {
		err = c.ErrNoRow
	}
	if err != nil {
		return c.File{}, apierr.Store(err, apierr.FileUnknown())
	}
	if k.HidesFile(ctx, id) {
		return c.File{}, apierr.NsfwHidden("")
	}
	return files[0], nil
}

// ShowsHidden reports whether the settings show hidden and system files.
func (k *Base) ShowsHidden() bool { return k.Scan.ShowsHidden() }

// Rows are the rows of the files, in the order of ids. An unknown ID is
// skipped, and so is a file hidden now (HidesNsfw).
func (k *Base) Rows(ctx context.Context, ids []c.FileID) ([]api.FileRow, error) {
	files, err := k.Lib.Files(ctx, ids)
	if err != nil {
		return nil, apierr.Store(err, apierr.FileUnknown())
	}
	rows, err := k.withNsfw(ctx, conv.Map(files, k.FileRow))
	if err != nil {
		return nil, err
	}
	if err := k.withFailures(ctx, rows); err != nil {
		return nil, err
	}
	if err := k.withSequences(ctx, rows); err != nil {
		return nil, err
	}
	if err := k.withGroups(ctx, rows); err != nil {
		return nil, err
	}
	return rows, k.withTags(ctx, rows)
}

// RowsWith is rows with each row's value beside it, read from value by
// its file; an unknown file is skipped with its value.
func RowsWith[V any](ctx context.Context, k *Base, ids []c.FileID, value map[c.FileID]V) ([]api.FileRow, []V, error) {
	rows, err := k.Rows(ctx, ids)
	if err != nil {
		return nil, nil, err
	}
	return rows, conv.Map(rows, func(r api.FileRow) V { return value[c.FileID(r.ID)] }), nil
}

// RowFiles are the files of rows, in their order.
func RowFiles(rows []api.FileRow) []c.FileID {
	return conv.Map(rows, func(r api.FileRow) c.FileID { return c.FileID(r.ID) })
}

// withFailures marks the rows whose thumbnail failed for good with why.
func (k *Base) withFailures(ctx context.Context, rows []api.FileRow) error {
	failed, err := k.Lib.FailedOf(ctx, c.JobThumbnail, RowFiles(rows))
	if err != nil {
		return apierr.Store(err, apierr.FileUnknown())
	}
	for i := range rows {
		rows[i].ThumbFailed = failed[c.FileID(rows[i].ID)]
		if r := &rows[i]; r.Kind == string(c.KindVideo) && r.Undrawn == "" {
			r.Undrawn = Unframed(r.ThumbFailed)
		}
	}
	return nil
}

// Unframed is why a video has no frame (api.UndrawnNone, ...), by the code
// its thumbnail failed with; "" for a failure that may pass, and for none.
func Unframed(code string) string {
	switch code {
	case c.ErrNoPreview:
		return api.UndrawnNone
	case c.ErrDecodeFailed, c.ErrUnsupported:
		return api.UndrawnUnreadable
	}
	return ""
}

// withTags puts the IDs of the owner's tags on each row, and of the
// suggested ones for the tiles (ADR 0054).
func (k *Base) withTags(ctx context.Context, rows []api.FileRow) error {
	files := RowFiles(rows)
	on, err := k.Lib.TagsOf(ctx, files)
	if err != nil {
		return apierr.Store(err, apierr.FileUnknown())
	}
	sugg, err := k.Lib.SuggestedTagsOf(ctx, files)
	if err != nil {
		return apierr.Store(err, apierr.FileUnknown())
	}
	for i := range rows {
		id := c.FileID(rows[i].ID)
		rows[i].Tags, rows[i].Suggested = conv.Plain(on[id]), conv.Plain(sugg[id])
	}
	return nil
}

// withSequences puts each row's step of a sequence on it.
func (k *Base) withSequences(ctx context.Context, rows []api.FileRow) error {
	marks, err := k.Lib.SequenceMarks(ctx, RowFiles(rows))
	if err == nil {
		marks, err = k.shownMarks(ctx, marks)
	}
	if err != nil {
		return apierr.Store(err, apierr.FileUnknown())
	}
	for i := range rows {
		if m, ok := marks[c.FileID(rows[i].ID)]; ok && !m.Maybe { // a maybe shows only in the Sequences tab (board 126)
			rows[i].Sequence = &api.SequenceMark{
				ID: int64(m.Sequence), Name: m.Name, Step: m.Step, Steps: m.Steps, Role: string(m.Role),
				State: string(m.State), Offered: m.Offered,
			}
		}
	}
	return nil
}

// EnsureRowsIn are the IDs of the rows of the files in the folder at dir, by
// the key of their names; the folder's row is made when it has none.
func (k *Base) EnsureRowsIn(ctx context.Context, dir string) (map[string]c.FileID, error) {
	d, err := k.Lib.EnsureDir(ctx, dir)
	if err != nil {
		return nil, err
	}
	ids, err := k.Lib.QueryIDs(ctx, c.Query{Dirs: []c.DirID{d.ID}, ShowHidden: true})
	if err != nil {
		return nil, err
	}
	files, err := k.Lib.Files(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[string]c.FileID, len(files))
	for _, fl := range files {
		out[c.NameKey(fl.Name)] = fl.ID
	}
	return out, nil
}
