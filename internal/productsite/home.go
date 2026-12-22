package productsite

import (
	"fmt"
	"html/template"
	"strconv"
)

// HomeData is the home page's own part (board 185): the hero's showcase, the wall of the demo library, the
// cards, the features as tiles that each play a scene, the search to try.
type HomeData struct {
	Show        []Slide
	Wall        [][]WallTile
	Cards       []Card
	Features    []Feature
	Scenes      Scenes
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
	// ExtSite is the extensions' own site (board 259).
	ExtSite string
	// ExtBuild is the guide's article on writing one (board 260).
	ExtBuild string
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

// Feature is one tile of the features: its words, its screenshot and the scene over it. Without a screenshot the
// scene is its picture, and the tile opens nothing.
type Feature struct {
	FeatureText
	Shot *Shot
}

// Scenes are what the tiles play, on the demo library's pictures: the words of each and what its script needs.
type Scenes struct {
	ScenesText
	Pictures []string
	// Reviewed are the files of the suggested tag, Copied the picture there are two of.
	Reviewed []ReviewedFile
	Copied   string
	// Steps are what is typed into the search in turn and the pictures each finds, by their places.
	Steps []SearchStep
}

// ReviewedFile is a file in Review: its picture and how sure the app is.
type ReviewedFile struct {
	Src  string
	Sure string
}

// SearchStep is a search typed: the pictures it finds, by their places in site/demo.json, and how many in words.
type SearchStep struct {
	Query string
	Finds []int
	Found string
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
		ExtGuide: p.href("guide/extensions/"), ExtSite: b.cfg.Extensions,
		ExtBuild: p.href("guide/" + writingExtensions + "/"), FeaturesPage: p.href("features/"),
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
		one, err := b.feature(p, f)
		if err != nil {
			return err
		}
		d.Features = append(d.Features, one)
	}
	if d.Scenes, err = b.scenes(p); err != nil {
		return err
	}
	p.Data = d
	return b.write("home", p)
}

// feature is a tile: its screenshot, cut to the part its words are about, or none.
func (b *builder) feature(p *Page, f FeatureText) (Feature, error) {
	if f.Shot == "" {
		return Feature{FeatureText: f}, nil
	}
	if len(f.Crop) != 3 || f.Crop[2] <= 0 {
		return Feature{}, fmt.Errorf("feature %q: crop is not [across, down, percent]", f.Title)
	}
	shot, err := b.shot(p, f.Shot, f.Alt, "")
	if err != nil {
		return Feature{}, err
	}
	return Feature{FeatureText: f, Shot: &shot}, nil
}

// scenes fills the tiles' scenes from the demo library; the search's answers are found as the search to try finds them.
func (b *builder) scenes(p *Page) (Scenes, error) {
	t := p.T.Home.Scenes
	out := Scenes{ScenesText: t}
	for _, tile := range b.demo.Tiles {
		out.Pictures = append(out.Pictures, p.Asset(tile.File))
	}
	picture := func(i int) (string, error) {
		if i < 0 || i >= len(out.Pictures) {
			return "", fmt.Errorf("home: scenes: picture %d, the demo has %d", i, len(out.Pictures))
		}
		return out.Pictures[i], nil
	}
	for _, f := range t.Review.Files {
		src, err := picture(f.Picture)
		if err != nil {
			return out, err
		}
		out.Reviewed = append(out.Reviewed, ReviewedFile{Src: src, Sure: f.Sure})
	}
	src, err := picture(t.Copies.Picture)
	if err != nil {
		return out, err
	}
	out.Copied = src
	for _, q := range t.Search.Queries {
		step := SearchStep{Query: q}
		for i, tile := range b.demo.Tiles {
			if demoFinds(tile.Words, q) {
				step.Finds = append(step.Finds, i)
			}
		}
		step.Found = plural(t.Search.Found, p.Lang, len(step.Finds))
		out.Steps = append(out.Steps, step)
	}
	return out, nil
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
