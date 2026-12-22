package exchanges

import (
	"context"
	"path/filepath"
	"strings"

	"reflib/internal/app/base"
	"reflib/internal/exchange"
	"reflib/internal/exchange/facts"

	c "reflib/internal/contracts"
)

// The owner's own descriptions and the pins of an export (C18, ADR 0046
// §4, §5). A description goes where the file has none, as a note does. A
// pin goes after the pins here, unless its target has one: its path is
// found again below the folder chosen for its root, or kept as it was. One
// whose target is not on this computer is pinned all the same, as away, so
// the owner can point it at another folder; one below a folder left out of
// the import is left out with it.

// ownWords is the owner's own description of a line; a model's, or none,
// is left out.
func ownWords(d *exchange.Description) c.OwnCaption {
	if d == nil || d.By != facts.ByOwner {
		return c.OwnCaption{}
	}
	return c.OwnCaption{Text: strings.TrimSpace(d.Text), At: base.TimeOfMs(d.At)}
}

// describedIn tells the files of a chunk that brought a description.
func (k *Exchanges) describedIn(chunk []c.ImportFile) {
	var files []c.FileID
	for _, in := range chunk {
		if in.Own.Text != "" {
			files = append(files, in.File)
		}
	}
	if k.Described != nil && len(files) > 0 {
		k.Described(files...)
	}
}

// settlePins pins what the export had pinned. The rest of an import adds
// none, and the step of undo does not hold them: a pin is taken off in the
// sidebar.
func (k *Exchanges) settlePins(ctx context.Context, w *importWriter) error {
	if w.run.job.header.Rest || k.AddPins == nil {
		return nil
	}
	var pins []c.Pin
	for _, line := range w.run.vocab.pins {
		kind := c.PinKind(line.Kind)
		if kind != c.PinDir && kind != c.PinFile {
			continue // a kind this version does not know
		}
		path, err := k.pinHere(ctx, w, kind, line)
		if err != nil {
			return err
		}
		if !filepath.IsAbs(path) {
			w.result.PinsLeftOut++
			continue
		}
		pins = append(pins, c.Pin{Kind: kind, Path: path, Label: line.Label, Icon: line.Icon, Tint: line.Tint})
	}
	if len(pins) == 0 {
		return nil
	}
	var err error
	w.result.PinsAdded, w.result.PinsAway, err = k.AddPins(ctx, pins)
	return err
}

// pinHere is where a pin's target is here: a file matched by its content
// where that file is, anything else below the folder chosen for its root;
// "" below a folder left out.
func (k *Exchanges) pinHere(ctx context.Context, w *importWriter, kind c.PinKind, line exchange.Pin) (string, error) {
	if id, ok := w.keyHere[lineKey(line.Root, line.Path)]; ok && kind == c.PinFile {
		return k.Lib.Path(ctx, id)
	}
	return w.run.job.folderHere(line.Root, line.Path), nil
}
