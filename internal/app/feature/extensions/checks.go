package extensions

import (
	"context"
	"encoding/json"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"reflib/internal/api"
	"reflib/internal/extensions/blocks"

	c "reflib/internal/contracts"
)

// Go's own checks of a press's values before an action leaves (step 4.6;
// components §3, §8, board 198, rule 6): a required field of the form sent,
// the limits a field states (its numbers, its length, its options, its most
// tags; the UI checks these too, as they are typed), and what the UI cannot
// check: a text's pattern, the tags the library has (a tag field without
// create), a folder or a file inside the extension's folders now. A value that fails is named by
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
// extension's folders being scope: the codes of those that fail, the
// values to send, and the files those name.
func (x *Extensions) checkValues(ctx context.Context, d *dialog, scope []c.DirID, v blocks.View, req api.ExtensionAct) (checks map[string]string, values map[string]any, named []c.FileID) {
	checks, values = map[string]string{}, map[string]any{}
	ck := &pressCheck{x: x, ctx: ctx, d: d, scope: scope, tags: x.tagsKnown(ctx)}
	fields, submit := pressed(v, req)
	for _, fv := range fields {
		if fv.field.Disabled {
			continue
		}
		if code := ck.field(fv); code != "" {
			checks[fv.key] = code
		} else if fv.given {
			values[fv.name] = fv.value
		}
	}
	if submit {
		return checks, values, ck.named // a submit sends its form's fields alone
	}
	for name, value := range req.Values {
		if strings.Contains(name, ".") {
			continue // a field's, taken above when the view has it
		}
		if name == valuesFiles && !ck.filesIn(value) {
			checks[name] = api.CheckOutside
			continue
		}
		values[name] = value
	}
	return checks, values, ck.named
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

// pressCheck is what one press's values are checked with: the dialog, the
// extension's folders now, the library's tags read once for the press.
type pressCheck struct {
	x     *Extensions
	ctx   context.Context
	d     *dialog
	scope []c.DirID
	tags  func(names []string) map[string]bool
	named []c.FileID // the files the values name
}

// fileID is a value as a file's ID: a whole number from 1, as JSON holds
// one exactly; false for any other value.
func fileID(v any) (c.FileID, bool) {
	n, ok := v.(float64)
	if !ok || n < 1 || n != math.Trunc(n) || n > 1<<53 {
		return 0, false
	}
	return c.FileID(n), true
}

// filesIn checks that a press's files, refs, are shown and inside scope.
func (ck *pressCheck) filesIn(v any) bool {
	list, ok := v.([]any)
	if !ok || ck.x.RefsIn == nil {
		return false
	}
	refs := make([]c.FileID, 0, len(list))
	for _, r := range list {
		id, ok := fileID(r)
		if !ok {
			return false
		}
		refs = append(refs, id)
	}
	_, in, err := ck.x.RefsIn(ck.ctx, ck.scope, refs)
	if err != nil {
		logger.Error("read the files of an extension's press", "extension", ck.d.ext, "err", err)
		return false
	}
	ck.named = append(ck.named, refs...)
	return !slices.ContainsFunc(refs, func(r c.FileID) bool { return !in[r] })
}

// field is why a field's value cannot be sent, "" when it can.
func (ck *pressCheck) field(fv fieldValue) string {
	if empty(fv.value) {
		if fv.field.Required && fv.field.Kind != "checkbox" && fv.field.Kind != "switch" {
			return api.CheckRequired
		}
		return ""
	}
	switch fv.field.Kind {
	case "text", "textarea":
		return checkText(ck.d.ext, fv.field, fv.value)
	case "number", "slider":
		return checkNumber(fv.field, fv.value)
	case "select", "segmented":
		return checkOption(fv.field, fv.value)
	case "checkbox", "switch":
		if _, ok := fv.value.(bool); !ok {
			return api.CheckRequired
		}
	case "tag":
		return ck.knownTags(fv.field, fv.value)
	case "folder":
		return ck.folder(fv.value)
	case "file":
		return ck.fileRef(fv.value)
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

// checkText checks a text's length, in characters, and its pattern; what
// is no text gives the field nothing.
func checkText(ext string, f blocks.FormField, v any) string {
	s, ok := v.(string)
	switch {
	case !ok:
		return api.CheckRequired
	case f.MaxLength > 0 && utf8.RuneCountInString(s) > f.MaxLength:
		return api.CheckLength
	}
	return checkPattern(ext, f.Pattern, s)
}

// onStep is how far from a whole number of steps a number may lie: a step
// of 0.1 is none exactly.
const onStep = 1e-9

// checkNumber checks a number against its field's min, max and step, the
// steps counted from min (or 0), as the UI does.
func checkNumber(f blocks.FormField, v any) string {
	n, ok := v.(float64)
	if !ok || math.IsNaN(n) || math.IsInf(n, 0) {
		return api.CheckNumber
	}
	if (f.Min != nil && n < *f.Min) || (f.Max != nil && n > *f.Max) {
		return api.CheckRange
	}
	if f.Step == nil || *f.Step <= 0 {
		return ""
	}
	from := 0.0
	if f.Min != nil {
		from = *f.Min
	}
	if steps := (n - from) / *f.Step; math.Abs(steps-math.Round(steps)) >= onStep {
		return api.CheckStep
	}
	return ""
}

// checkOption checks that a value is one of its field's options.
func checkOption(f blocks.FormField, v any) string {
	s, ok := v.(string)
	if !ok || !slices.ContainsFunc(f.Options, func(o blocks.Option) bool { return o.Value == s }) {
		return api.CheckOption
	}
	return ""
}

// checkPattern checks a text against its pattern, the whole text, as RE2.
// A pattern Go cannot read never gets here: the view's check dropped it and
// said so (blocks).
func checkPattern(ext, pattern, s string) string {
	if pattern == "" {
		return ""
	}
	re, err := regexp.Compile(`^(?:` + pattern + `)$`)
	if err != nil {
		logger.Info("a field's pattern is not checked by Go: not RE2", "extension", ext, "pattern", pattern, "err", err)
		return ""
	}
	if re.MatchString(s) {
		return ""
	}
	return api.CheckPattern
}

// knownTags checks that a tag field names no more tags than it may, and
// tags the library has, unless it may make new ones.
func (ck *pressCheck) knownTags(field blocks.FormField, v any) string {
	var names []string
	if b, err := json.Marshal(v); err != nil || json.Unmarshal(b, &names) != nil {
		return api.CheckUnknownTag
	}
	most := blocks.MaxTags
	if field.Max != nil {
		most = min(most, int(*field.Max))
	}
	if len(names) > most {
		return api.CheckTags
	}
	if field.Create {
		return ""
	}
	for _, known := range ck.tags(names) {
		if !known {
			return api.CheckUnknownTag
		}
	}
	return ""
}

// folder checks that a folder is one the extension may see, as its chooser
// lists them.
func (ck *pressCheck) folder(v any) string {
	path, ok := v.(string)
	if !ok || ck.x.FolderIn == nil {
		return api.CheckOutside
	}
	in, err := ck.x.FolderIn(ck.ctx, ck.scope, path)
	if err != nil {
		logger.Error("read a folder of an extension's form", "extension", ck.d.ext, "err", err)
	}
	if !in {
		return api.CheckOutside
	}
	return ""
}

// fileRef checks that a file is one the extension may be given, as its
// chooser lists them.
func (ck *pressCheck) fileRef(v any) string {
	ref, ok := fileID(v)
	if !ok || ck.x.MayGive == nil {
		return api.CheckOutside
	}
	may, err := ck.x.MayGive(ck.ctx, ck.scope, []c.FileID{ref})
	if err != nil {
		logger.Error("read a file of an extension's form", "extension", ck.d.ext, "err", err)
	}
	if !may[ref] {
		return api.CheckOutside
	}
	ck.named = append(ck.named, ref)
	return ""
}
