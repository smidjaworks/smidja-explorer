package site

import (
	"html/template"
	"strconv"
	"strings"
)

// HomeData is the home page's own part (board 185): the hero's showcase, the wall of the demo library, the
// cards, the story of the features, the search to try.
type HomeData struct {
	Show        []Slide
	Wall        [][]WallTile
	Cards       []Card
	Features    []Feature
	Demo        []DemoCell
	Samples     []DemoSample
	DemoScript  template.JS
	Guide       string
	Privacy     string
	Credits     string
	HeroDetail  string
	Requirement string
}

// Slide is one screen of the Showcase: its tab's words and icon, and the screenshot.
type Slide struct {
	Label string
	Icon  string
	Shot  Shot
}

// Card is one card of Why it exists, its lead with the number that counts up already in place.
type Card struct {
	Title string
	Lead  template.HTML
}

// Feature is one step of the ScrollStory.
type Feature struct {
	FeatureText
	Shot Shot
}

// WallTile is a picture of the TileWall, its width a share of the row's height.
type WallTile struct {
	Src   string
	Ratio string
}

// DemoCell is a picture of the search to try.
type DemoCell struct {
	ID    string
	Src   string
	Title string
}

// wallRows is how many rows the wall has on a wide page (board 185, D3).
const wallRows = 2

func (b *builder) home(lang string) error {
	p := b.newPage(lang, "", "", "")
	p.Title = b.cfg.Name + " · " + p.T.Home.Title
	t := p.T.Home
	d := HomeData{
		Guide: p.href("guide/"), Privacy: p.href("privacy/"), Credits: p.href("credits/"),
		HeroDetail: b.sub(p.T.Download.HeroDetail), Requirement: p.href("download/") + "#requirements",
		Wall: b.wall(p), Demo: b.demoCells(p), Samples: b.demo.Samples, DemoScript: template.JS(b.demo.script()),
	}
	for _, c := range t.Cards {
		d.Cards = append(d.Cards, Card{Title: c.Title, Lead: countLead(lang, c)})
	}
	for _, s := range t.Show {
		shot, err := b.shot(p, s.Shot, s.Alt, "")
		if err != nil {
			return err
		}
		d.Show = append(d.Show, Slide{Label: s.Label, Icon: s.Icon, Shot: shot})
	}
	for _, f := range t.Features {
		shot, err := b.shot(p, f.Shot, f.Alt, "")
		if err != nil {
			return err
		}
		if len(f.Mark) == 2 {
			shot.Marks = []Mark{{X: f.Mark[0], Y: f.Mark[1], N: 1}}
		}
		d.Features = append(d.Features, Feature{FeatureText: f, Shot: shot})
	}
	p.Data = d
	return b.write("home", p)
}

// wall is the demo's pictures in the wall's rows, each row its pictures twice over, so it drifts without a seam.
func (b *builder) wall(p *Page) [][]WallTile {
	rows := make([][]WallTile, wallRows)
	for i, t := range b.demo.Tiles {
		r := i % wallRows
		ratio := strconv.FormatFloat(float64(t.Width)/float64(max(1, t.Height)), 'f', 3, 64)
		rows[r] = append(rows[r], WallTile{Src: p.Asset(t.File), Ratio: ratio})
	}
	for r := range rows {
		rows[r] = append(rows[r], rows[r]...)
	}
	return rows
}

func (b *builder) demoCells(p *Page) []DemoCell {
	out := make([]DemoCell, 0, len(b.demo.Tiles))
	for _, t := range b.demo.Tiles {
		out = append(out, DemoCell{ID: t.ID, Src: p.Asset(t.File), Title: t.Title})
	}
	return out
}

// countLead is a card's lead with its count in place of {count}, formatted for the language and marked for
// site.js to count up.
func countLead(lang string, c CardText) template.HTML {
	lead := esc(c.Lead)
	if c.Count > 0 {
		n := strconv.Itoa(c.Count)
		lead = strings.ReplaceAll(lead, "{count}", `<span class="site-count" data-count="`+n+`">`+groupDigits(lang, c.Count)+`</span>`)
	}
	return template.HTML(lead) // escaped, then the count put in
}

// groupDigits writes n with its thousands apart as the language does: 150,000 in English, 150 000 in Czech.
func groupDigits(lang string, n int) string {
	sep := ","
	if lang == "cs" {
		sep = " "
	}
	s := strconv.Itoa(n)
	var out strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out.WriteString(sep)
		}
		out.WriteRune(r)
	}
	return out.String()
}
