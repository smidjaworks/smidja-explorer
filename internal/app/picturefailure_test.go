package app

import (
	"os"
	"path/filepath"
	"testing"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

func TestPictureFailureSaysWhyByTheDiskFirst(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	png, tif := o.rows[0].ID, o.rows[1].ID

	why := func(id int64) string {
		t.Helper()
		got, err := o.lib.PictureFailure(id)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	if got := why(png); got != api.PictureFormat {
		t.Errorf("a PNG that reads, its thumbnail not failed: %q, want %q", got, api.PictureFormat)
	}
	if got := why(tif); got != api.PictureUnknown {
		t.Errorf("a TIFF the app previews, nothing known: %q, want %q", got, api.PictureUnknown)
	}

	if err := core.Lib.Ensure(ctx, []c.Job{{File: c.FileID(png), Kind: c.JobThumbnail}}, false); err != nil {
		t.Fatal(err)
	}
	jobs, err := core.Lib.Take(ctx, []c.JobKind{c.JobThumbnail}, 1)
	if err != nil || len(jobs) != 1 {
		t.Fatalf("taken: %+v, %v", jobs, err)
	}
	if err := core.Lib.Fail(ctx, jobs[0].ID, c.ErrDecodeFailed); err != nil {
		t.Fatal(err)
	}
	if got := why(png); got != api.PictureDamaged {
		t.Errorf("its thumbnail failed to decode: %q, want %q", got, api.PictureDamaged)
	}

	if err := os.Remove(filepath.Join(root, "a.png")); err != nil {
		t.Fatal(err)
	}
	if got := why(png); got != api.PictureGone {
		t.Errorf("deleted outside the app: %q, want %q, before the thumbnail's failure", got, api.PictureGone)
	}

	if _, err := o.lib.PictureFailure(999); code(err) != api.APINotFound {
		t.Errorf("an unknown file: %v", err)
	}
}

func TestPictureFailureOfARowThatReads(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		row  api.FileRow
		want string
	}{
		{api.FileRow{ThumbFailed: c.ErrDecodeFailed, Previewed: true}, api.PictureDamaged},
		{api.FileRow{ThumbFailed: c.ErrUnsupported, Previewed: true}, api.PictureFormat},
		{api.FileRow{ThumbFailed: c.ErrNotFound}, api.PictureGone},
		{api.FileRow{ThumbFailed: c.JobErrTimeout}, api.PictureUnknown},
		{api.FileRow{}, api.PictureFormat},
		{api.FileRow{Previewed: true}, api.PictureUnknown},
	} {
		if got := pictureFailureOf(tc.row); got != tc.want {
			t.Errorf("%+v: %q, want %q", tc.row, got, tc.want)
		}
	}
}
