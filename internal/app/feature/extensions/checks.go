package extensions

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"reflib/internal/api"
	"reflib/internal/extensions/blocks"

	c "reflib/internal/contracts"
)

// Go's own checks of a press's values before an action leaves (step 4.6;
// components §3, board 198, rule 6): what the UI does not check itself, a
// required field of the form sent, a text's pattern, the tags the library
// has (a tag field without create), a folder or a file inside the
// extension's folders. A value that fails is named by "<form>.<field>"
// with its code (api.Check*); nothing is sent then.

// fieldValue is a field of a form and the value a press gave it.
type fieldValue struct {
	key   string // "<form>.<field>"
	field blocks.FormField
	value any
	given bool
}

// checkValues checks the values of a press against the view's forms.
func (x *Extensions) checkValues(ctx context.Context, d *dialog, v blocks.View, req api.ExtensionAct) map[string]string {
	out := map[string]string{}
	for _, fv := range pressed(v, req) {
		if fv.field.Disabled {
			continue
		}
		if code := x.checkField(ctx, d, fv); code != "" {
			out[fv.key] = code
		}
	}
	return out
}

// pressed are the fields a press gives values of: a form's submit gives
// its fields by name, any other press the fields it names by
// "<form>.<field>".
func pressed(v blocks.View, req api.ExtensionAct) []fieldValue {
	var out []fieldValue
	for _, f := range blocks.Forms(v.Blocks) {
		submit := f.Submit != nil && f.Submit.ID == req.Action
		for _, field := range f.Fields {
			key := f.ID + "." + field.Name
			name := key
			if submit {
				name = field.Name
			}
			value, given := req.Values[name]
			if given || submit {
				out = append(out, fieldValue{key: key, field: field, value: value, given: given})
			}
		}
	}
	return out
}

// checkField is why a field's value cannot be sent, "" when it can.
func (x *Extensions) checkField(ctx context.Context, d *dialog, fv fieldValue) string {
	if empty(fv.value) {
		if fv.field.Required && fv.field.Kind != "checkbox" && fv.field.Kind != "switch" {
			return api.CheckRequired
		}
		return ""
	}
	switch fv.field.Kind {
	case "text", "textarea":
		return checkPattern(fv.field.Pattern, fv.value)
	case "tag":
		return x.checkTags(ctx, fv.field, fv.value)
	case "folder":
		return x.checkFolder(ctx, d, fv.value)
	case "file":
		return x.checkFileRef(ctx, d, fv.value)
	}
	return ""
}

// empty says whether a value says nothing: none, no text, no names.
func empty(v any) bool {
	switch t := v.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(t) == ""
	case []any:
		return len(t) == 0
	}
	return false
}

// checkPattern checks a text against its pattern, the whole text.
func checkPattern(pattern string, v any) string {
	s, ok := v.(string)
	if pattern == "" || !ok {
		return ""
	}
	re, err := regexp.Compile(`^(?:` + pattern + `)$`)
	if err != nil || re.MatchString(s) {
		return ""
	}
	return api.CheckPattern
}

// checkTags checks that a tag field names tags the library has, unless it
// may make new ones.
func (x *Extensions) checkTags(ctx context.Context, field blocks.FormField, v any) string {
	if field.Create {
		return ""
	}
	var names []string
	if b, err := json.Marshal(v); err != nil || json.Unmarshal(b, &names) != nil {
		return api.CheckUnknownTag
	}
	for _, known := range x.tagsKnown(ctx)(names) {
		if !known {
			return api.CheckUnknownTag
		}
	}
	return ""
}

// checkFolder checks that a folder lies inside the extension's folders.
func (x *Extensions) checkFolder(ctx context.Context, d *dialog, v any) string {
	path, ok := v.(string)
	if !ok || x.FolderIn == nil {
		return api.CheckOutside
	}
	in, err := x.FolderIn(ctx, d.scope, path)
	if err != nil {
		logger.Error("read a folder of an extension's form", "extension", d.ext, "err", err)
	}
	if !in {
		return api.CheckOutside
	}
	return ""
}

// checkFileRef checks that a file is shown and inside the extension's
// folders.
func (x *Extensions) checkFileRef(ctx context.Context, d *dialog, v any) string {
	n, ok := v.(float64)
	if !ok || x.RefsIn == nil {
		return api.CheckOutside
	}
	ref := c.FileID(n)
	_, in, err := x.RefsIn(ctx, d.scope, []c.FileID{ref})
	if err != nil {
		logger.Error("read a file of an extension's form", "extension", d.ext, "err", err)
	}
	if !in[ref] {
		return api.CheckOutside
	}
	return ""
}

// labelOf is the label of the item whose action is id, for the step of
// undo of its writes; the id itself when no item says one (a row's
// choose).
func labelOf(v blocks.View, id string) string {
	b, err := json.Marshal(v.Blocks)
	if err != nil {
		return id
	}
	var tree any
	if json.Unmarshal(b, &tree) != nil {
		return id
	}
	if label := findLabel(tree, id); label != "" {
		return label
	}
	return id
}

// findLabel walks a view's JSON for an object with the id and a label.
func findLabel(node any, id string) string {
	switch t := node.(type) {
	case map[string]any:
		if t["id"] == id {
			if label, ok := t["label"].(string); ok && label != "" {
				return label
			}
		}
		for _, child := range t {
			if label := findLabel(child, id); label != "" {
				return label
			}
		}
	case []any:
		for _, child := range t {
			if label := findLabel(child, id); label != "" {
				return label
			}
		}
	}
	return ""
}
