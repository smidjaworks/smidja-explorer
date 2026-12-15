package extensions

import (
	"errors"
	"io/fs"
	"strconv"
)

// Files are an extension's files by slash path, as its folder or its
// package holds them: os.DirFS, a checked package's FileMap. A missing file
// is an error wrapping fs.ErrNotExist.
type Files interface {
	ReadFile(name string) ([]byte, error)
}

// FileMap is Files held in memory: a package's files by path.
type FileMap map[string][]byte

// ReadFile is the file's bytes, or fs.ErrNotExist.
func (m FileMap) ReadFile(name string) ([]byte, error) {
	b, ok := m[name]
	if !ok {
		return nil, &fs.PathError{Op: "read", Path: name, Err: fs.ErrNotExist}
	}
	return b, nil
}

// present is nil when files holds name: asked of files that can tell
// without reading it (Present), else read.
func present(files Files, name string) error {
	if p, ok := files.(interface{ Present(name string) error }); ok {
		return p.Present(name)
	}
	_, err := files.ReadFile(name)
	return err
}

// missing is what a finding says of name, which could not be opened: its
// name, and why when it is there.
func missing(name string, err error) string {
	if errors.Is(err, fs.ErrNotExist) {
		return name
	}
	return name + ": " + err.Error()
}

// Locales are locales/<language>.json of the profile's languages: flat keys
// and plain text, by language.
type Locales map[string]map[string]string

// localesPath is a language's locales file.
func localesPath(lang string) string { return "locales/" + lang + ".json" }

// ReadLocales reads the locales file of each of the profile's languages the
// files hold, each checked against the schema's locales.
func ReadLocales(files Files) (Locales, []Finding) {
	out := Locales{}
	var findings []Finding
	for _, lang := range Languages {
		name := localesPath(lang)
		b, err := files.ReadFile(name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		words, ps := readLocale(b, err)
		if len(ps) > 0 {
			findings = append(findings, Finding{Code: CodeLocalesInvalid, Detail: name + ": " + ps[0].String()})
			continue
		}
		out[lang] = words
	}
	return out, findings
}

// readLocale decodes one locales file.
func readLocale(b []byte, err error) (map[string]string, []Problem) {
	if err != nil {
		return nil, []Problem{{Message: err.Error()}}
	}
	return Decode[map[string]string]("locales", b)
}

// Resolve is l in every language it has: its words, or its key looked up in
// each language's locales.
func Resolve(l Localised, locales Locales) map[string]string {
	if l.Key == "" {
		return l.Text
	}
	out := map[string]string{}
	for lang, words := range locales {
		if s, ok := words[l.Key]; ok {
			out[lang] = s
		}
	}
	return out
}

// TextAt is one of a manifest's texts and where it is.
type TextAt struct {
	Path string
	Text Localised
}

// Texts are every text of m: its name and about, its commands' labels and
// its places' titles.
func Texts(m Manifest) []TextAt {
	out := []TextAt{{"name", m.Name}, {"about", m.About}}
	for i, c := range m.Commands {
		out = append(out, TextAt{"commands[" + strconv.Itoa(i) + "].label", c.Label})
	}
	for i, p := range m.Places {
		out = append(out, TextAt{"places[" + strconv.Itoa(i) + "].title", p.Title})
	}
	return out
}

// checkKeys checks every %key% text of m against the locales: in English, or
// the manifest is refused; in the other languages, or a warning.
func checkKeys(m Manifest, locales Locales) []Finding {
	var out []Finding
	for _, t := range Texts(m) {
		if t.Text.Key == "" {
			continue
		}
		for _, lang := range Languages {
			if _, ok := locales[lang][t.Text.Key]; ok {
				continue
			}
			out = append(out, Finding{Code: CodeKeyMissing, Path: t.Path, Detail: lang + ":" + t.Text.Key, Warning: lang != English})
		}
	}
	return out
}

// usesKeys says whether a text of m is a %key%.
func usesKeys(m Manifest) bool {
	for _, t := range Texts(m) {
		if t.Text.Key != "" {
			return true
		}
	}
	return false
}
