package conform

import (
	"bytes"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"

	"reflib/internal/extensions"
)

// The generated data's names.
const (
	folder = "Generated"
	tag    = "generated"
	id     = "conformance"
	fileA  = folder + "/a.png"
)

// errNothingToCall is a hook point the manifest serves without what a
// request to it names (a command, a place, a component).
var errNothingToCall = errors.New("the manifest serves it but names nothing to call it with")

// file is the generated file every request gives.
func file() extensions.GivenFile {
	return extensions.GivenFile{
		Ref: 1, Path: folder + "/" + id + ".png", Name: id + ".png", Folder: folder,
		Kind: "image", Size: 1024, Width: 16, Height: 16, Tags: []string{tag},
		Thumbnail: &extensions.Picture{MIME: "image/png", Width: 16, Height: 16, Data: thumbnail()},
	}
}

// thumbnail is a 16 px grey square as PNG.
func thumbnail() []byte {
	img := image.NewGray(image.Rect(0, 0, 16, 16))
	for i := range img.Pix {
		img.Pix[i] = color.Gray{Y: uint8(i * 3)}.Y
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

// data is the request of hook built from m, or errNothingToCall.
func data(m extensions.Manifest, hook string) (any, error) {
	switch hook {
	case extensions.HookSourceFind:
		return extensions.SourceFindRequest{File: file(), Reason: "asked"}, nil
	case extensions.HookFilesCommand:
		return commandData(m)
	case extensions.HookView:
		if len(m.Places) == 0 {
			return nil, errNothingToCall
		}
		return viewData(m.Places[0]), nil
	case extensions.HookAction:
		if len(m.Places) == 0 {
			return nil, errNothingToCall
		}
		return map[string]any{"place": m.Places[0].ID, "view": id, "action": id, "refs": []int64{1}}, nil
	case extensions.HookCanvasCall:
		if len(m.Components) == 0 {
			return nil, errNothingToCall
		}
		return map[string]any{"component": m.Components[0].ID, "name": id, "payload": map[string]any{}}, nil
	}
	return batch(hook, 1), nil
}

// commandData calls the first command that files.command runs.
func commandData(m extensions.Manifest) (any, error) {
	for _, c := range m.Commands {
		if c.Hook != "" {
			continue
		}
		d := map[string]any{"command": c.ID, "scope": c.Scope}
		switch c.Scope {
		case "files":
			d["files"] = []extensions.GivenFile{file()}
		case "folder":
			d["folder"] = extensions.Folder{Path: folder, Name: folder, Files: 1}
		}
		return d, nil
	}
	return nil, errNothingToCall
}

// viewData shows place, with the file when it is in the viewer.
func viewData(p extensions.Place) map[string]any {
	d := map[string]any{"place": p.ID, "why": "shown", "width": 400, "theme": "light"}
	if p.In == "viewer" {
		d["file"] = file()
	}
	return d
}

// batch is a batch of event numbered seq, with one change.
func batch(event string, seq int) map[string]any {
	return map[string]any{"event": event, "seq": seq, "reset": false, "by": "owner", "changes": []any{change(event)}}
}

// reset is a reset of event numbered seq.
func reset(event string, seq int) map[string]any {
	return map[string]any{"event": event, "seq": seq, "reset": true, "by": "owner"}
}

// changes are a generated change of each event, as JSON.
var changes = map[string]string{
	extensions.EventFilesMoved:        `{"ref": 1, "from": "` + fileA + `", "to": "` + folder + `/b.png"}`,
	extensions.EventFilesRemoved:      `{"ref": 1, "path": "` + fileA + `", "trashed": true}`,
	extensions.EventTagsChanged:       `{"ref": 1, "added": ["` + tag + `"], "removed": []}`,
	extensions.EventVocabularyChanged: `{"kind": "made", "tag": "` + tag + `"}`,
}

// change is one generated change of event.
func change(event string) json.RawMessage {
	if c, ok := changes[event]; ok {
		return json.RawMessage(c)
	}
	return json.RawMessage(`{"ref": 1, "path": "` + fileA + `"}`)
}
