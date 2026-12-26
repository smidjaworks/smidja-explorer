// Package productsite builds the product's static site (ADR 0064): the home page, the screenshots, the features,
// download, privacy and picture credits from site/, and the user guide from docs/guide, in English and Czech,
// styled by the design system's own stylesheet; the guide's articles are read by internal/userguide, as the
// app's Guide tab reads them. It reads through fs.FS and returns the files; cmd/site writes them. Every link is
// relative, so the same files work under any address (GitHub Pages'
// <user>.github.io/<repo>, a domain later).
//
// Its sources in site/: site.json, the name, the release and the GitHub addresses of the code and the extensions;
// text/<lang>.json, the site's sentences; features.json, every feature in
// one table in both languages (board 202); pages/<lang>/, Download and
// Privacy in Markdown; img/<lang>/, the screenshots of the demo library;
// credits.json; assets/, the layout's site.css and site.js. The extension
// pages' drawing (the blocks beside their JSON, the sample played back, the
// ideas) comes from design/extensions-page, the files the published Extensions
// pages use, so the guide and those pages draw the same. Its tests hold
// the two languages, the outline and every link in step. cmd/site writes the
// files into bin/site (wails3 task site; site:serve to look at it,
// site:publish to put them on GitHub Pages). featuresmd.go writes the Features
// page in English as Markdown, docs/features.md (site:features), and a test
// holds that file to features.json.
package productsite

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"path"
	"slices"
	"strings"

	"reflib/internal/userguide"
)

// Sources are the folders the site is built from.
type Sources struct {
	Site  fs.FS // site/: site.json, text/, features.json, pages/, img/, assets/, credits.json
	Guide fs.FS // docs/guide: outline.md, en/, cs/, img/
	UI    fs.FS // frontend/src/ui: tokens.css, components.css, fonts.css, fonts/
	// Extensions is design/extensions-page: blocks.js and the scripts and stylesheet that draw an extension's blocks
	// in the guide's articles for authors.
	Extensions fs.FS
	Mark       []byte
}

// Langs are the site's languages; the first is at the site's root, the others under their code.
var Langs = []string{"en", "cs"}

// Files is the built site: each file's path under the output folder and its bytes.
type Files map[string][]byte

type builder struct {
	src     Sources
	cfg     Config
	text    map[string]*Text
	outline userguide.Outline
	written []string
	demo    Demo
	// featureList is site/features.json, the Features page's table (board 202).
	featureList FeatureList
	out         Files
	tmpl        map[string]*template.Template
}

// Build makes every page and copies the assets.
func Build(src Sources) (Files, error) {
	b := &builder{src: src, text: map[string]*Text{}, out: Files{}}
	if err := b.load(); err != nil {
		return nil, err
	}
	steps := []func() error{b.assets, b.pictures}
	for _, lang := range Langs {
		steps = append(steps, b.langSteps(lang)...)
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return nil, err
		}
	}
	return b.out, nil
}

func (b *builder) langSteps(lang string) []func() error {
	return []func() error{
		func() error { return b.home(lang) },
		func() error { return b.shots(lang) },
		func() error { return b.features(lang) },
		func() error { return b.sheet(lang, download) },
		func() error { return b.sheet(lang, "privacy") },
		func() error { return b.credits(lang) },
		func() error { return b.guideHome(lang) },
		func() error { return b.articles(lang) },
	}
}

func (b *builder) load() error {
	if err := readJSON(b.src.Site, "site.json", &b.cfg); err != nil {
		return err
	}
	for _, lang := range Langs {
		t := &Text{}
		if err := readJSON(b.src.Site, "text/"+lang+".json", t); err != nil {
			return err
		}
		b.text[lang] = t
	}
	src, err := fs.ReadFile(b.src.Guide, "outline.md")
	if err != nil {
		return err
	}
	if b.outline, err = userguide.ReadOutline(src); err != nil {
		return err
	}
	b.written = userguide.Written(b.src.Guide, b.outline)
	if err := readJSON(b.src.Site, "demo.json", &b.demo); err != nil {
		return err
	}
	if err := readJSON(b.src.Site, "features.json", &b.featureList); err != nil {
		return err
	}
	if err := checkFeatures(b.featureList, b.outline, b.written); err != nil {
		return err
	}
	b.tmpl, err = templates()
	return err
}

func readJSON(fsys fs.FS, name string, v any) error {
	src, err := fs.ReadFile(fsys, name)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(src))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// assets copies the design system's stylesheets and fonts, the site's own, and the app's mark.
func (b *builder) assets() error {
	for _, name := range []string{"tokens.css", "components.css", "fonts.css"} {
		if err := b.copy(b.src.UI, name, "assets/ui/"+name); err != nil {
			return err
		}
	}
	if err := b.copyTree(b.src.UI, "fonts", "assets/ui/fonts"); err != nil {
		return err
	}
	for _, name := range []string{"site.css", "site.js"} {
		if err := b.copy(b.src.Site, "assets/"+name, "assets/"+name); err != nil {
			return err
		}
	}
	for _, name := range extensionFiles {
		if err := b.copy(b.src.Extensions, name, "assets/extensions/"+name); err != nil {
			return err
		}
	}
	b.out["assets/mark.svg"] = b.src.Mark
	b.out[".nojekyll"] = []byte{}
	return nil
}

// pictures copies the site's screenshots and the guide's pictures.
func (b *builder) pictures() error {
	if err := b.copyTree(b.src.Site, "img", "img"); err != nil {
		return err
	}
	return b.copyTree(b.src.Guide, "img", "guide/img")
}

func (b *builder) copy(fsys fs.FS, from, to string) error {
	data, err := fs.ReadFile(fsys, from)
	if err != nil {
		return err
	}
	b.out[to] = data
	return nil
}

func (b *builder) copyTree(fsys fs.FS, from, to string) error {
	return fs.WalkDir(fsys, from, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		return b.copy(fsys, p, to+strings.TrimPrefix(p, from))
	})
}

// write renders one page into the output: lang's root, then the page's path, then index.html.
func (b *builder) write(name string, p *Page) error {
	var buf bytes.Buffer
	if err := b.tmpl[name].ExecuteTemplate(&buf, "layout", p); err != nil {
		return fmt.Errorf("%s %s: %w", p.Lang, p.Path, err)
	}
	b.out[p.file()] = buf.Bytes()
	return nil
}

// Paths lists the pages built, sorted, for a test and the build's report.
func (f Files) Paths() []string {
	var out []string
	for p := range f {
		out = append(out, p)
	}
	slices.Sort(out)
	return out
}

// langRoot is where a language's pages are, from the site's root.
func langRoot(lang string) string {
	if lang == Langs[0] {
		return ""
	}
	return lang + "/"
}

// rel is the address of target (from the site's root) as a page at from (from the site's root) links it.
func rel(from, target string) string {
	depth := strings.Count(from, "/")
	r := strings.Repeat("../", depth) + target
	if r == "" {
		return "./"
	}
	return r
}

// Sub puts the version and the name into a sentence of the site's text.
func (b *builder) sub(s string) string {
	return strings.NewReplacer("{version}", b.cfg.Version, "{name}", b.cfg.Name).Replace(s)
}

// picture is a screenshot's address in lang, the English one where lang has none of its own.
func (b *builder) picture(lang, file string) string {
	if _, err := fs.Stat(b.src.Site, path.Join("img", lang, file)); err == nil {
		return "img/" + lang + "/" + file
	}
	return "img/" + Langs[0] + "/" + file
}
