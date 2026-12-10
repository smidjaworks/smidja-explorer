package site

import (
	"encoding/json"
	"fmt"
	"html/template"
	"strconv"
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
	Extensions  []ExtRow
	ExtGuide    string
	// FeaturesPage is the Features page, linked under the cards (board 202, D1).
	FeaturesPage string
}

// ExtRow is a row of the Extensions band's panel: a picture of the demo library, its title and what the
// extension found.
type ExtRow struct {
	Src    string
	Title  string
	Detail string
}

// Slide is one screen of the Showcase: its tab's words and icon, and the screenshot.
type Slide struct {
	Label string
	Icon  string
	Shot  Shot
}

// Card is one card of Why it exists: a title and its lead.
type Card struct {
	Title string
	Lead  string
}

// Feature is one step of the ScrollStory.
type Feature struct {
	FeatureText
	Shot Shot
	// SpotsJSON is Spots for the story's script: [[x, y], [], ...] (board 203).
	SpotsJSON string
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
		ExtGuide: p.href("guide/extensions/"), FeaturesPage: p.href("features/"),
	}
	rows, err := b.extRows(p)
	if err != nil {
		return err
	}
	d.Extensions = rows
	for _, c := range t.Cards {
		d.Cards = append(d.Cards, Card(c))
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
		spots, err := spotsJSON(f)
		if err != nil {
			return err
		}
		d.Features = append(d.Features, Feature{FeatureText: f, Shot: shot, SpotsJSON: spots})
	}
	p.Data = d
	return b.write("home", p)
}

// spotsJSON is a feature's spots for the story's script; a feature has at most one spot a point, each across and
// down or empty.
func spotsJSON(f FeatureText) (string, error) {
	if len(f.Spots) > len(f.Points) {
		return "", fmt.Errorf("feature %q: %d spots for %d points", f.Title, len(f.Spots), len(f.Points))
	}
	for i, sp := range f.Spots {
		if len(sp) != 0 && len(sp) != 2 {
			return "", fmt.Errorf("feature %q: spot %d is not [across, down]", f.Title, i+1)
		}
	}
	if len(f.Spots) == 0 {
		return "[]", nil
	}
	out, err := json.Marshal(f.Spots)
	if err != nil {
		return "", err
	}
	return string(out), nil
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

// extRows are the Extensions band's rows, each a picture of the demo library by its place in site/demo.json.
func (b *builder) extRows(p *Page) ([]ExtRow, error) {
	var out []ExtRow
	for _, r := range p.T.Home.Extensions.Panel.Rows {
		if r.Picture < 0 || r.Picture >= len(b.demo.Tiles) {
			return nil, fmt.Errorf("home: extensions: picture %d, the demo has %d", r.Picture, len(b.demo.Tiles))
		}
		t := b.demo.Tiles[r.Picture]
		out = append(out, ExtRow{Src: p.Asset(t.File), Title: t.Title, Detail: r.Detail})
	}
	return out, nil
}
