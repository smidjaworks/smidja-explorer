package productsite

import (
	"embed"
	"errors"
	"html/template"
)

//go:embed templates/*.html
var templateFiles embed.FS

// pageTemplates names each page's template; each is parsed with the layout.
var pageTemplates = []string{"home", "shots", featuresKey, "sheet", "credits", "guidehome", "article"}

func templates() (map[string]*template.Template, error) {
	funcs := template.FuncMap{"dict": dict}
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
