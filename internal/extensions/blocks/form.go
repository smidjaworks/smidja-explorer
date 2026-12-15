package blocks

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// fieldKinds check a form field of each kind, its settings and its value;
// false leaves the field out.
var fieldKinds = map[string]func(c *checker, p string, f *FormField) bool{
	kindText: textField, kindTextarea: textField,
	kindNumber: numberField, "slider": numberField,
	"select": choiceField, "segmented": choiceField,
	"checkbox": boolField, "switch": boolField,
	"tag": tagField, "folder": folderField, "file": fileField,
}

func checkForm(c *checker, p string, raw json.RawMessage, _ int) Block {
	b, ok := decode[Form](c, p, raw)
	if !ok || !c.id(p+".id", b.ID) {
		return nil
	}
	b.Fields = cut(c, p+".fields", b.Fields, 30)
	once := c.unique()
	b.Fields = keep(b.Fields, func(i int, f *FormField) bool {
		ip := at(p+".fields", i)
		return c.formField(ip, f) && once(ip+".name", f.Name)
	})
	if len(b.Fields) == 0 {
		c.problem(p+".fields", "nothing left; left out")
		return nil
	}
	b.Submit = c.oneAction(p+".submit", b.Submit)
	b.Cancel = c.oneAction(p+".cancel", b.Cancel)
	return &b
}

// pickNames are what a press sends of the view's ticks (values.files and
// values.items): no field of a form may take one, or the submit would send
// two values under the one name.
var pickNames = []string{"files", "items"}

// formField checks a field's name, kind and words, then what its kind needs.
func (c *checker) formField(p string, f *FormField) bool {
	if !c.id(p+".name", f.Name) {
		return false
	}
	if slices.Contains(pickNames, f.Name) {
		c.problem(p+".name", "%q is what a press sends of the view's ticks; left out", f.Name)
		return false
	}
	check, ok := fieldKinds[f.Kind]
	if !ok {
		c.problem(p+".kind", "no field kind %q; left out", f.Kind)
		return false
	}
	f.Label = c.text(p+".label", f.Label, 120, false)
	f.Hint = c.text(p+".hint", f.Hint, MaxText, false)
	f.Placeholder = c.text(p+".placeholder", f.Placeholder, 120, false)
	f.Unit = c.text(p+".unit", f.Unit, 10, false)
	return c.need(p+".label", f.Label) && check(c, p, f)
}

// value reads a field's value as a T; a wrong one is dropped.
func value[T any](c *checker, p string, f *FormField) (T, bool) {
	var v T
	if len(f.Value) == 0 || string(f.Value) == jsonNull {
		f.Value = nil
		return v, false
	}
	if err := json.Unmarshal(f.Value, &v); err != nil {
		c.problem(p+".value", "not a value of a %s field; dropped", f.Kind)
		f.Value = nil
		return v, false
	}
	return v, true
}

// setValue writes a field's value back as JSON.
func setValue(f *FormField, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		f.Value = nil
		return
	}
	f.Value = b
}

func textField(c *checker, p string, f *FormField) bool {
	limit := 2000
	if f.Kind == kindTextarea {
		limit = MaxLongText
		if f.Rows != 0 {
			f.Rows = clamp(c, p+".rows", f.Rows, 2, 12)
		}
	}
	if f.MaxLength != 0 {
		f.MaxLength = clamp(c, p+".maxLength", f.MaxLength, 1, limit)
		limit = f.MaxLength
	}
	if f.Pattern != "" {
		if _, err := regexp.Compile(f.Pattern); err != nil || len(f.Pattern) > 500 {
			c.problem(p+".pattern", "not a pattern the app reads; dropped")
			f.Pattern = ""
		}
	}
	if s, ok := value[string](c, p, f); ok {
		setValue(f, c.text(p+".value", s, limit, f.Kind == kindTextarea))
	}
	return true
}

func numberField(c *checker, p string, f *FormField) bool {
	if f.Kind == "slider" && (f.Min == nil || f.Max == nil) {
		c.problem(p, "a slider needs min and max; left out")
		return false
	}
	if f.Min != nil && f.Max != nil && *f.Min > *f.Max {
		c.problem(p, "min is past max; left out")
		return false
	}
	if f.Step != nil && *f.Step <= 0 {
		c.problem(p+".step", "not above 0; dropped")
		f.Step = nil
	}
	if v, ok := value[float64](c, p, f); ok {
		lo, hi := -1e308, 1e308
		if f.Min != nil {
			lo = *f.Min
		}
		if f.Max != nil {
			hi = *f.Max
		}
		setValue(f, clamp(c, p+".value", v, lo, hi))
	}
	return true
}

func choiceField(c *checker, p string, f *FormField) bool {
	lo, hi := 1, 100
	if f.Kind == "segmented" {
		lo, hi = 2, 4
	}
	f.Options = cut(c, p+".options", f.Options, hi)
	once := c.unique()
	f.Options = keep(f.Options, func(i int, o *Option) bool {
		op := at(p+".options", i)
		o.Value = c.text(op+".value", o.Value, 200, false)
		o.Label = c.text(op+".label", o.Label, MaxText, false)
		return c.need(op+".label", o.Label) && once(op+".value", o.Value)
	})
	if len(f.Options) < lo {
		c.problem(p+".options", "fewer than %d options; left out", lo)
		return false
	}
	if s, ok := value[string](c, p, f); ok && !slices.ContainsFunc(f.Options, func(o Option) bool { return o.Value == s }) {
		c.problem(p+".value", "%q is not an option; dropped", s)
		f.Value = nil
	}
	return true
}

func boolField(c *checker, p string, f *FormField) bool {
	value[bool](c, p, f)
	return true
}

func tagField(c *checker, p string, f *FormField) bool {
	limit := MaxTags
	if f.Max != nil {
		limit = int(clamp(c, p+".max", *f.Max, 1, MaxTags))
		m := float64(limit)
		f.Max = &m
	}
	names, ok := value[[]string](c, p, f)
	if !ok {
		return true
	}
	names = cut(c, p+".value", names, limit)
	names = keep(names, func(i int, n *string) bool {
		*n = c.text(at(p+".value", i), *n, 200, false)
		if *n == "" {
			return false
		}
		if !c.tag(*n) && !f.Create {
			c.problem(at(p+".value", i), "no tag %q in the library and the field does not create; dropped", *n)
			return false
		}
		return true
	})
	setValue(f, names)
	return true
}

// maxFolderPath is the most characters of a folder field's value.
const maxFolderPath = 1024

// folderPath says whether s is a path from a library folder's name down,
// by the names a folder may have: any characters but control ones and a
// backslash, no part empty, "." or "..". Whether the folder is there, and the
// extension's to see, is asked when the value is sent.
func folderPath(s string) bool {
	if utf8.RuneCountInString(s) > maxFolderPath || s != clean(s, false) || strings.Contains(s, `\`) {
		return false
	}
	return !slices.ContainsFunc(strings.Split(s, "/"), func(part string) bool { return part == "" || part == "." || part == ".." })
}

func folderField(c *checker, p string, f *FormField) bool {
	s, ok := value[string](c, p, f)
	if ok && !folderPath(s) {
		c.problem(p+".value", "not a path inside the library folder; dropped")
		f.Value = nil
	}
	return true
}

func fileField(c *checker, p string, f *FormField) bool {
	if r, ok := value[int64](c, p, f); ok && !c.ref(p+".value", r) {
		f.Value = nil
	}
	return true
}
