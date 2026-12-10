package exttest

import (
	"encoding/json"

	"reflib/internal/extensions"
	"reflib/internal/extensions/call"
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
// profile 1, a command, a place, a component, source.find in the
// background, and the key checked.
func Manifest() extensions.Manifest {
	en := func(s string) extensions.Localised { return extensions.Localised{Text: map[string]string{"en": s}} }
	return extensions.Manifest{
		Protocol: []int{extensions.Protocol}, App: extensions.AppID, Profile: []int{extensions.Profile},
		ID: "fake", Version: "1.0.0", Name: en("Fake"), About: en("A fake extension for tests."),
		Hooks:      append([]string{call.HookSourceFind, call.HookFilesCommand, call.HookView, call.HookAction, call.HookCanvasCall}, call.Events()...),
		Events:     call.Events(),
		Commands:   []extensions.Command{{ID: "count", Scope: "files", Label: en("Count")}},
		Places:     []extensions.Place{{ID: place, In: "viewer", Title: en("Fake panel")}},
		Components: []extensions.Component{{ID: "dial", Entry: "dial/index.html"}},
		SourceFind: &extensions.SourceFind{OnDemand: true, Background: true, PerMinute: 60},
		ChecksKey:  true,
	}
}

// replies are the default ok of each hook point but the events, which are
// answered 204.
var replies = map[string]any{
	call.HookSourceFind: map[string]any{"claims": []any{map[string]any{
		"site": "example", "postURL": "https://example.org/post/1", "artist": "generated", "confidence": 0.5,
	}}},
	call.HookFilesCommand: toast("Done."),
	call.HookView: json.RawMessage(`{"id": "` + place + `", "blocks": [
		{"type": "heading", "text": "Generated"},
		{"type": "text", "text": "A fake view."}]}`),
	call.HookAction:     toast("Done."),
	call.HookCanvasCall: map[string]any{"echo": true},
}

// okBody is a reply carrying ok.
func okBody(ok any) []byte {
	b, _ := json.Marshal(map[string]any{"protocol": extensions.Protocol, "ok": ok})
	return b
}

// errorBody is a reply carrying an error with code.
func errorBody(code extensions.ErrorCode, message string) []byte {
	b, _ := json.Marshal(extensions.Reply[struct{}]{
		Protocol: extensions.Protocol, Error: &extensions.Error{Code: code, Message: message},
	})
	return b
}
