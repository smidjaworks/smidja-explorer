package conform

import (
	"bytes"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"

	"reflib/internal/extensions"
	"reflib/internal/extensions/call"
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

// previewed is a file of the first format m makes pictures of, at a path
// that is not there: a tool answers not_found, or why it has no picture.
func previewed(m extensions.Manifest) extensions.GivenFile {
	ending := ".generated"
	if m.Previews != nil && len(m.Previews.Formats) > 0 {
		ending = m.Previews.Formats[0]
	}
	f := file()
	f.Name, f.Thumbnail = id+ending, nil
	f.Path = folder + "/" + f.Name
	f.FullPath = filepath.Join(os.TempDir(), "smidja-"+call.NewID(), f.Name)
	return f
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
	case extensions.HookFilePreview:
		return extensions.FilePreviewRequest{File: previewed(m), MaxSide: extensions.PreviewSide}, nil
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
	cmds := commandsRun(m)
	if len(cmds) == 0 {
		return nil, errNothingToCall
	}
	return commandRequest(cmds[0]), nil
}

// commandsRun are the commands of m that files.command runs (no hook of
// their own).
func commandsRun(m extensions.Manifest) []extensions.Command {
	var out []extensions.Command
	for _, c := range m.Commands {
		if c.Hook == "" {
			out = append(out, c)
		}
	}
	return out
}

// commandRequest calls c as the app does for its scope (profile §5.2): a
// selection of the file; a folder of it in one batch of one; the app
// with no files.
func commandRequest(c extensions.Command) extensions.FilesCommandRequest {
	req := extensions.FilesCommandRequest{Command: c.ID, Scope: c.Scope}
	switch c.Scope {
	case extensions.ScopeFiles:
		req.Files = []extensions.GivenFile{file()}
	case extensions.ScopeFolder:
		req.Files = []extensions.GivenFile{file()}
		req.Folder = &extensions.Folder{Path: folder, Name: folder, Files: 1}
		req.Batch = &extensions.Batch{Run: call.NewID(), Index: 1, Count: 1}
	}
	return req
}

// refsOf are the refs of the files req gave.
func refsOf(req extensions.FilesCommandRequest) []int64 {
	var out []int64
	for _, f := range req.Files {
		out = append(out, f.Ref)
	}
	return out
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
