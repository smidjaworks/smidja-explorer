package app

import (
	"context"
	"log"
	"strconv"

	"reflib/internal/standin"
)

// settingSwept is the prefix of an extension's setting: the version of the
// stand-in adapter its files were last read again for (ADR 0056).
const settingSwept = "standins.swept."

// SweepStandIns has the files of each extension whose stand-in adapter is
// newer than the one last swept for read again, once per adapter version
// (ADR 0056): their failed thumbnail and describe jobs go back, and they
// are marked unread, so the backlog makes their probe and thumbnails again
// from the scan that follows. The first time an extension has an adapter,
// what the models said of its files before is dropped too: the worker read
// some of them as their tiny thumbnail, or misread them. Run at the start,
// before the library folders are scanned.
func (k *Core) SweepStandIns(ctx context.Context) error {
	for _, a := range standin.Adapters() {
		for _, ext := range a.Extensions() {
			if err := k.sweepExt(ctx, ext, a.Version()); err != nil {
				return err
			}
		}
	}
	return nil
}

// sweepExt reads the files of one extension again for adapter version
// version, unless it was done.
func (k *Core) sweepExt(ctx context.Context, ext string, version int) error {
	swept, err := k.sweptVersion(ctx, ext)
	if err != nil || swept >= version {
		return err
	}
	exts := []string{ext}
	if swept == 0 {
		n, err := k.Lib.DropDescribedByExtension(ctx, exts)
		if err != nil {
			return err
		}
		if n > 0 {
			log.Printf("stand-ins: what the models said of %d .%s files before the adapter was dropped", n, ext)
		}
	}
	n, err := k.Lib.RetryFailedByExtension(ctx, exts)
	if err != nil {
		return err
	}
	log.Printf("stand-ins: .%s files read again for adapter version %d, %d failed jobs back", ext, version, n)
	return k.Lib.PutSetting(ctx, settingSwept+ext, strconv.Itoa(version))
}

// sweptVersion is the adapter version an extension was last swept for, 0
// for none.
func (k *Core) sweptVersion(ctx context.Context, ext string) (int, error) {
	raw, ok, err := k.Lib.Setting(ctx, settingSwept+ext)
	if err != nil || !ok {
		return 0, err
	}
	v, _ := strconv.Atoi(raw) // a setting that does not read is 0: swept again
	return v, nil
}
