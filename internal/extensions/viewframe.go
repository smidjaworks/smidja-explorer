package extensions

import (
	"encoding/json"
)

// A reply that holds a view is read in two steps (ADR 0072): here its frame
// is held to the schema, then internal/extensions/blocks checks the view's
// title, how often it refreshes and each block, leaving out or mending what
// fails. So a block a newer profile has, or one value past its limit, costs
// that block and not the reply.

// The definitions of the replies that hold a view.
const (
	defView         = "view"
	defAction       = "actionReply"
	defFilesCommand = "filesCommandReply"
)

// blockStandIn is a block the schema takes, in place of a patch's: what a
// patch's block holds is for blocks.Patch to check.
var blockStandIn = json.RawMessage(`{"type":"text","text":"-"}`)

// DecodeReplyFrame is DecodeReply, but of a view in the reply, and of the
// blocks of a patch, only the frame is held to the schema. The rest of them
// is as the tool sent it, unchecked: the caller passes every view and every
// patch through blocks.Check or blocks.Patch before anything else reads it.
func DecodeReplyFrame[T any](def string, b []byte) (Reply[T], []Problem) {
	return decodeReply[T](def, b, frameOf)
}

// frameOf is a reply's ok with what blocks checks taken out of its view and
// its patch, for the schema to check what stays.
func frameOf(def string, ok json.RawMessage) json.RawMessage {
	switch def {
	case defView:
		return viewFrame(ok)
	case defAction, defFilesCommand:
		return edited(ok, func(fields map[string]json.RawMessage) {
			if v, has := fields["view"]; has {
				fields["view"] = viewFrame(v)
			}
			if p, has := fields["patch"]; has {
				fields["patch"] = patchFrame(p)
			}
		})
	}
	return ok
}

// viewFrame is a view without its blocks, its title and its refresh, each
// where it is of the right type; a field the schema lacks stays, to be
// refused.
func viewFrame(view json.RawMessage) json.RawMessage {
	return edited(view, func(fields map[string]json.RawMessage) {
		if isA[[]json.RawMessage](fields["blocks"]) {
			fields["blocks"] = json.RawMessage(`[]`)
		}
		if isA[string](fields["title"]) {
			delete(fields, "title")
		}
		if isA[int](fields["refresh"]) {
			delete(fields, "refresh")
		}
	})
}

// patchFrame is a patch with a stand-in for each block that names a type.
func patchFrame(patch json.RawMessage) json.RawMessage {
	var parts []json.RawMessage
	if json.Unmarshal(patch, &parts) != nil || parts == nil {
		return patch
	}
	for i, part := range parts {
		parts[i] = edited(part, func(fields map[string]json.RawMessage) {
			var head struct {
				Type string `json:"type"`
			}
			if json.Unmarshal(fields["block"], &head) == nil && head.Type != "" {
				fields["block"] = blockStandIn
			}
		})
	}
	return encoded(parts, patch)
}

// edited is an object's JSON after edit changed its fields; JSON that is
// not an object is left as it is, for the schema to refuse.
func edited(raw json.RawMessage, edit func(fields map[string]json.RawMessage)) json.RawMessage {
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || fields == nil {
		return raw
	}
	edit(fields)
	return encoded(fields, raw)
}

// encoded is v as JSON, or raw when it cannot be written.
func encoded(v any, raw json.RawMessage) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		return raw
	}
	return b
}

// isA says whether raw is there, not null, and reads as a T.
func isA[T any](raw json.RawMessage) bool {
	var v *T
	return len(raw) > 0 && json.Unmarshal(raw, &v) == nil && v != nil
}
