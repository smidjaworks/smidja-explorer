package extensions

// Handshake names the handshake (GET /extension) where hook points are
// named: a call's time, the call log, a fake's script.
const Handshake = "extension"

// The hook points of profile 1, by name (docs/design/extensions/hooks.md).
const (
	HookSourceFind   = "source.find"
	HookFilePreview  = "file.preview"
	HookFilesCommand = "files.command"
	HookView         = "view"
	HookAction       = "action"
	HookCanvasCall   = "canvas.call"
)

// The six events of profile 1, each a hook point answered 204.
const (
	EventFilesAdded        = "files.added"
	EventFilesChanged      = "files.changed"
	EventFilesMoved        = "files.moved"
	EventFilesRemoved      = "files.removed"
	EventTagsChanged       = "tags.changed"
	EventVocabularyChanged = "vocabulary.changed"
)

// eventPermission is the permission each event needs (profile §5.3).
var eventPermission = map[string]string{
	EventFilesAdded:        PermEventsFiles,
	EventFilesChanged:      PermEventsFiles,
	EventFilesMoved:        PermEventsFiles,
	EventFilesRemoved:      PermEventsFiles,
	EventTagsChanged:       PermEventsTags,
	EventVocabularyChanged: PermEventsTags,
}

// hookPermission is the permission a hook point needs, beyond the events.
var hookPermission = map[string]string{
	HookSourceFind:   PermClaim,
	HookFilePreview:  PermPath,
	HookFilesCommand: PermCommand,
}

// Events are profile 1's events, in a fixed order.
func Events() []string {
	return []string{
		EventFilesAdded, EventFilesChanged, EventFilesMoved, EventFilesRemoved,
		EventTagsChanged, EventVocabularyChanged,
	}
}

// IsEvent says whether hook is one of profile 1's events.
func IsEvent(hook string) bool {
	_, ok := eventPermission[hook]
	return ok
}

// EventPermission is the permission event needs; false when event is not
// one of profile 1's.
func EventPermission(event string) (string, bool) {
	p, ok := eventPermission[event]
	return p, ok
}
