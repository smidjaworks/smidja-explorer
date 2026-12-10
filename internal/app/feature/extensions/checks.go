package extensions

import (
	"context"
	"encoding/json"
	"regexp"
	"slices"
	"strings"

	"reflib/internal/api"
	"reflib/internal/extensions/blocks"

	c "reflib/internal/contracts"
)

// Go's own checks of a press's values before an action leaves (step 4.6;
// components §3, board 198, rule 6): what the UI does not check itself, a
// required field of the form sent, a text's pattern, the tags the library
// has (a tag field without create), a folder or a file inside the
// extension's folders now. A value that fails is named by
// "<form>.<field>" with its code (api.Check*); nothing is sent then. Only
// what is checked is sent: an enabled field's value, and a press's own
// (a row's item, a chip's tag, the files ticked in the scope; components
// §3); a disabled field's, or a "<form>.<field>" the view lacks, is not.

// fieldValue is a field of a form and the value a press gave it.
type fieldValue struct {
	key   string // "<form>.<field>"
	name  string // its key in the press's values
	field blocks.FormField
	value any
	given bool
}

// valuesFiles is the key of a files block's ticked refs in a press's
// values.
const valuesFiles = "files"

// checkValues checks the values of a press against the view's forms, the
// extension's folders being scope: the codes of those that fail, and the
// values to send.
func (x *Extensions) checkValues(ctx context.Context, d *dialog, scope []c.DirID, v blocks.View, req api.ExtensionAct) (checks map[string]string, values map[string]any) {
	checks, values = map[string]string{}, map[string]any{}
	fields, submit := pressed(v, req)
	for _, fv := range fields {
		if fv.field.Disabled {
			continue
		}
		if code := x.checkField(ctx, d, scope, fv); code != "" {
			checks[fv.key] = code
		} else if fv.given {
			values[fv.name] = fv.value
		}
	}
	if submit {
		return checks, values // a submit sends its form's fields alone
	}
	for name, value := range req.Values {
		if strings.Contains(name, ".") {
			continue // a field's, taken above when the view has it
		}
		if name == valuesFiles && !x.filesIn(ctx, d, scope, value) {
			checks[name] = api.CheckOutside
			continue
		}
		values[name] = value
	}
	return checks, values
}

// pressed are the fields a press gives values of, and whether it is a
// form's submit: a submit gives its form's fields by name, any other
// press the fields it names by "<form>.<field>".
func pressed(v blocks.View, req api.ExtensionAct) ([]fieldValue, bool) {
	forms := blocks.Forms(v.Blocks)
	for _, f := range forms {
		if f.Submit != nil && f.Submit.ID == req.Action {
			return formValues(f, req, true), true
		}
	}
	var out []fieldValue
	for _, f := range forms {
		out = append(out, formValues(f, req, false)...)
	}
	return out, false
}

// formValues are a form's fields with the values a press gave them: all
// of them for its submit, else those it names.
func formValues(f *blocks.Form, req api.ExtensionAct, submit bool) []fieldValue {
	var out []fieldValue
	for _, field := range f.Fields {
		key := f.ID + "." + field.Name
		name := key
		if submit {
			name = field.Name
		}
		value, given := req.Values[name]
		if given || submit {
			out = append(out, fieldValue{key: key, name: name, field: field, value: value, given: given})
		}
	}
	return out
}

// filesIn checks that a press's files, refs, are shown and inside scope.
func (x *Extensions) filesIn(ctx context.Context, d *dialog, scope []c.DirID, v any) bool {
	list, ok := v.([]any)
	if !ok || x.RefsIn == nil {
		return false
	}
	refs := make([]c.FileID, 0, len(list))
	for _, r := range list {
		n, ok := r.(float64)
		if !ok {
			return false
		}
		refs = append(refs, c.FileID(n))
	}
	_, in, err := x.RefsIn(ctx, scope, refs)
	if err != nil {
		logger.Error("read the files of an extension's press", "extension", d.ext, "err", err)
		return false
	}
	return !slices.ContainsFunc(refs, func(r c.FileID) bool { return !in[r] })
}

// checkField is why a field's value cannot be sent, "" when it can.
func (x *Extensions) checkField(ctx context.Context, d *dialog, scope []c.DirID, fv fieldValue) string {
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
		return x.checkFolder(ctx, d, scope, fv.value)
	case "file":
		return x.checkFileRef(ctx, d, scope, fv.value)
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
func (x *Extensions) checkFolder(ctx context.Context, d *dialog, scope []c.DirID, v any) string {
	path, ok := v.(string)
	if !ok || x.FolderIn == nil {
		return api.CheckOutside
	}
	in, err := x.FolderIn(ctx, scope, path)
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
func (x *Extensions) checkFileRef(ctx context.Context, d *dialog, scope []c.DirID, v any) string {
	n, ok := v.(float64)
	if !ok || x.RefsIn == nil {
		return api.CheckOutside
	}
	ref := c.FileID(n)
	_, in, err := x.RefsIn(ctx, scope, []c.FileID{ref})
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
