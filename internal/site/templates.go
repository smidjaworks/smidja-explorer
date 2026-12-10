package site

import (
	"embed"
	"errors"
	"fmt"
	"html/template"
)

//go:embed templates/*.html
var templateFiles embed.FS

// pageTemplates names each page's template; each is parsed with the layout.
var pageTemplates = []string{"home", "shots", "features", "sheet", "credits", "guidehome", "article"}

func templates() (map[string]*template.Template, error) {
	funcs := template.FuncMap{"dict": dict, "inc": inc, "pad2": pad2}
	out := map[string]*template.Template{}
	for _, name := range pageTemplates {
		files := []string{"templates/layout.html", "templates/" + name + ".html"}
		t, err := template.New(name).Funcs(funcs).ParseFS(templateFiles, files...)
		if err != nil {
			return nil, err
		}
		out[name] = t
	}
	return out, nil
}

// inc is i and one: a step's number from its index.
func inc(i int) int { return i + 1 }

// pad2 writes a step's number in two digits, as the story's counter does (board 203).
func pad2(n int) string { return fmt.Sprintf("%02d", n) }

// dict makes a map of a template's arguments, a name before each value.
func dict(kv ...any) (map[string]any, error) {
	if len(kv)%2 != 0 {
		return nil, errors.New("dict: a name without a value")
	}
	m := make(map[string]any, len(kv)/2)
	for i := 0; i < len(kv); i += 2 {
		k, ok := kv[i].(string)
		if !ok {
			return nil, errors.New("dict: a name that is not a string")
		}
		m[k] = kv[i+1]
	}
	return m, nil
}
