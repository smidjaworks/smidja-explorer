package productsite

import (
	"bytes"
	"fmt"
	"html/template"
	"image"
	"io/fs"
	"path"
	"strings"

	_ "image/jpeg" // the screenshots' sizes
	_ "image/png"  // the guide's pictures' sizes

	"reflib/internal/userguide"
)

// Shot is a screenshot as a page draws it.
type Shot struct {
	Src     string
	Alt     string
	Caption string
	Width   int
	Height  int
}

func (b *builder) shot(p *Page, file, alt, caption string) (Shot, error) {
	at := b.picture(p.Lang, file)
	w, h, err := size(b.src.Site, at)
	if err != nil {
		return Shot{}, err
	}
	return Shot{Src: p.Asset(at), Alt: alt, Caption: caption, Width: w, Height: h}, nil
}

func size(fsys fs.FS, name string) (int, int, error) {
	f, err := fsys.Open(name)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	c, _, err := image.DecodeConfig(f)
	if err != nil {
		return 0, 0, fmt.Errorf("%s: %w", name, err)
	}
	return c.Width, c.Height, nil
}

// ShotsData is the Screenshots page's part (board 164).
type ShotsData struct {
	Lead    string
	Shots   []Shot
	Names   []string // each screenshot's name in the address (#search), its file's name (board 188, D3)
	Credits string
}

func (b *builder) shots(lang string) error {
	p := b.newPage(lang, "screenshots/", b.text[lang].Shots.Title, "screenshots")
	d := ShotsData{Lead: b.sub(p.T.Shots.Lead), Credits: p.href("credits/")}
	for _, it := range p.T.Shots.Items {
		s, err := b.shot(p, it.File, it.Alt, it.Caption)
		if err != nil {
			return err
		}
		d.Shots = append(d.Shots, s)
		d.Names = append(d.Names, strings.TrimSuffix(it.File, path.Ext(it.File)))
	}
	p.Data = d
	return b.write("shots", p)
}

// SheetData is a page that is one Article: Download, Privacy, Picture credits.
type SheetData struct {
	Title string
	Lead  string
	Meta  string
	Body  template.HTML
}

// sheet builds site/pages/<lang>/<name>.md as one Article.
func (b *builder) sheet(lang, name string) error {
	src, err := fs.ReadFile(b.src.Site, "pages/"+lang+"/"+name+".md")
	if err != nil {
		return err
	}
	fields, body, err := userguide.SplitFront(src)
	if err != nil {
		return fmt.Errorf("pages/%s/%s.md: %w", lang, name, err)
	}
	if body, err = b.withReleases(lang, body); err != nil {
		return fmt.Errorf("pages/%s/%s.md: %w", lang, name, err)
	}
	p := b.newPage(lang, name+"/", fields["title"], name)
	r := Resolver{
		Nav: p.T.Nav, Article: b.pageLink(p), Picture: b.guidePicture(p),
		Download: func() template.HTML { return b.downloadBlock(p) },
	}
	out, err := Render(body, r)
	if err != nil {
		return fmt.Errorf("pages/%s/%s.md: %w", lang, name, err)
	}
	p.Data = SheetData{Title: fields["title"], Lead: fields["lead"], Meta: b.sub(p.T.Nav.ForVersion), Body: out.HTML}
	return b.write("sheet", p)
}

// releasesBlock is where a page shows every version's notes.
var releasesBlock = []byte("```releases\n```\n")

// withReleases puts the versions' sections of the guide's What is new, their one record, in a page's releases
// block, each under a heading below the page's own sections.
func (b *builder) withReleases(lang string, body []byte) ([]byte, error) {
	if !bytes.Contains(body, releasesBlock) {
		return body, nil
	}
	a, err := userguide.ReadArticle(b.src.Guide, lang, userguide.ReleasesArticle)
	if err != nil {
		return nil, err
	}
	var all bytes.Buffer
	for _, r := range userguide.Releases(a.Body) {
		fmt.Fprintf(&all, "### %s\n\n%s\n", r.Heading, r.Notes)
	}
	return bytes.Replace(body, releasesBlock, all.Bytes(), 1), nil
}

// downloadBlock is the Download page's buttons, or, before a release, a note saying so (board 145).
func (b *builder) downloadBlock(p *Page) template.HTML {
	t := p.T.Download
	var s strings.Builder
	if !b.cfg.Released() {
		s.WriteString(`<aside class="ap-callout ap-callout--note" role="note">` + string(Icon("info", 16)) +
			`<div class="ap-callout__text"><span class="ap-callout__label">` + esc(t.NotYet) + `</span><div class="ap-callout__body"><p>` +
			esc(b.sub(t.NotYetBody)) + `</p></div></div></aside>`)
		return template.HTML(s.String()) // every value escaped
	}
	s.WriteString(`<div class="site-dl">`)
	s.WriteString(dlButton(b.cfg.Installer, t.Installer, b.sub(t.InstallerDetail), ""))
	if b.cfg.Zip != "" {
		s.WriteString(dlButton(b.cfg.Zip, t.Zip, t.ZipDetail, " ap-dlbutton--md"))
	}
	s.WriteString(`</div>`)
	if b.cfg.Sums != "" {
		s.WriteString(`<div class="ap-snippet"><span class="ap-snippet__label">` + esc(t.Sums) + `</span><div class="ap-snippet__well"><pre class="ap-snippet__text" tabindex="0">` +
			esc(b.cfg.Sums) + `</pre></div></div>`)
	}
	return template.HTML(s.String()) // every value escaped
}

func dlButton(href, label, detail, class string) string {
	return `<a class="ap-dlbutton` + class + `" href="` + esc(href) + `">` + string(Icon(download, 20)) +
		`<span class="ap-dlbutton__words"><span class="ap-dlbutton__label">` + esc(label) + `</span><span class="ap-dlbutton__detail">` +
		esc(detail) + `</span></span></a>`
}

// Credit is one picture of the demo library.
type Credit struct {
	File    string `json:"file"`
	Title   string `json:"title"`
	Creator string `json:"creator"`
	Date    string `json:"date"`
	Source  string `json:"source"`
}

// Credits is site/credits.json: the demo library's pictures, their collection and licence, and the pictures
// made from them.
type Credits struct {
	Collection    string   `json:"collection"`
	CollectionURL string   `json:"collectionURL"`
	Licence       string   `json:"licence"`
	LicenceURL    string   `json:"licenceURL"`
	Pictures      []Credit `json:"pictures"`
	Made          []struct {
		Files string `json:"files"`
		From  string `json:"from"`
	} `json:"made"`
}

// CreditsData is the Picture credits page's part.
type CreditsData struct {
	Lead    template.HTML
	Credits Credits
	Unknown string
	Made    []string
}

func (b *builder) credits(lang string) error {
	p := b.newPage(lang, "credits/", b.text[lang].Credits.Title, "")
	var c Credits
	if err := readJSON(b.src.Site, "credits.json", &c); err != nil {
		return err
	}
	t := p.T.Credits
	lead := strings.NewReplacer(
		"{collection}", `<a href="`+esc(c.CollectionURL)+`">`+esc(c.Collection)+`</a>`,
		"{licence}", `<a href="`+esc(c.LicenceURL)+`">`+esc(c.Licence)+`</a>`).Replace(esc(t.Lead))
	d := CreditsData{Lead: template.HTML(lead), Credits: c, Unknown: t.Maker} // escaped, then the two links put in
	for _, m := range c.Made {
		d.Made = append(d.Made, m.Files+", "+strings.ReplaceAll(t.From, "{file}", m.From))
	}
	p.Data = d
	return b.write("credits", p)
}

// pageLink is how one of the site's own pages links: the Features page as features.md, whose tables the guide
// does not have (board 252), or an article of the guide.
func (b *builder) pageLink(p *Page) func(file string) (string, bool, error) {
	article := b.articleLink(p)
	return func(file string) (string, bool, error) {
		if file == featuresKey {
			return p.href("features/"), true, nil
		}
		return article(file)
	}
}
