package exttest

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"

	"reflib/internal/extensions"
)

// place is the fake's place.
const place = "panel"

// toast is a reply's toast.
func toast(text string) map[string]any {
	return map[string]any{"toast": map[string]string{"text": text}}
}

// DefaultKey is the key the fake refuses another one than, as its manifest
// says (checksKey).
const DefaultKey = "fake-key"

// Manifest is the fake's default manifest: every hook point and event of
// profile 1 but file.preview (Previewer), a command, a place, a component, source.find in the
// background, and the key checked.
func Manifest() extensions.Manifest {
	en := func(s string) extensions.Localised { return extensions.Localised{Text: map[string]string{"en": s}} }
	return extensions.Manifest{
		Protocol: []int{extensions.Protocol}, App: extensions.AppID, Profile: []int{extensions.Profile},
		ID: "fake", Version: "1.0.0", Name: en("Fake"), About: en("A fake extension for tests."),
		Hooks:      append([]string{extensions.HookSourceFind, extensions.HookFilesCommand, extensions.HookView, extensions.HookAction, extensions.HookCanvasCall}, extensions.Events()...),
		Events:     extensions.Events(),
		Commands:   []extensions.Command{{ID: "count", Scope: "files", Label: en("Count")}},
		Places:     []extensions.Place{{ID: place, In: "viewer", Title: en("Fake panel")}},
		Components: []extensions.Component{{ID: "dial", Entry: "dial/index.html"}},
		SourceFind: &extensions.SourceFind{OnDemand: true, Background: true, PerMinute: 60},
		ChecksKey:  true,
	}
}

// Previewer is the manifest of a fake that makes the pictures of
// PreviewFormat and serves nothing else.
func Previewer() extensions.Manifest {
	m := Manifest()
	m.Hooks, m.Events, m.Commands, m.Places, m.Components, m.SourceFind = []string{extensions.HookFilePreview}, nil, nil, nil, nil, nil
	m.Permissions = []string{extensions.PermFacts, extensions.PermPath}
	m.Previews = &extensions.Previews{Version: 1, Formats: []string{PreviewFormat}}
	return m
}

// replies are the default ok of each hook point but the events, which are
// answered 204.
var replies = map[string]any{
	extensions.HookSourceFind: map[string]any{"claims": []any{map[string]any{
		"site": "example", "postURL": "https://example.org/post/1", "artist": "generated", "confidence": 0.5,
	}}},
	extensions.HookFilePreview:  Preview(2, 1),
	extensions.HookFilesCommand: toast("Done."),
	extensions.HookView: json.RawMessage(`{"id": "` + place + `", "blocks": [
		{"type": "heading", "text": "Generated"},
		{"type": "text", "text": "A fake view."}]}`),
	extensions.HookAction:     toast("Done."),
	extensions.HookCanvasCall: map[string]any{"echo": true},
}

// PreviewFormat is the format the fake makes the pictures of.
const PreviewFormat = ".fake"

// Preview is file.preview's ok with a grey picture of w x h.
func Preview(w, h int) extensions.FilePreviewReply {
	var b bytes.Buffer
	_ = png.Encode(&b, image.NewGray(image.Rect(0, 0, w, h)))
	return extensions.FilePreviewReply{
		Picture: &extensions.Picture{MIME: "image/png", Width: w, Height: h, Data: b.Bytes()},
	}
}

// okBody is a reply carrying ok.
func okBody(ok any) []byte {
	b, _ := json.Marshal(OK(ok))
	return b
}

// OK is a reply carrying ok, to be written as JSON.
func OK(ok any) map[string]any {
	return map[string]any{"protocol": extensions.Protocol, "ok": ok}
}

// FailureMessage is the message of a Failure.
const FailureMessage = "said by the tool"

// Failure is a reply carrying the tool's error with code, to be written as
// JSON; a retryAfter above 0 asks for a retry after that many seconds.
func Failure(code extensions.ErrorCode, retryAfter int) map[string]any {
	e := map[string]any{"code": code, "message": FailureMessage}
	if retryAfter > 0 {
		e["retryAfter"] = retryAfter
	}
	return map[string]any{"protocol": extensions.Protocol, "error": e}
}

// errorBody is a reply carrying an error with code.
func errorBody(code extensions.ErrorCode, message string) []byte {
	b, _ := json.Marshal(extensions.Reply[struct{}]{
		Protocol: extensions.Protocol, Error: &extensions.Error{Code: code, Message: message},
	})
	return b
}
