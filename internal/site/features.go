package site

import (
	"errors"
	"fmt"
	"slices"

	"reflib/internal/userguide"
)

// The statuses a feature has (board 202, D2): in the version the site is written for, built and still being
// tested, or decided with no date.
const (
	statusNow     = "now"
	statusTrying  = "trying"
	statusPlanned = "planned"
)

// FeatureList is site/features.json: every feature in one table, grouped as the guide's chapters, and what the
// app won't do (board 202). Both languages' words are in it, so a row cannot be in one language only.
type FeatureList struct {
	Groups   []FeatureGroup `json:"groups"`
	NotDoing []FeatureRow   `json:"notDoing"`
}

// FeatureGroup is the features of one of the guide's chapters, by its key in docs/guide/outline.md; Note is a
// word beside its heading, by language.
type FeatureGroup struct {
	Chapter string            `json:"chapter"`
	Note    map[string]string `json:"note,omitempty"`
	Rows    []FeatureRow      `json:"rows"`
}

// FeatureRow is one feature: its status, whether it works without an NVIDIA card ("works", "card", or empty for
// a planned one), the guide's article that describes it and the line of docs/plan.md that keeps it open (D8),
// and its words in each language.
type FeatureRow struct {
	Status  string       `json:"status,omitempty"`
	Card    string       `json:"card,omitempty"`
	Article string       `json:"article,omitempty"`
	Plan    string       `json:"plan,omitempty"`
	En      FeatureWords `json:"en"`
	Cs      FeatureWords `json:"cs"`
}

// FeatureWords is a feature's name and the line about it.
type FeatureWords struct {
	Name string `json:"name"`
	What string `json:"what"`
}

func (r FeatureRow) words(lang string) FeatureWords {
	if lang == "cs" {
		return r.Cs
	}
	return r.En
}

// FeaturesText is the Features page's own words (board 202).
type FeaturesText struct {
	Title string `json:"title"`
	Lead  string `json:"lead"`
	Show  string `json:"show"`
	All   string `json:"all"`
	// Short is the filter's words when the page is narrow, in its order: all, now, trying, planned (D7).
	Short         []string `json:"short"`
	Now           string   `json:"now"`
	NowDetail     string   `json:"nowDetail"`
	Trying        string   `json:"trying"`
	TryingDetail  string   `json:"tryingDetail"`
	Planned       string   `json:"planned"`
	PlannedDetail string   `json:"plannedDetail"`
	Feature       string   `json:"feature"`
	What          string   `json:"what"`
	Status        string   `json:"status"`
	Card          string   `json:"card"`
	Works         string   `json:"works"`
	NeedsCard     string   `json:"needsCard"`
	NeedsCardNote string   `json:"needsCardNote"`
	NotDoing      string   `json:"notDoing"`
	NotDoingLead  string   `json:"notDoingLead"`
	More          string   `json:"more"`
}

// FeaturesData is the Features page's part: the filter, the legend, the groups and what it won't do.
type FeaturesData struct {
	Lead     string
	Filters  []Choice
	Legend   []StatusMark
	Groups   []FeatureGroupView
	NotDoing []FeatureWords
}

// Choice is one option of a SegmentedControl, with its shorter words for a narrow page.
type Choice struct {
	Value string
	Label string
	Short string
}

// StatusMark is a Status: its tone, its word and the detail beside it.
type StatusMark struct {
	Tone   string
	Label  string
	Detail string
}

// FeatureGroupView is a group as the page draws it.
type FeatureGroupView struct {
	Title string
	Note  string
	Rows  []FeatureView
}

// FeatureView is a row as the page draws it: in the table, and as a fact when the page is narrow (D7).
type FeatureView struct {
	Status   string
	Mark     StatusMark
	Name     string
	What     string
	Card     string
	CardTone string
	Note     string
}

func (b *builder) features(lang string) error {
	t := b.text[lang].Features
	p := b.newPage(lang, "features/", t.Title, "features")
	marks := b.statusMarks(t)
	if len(t.Short) != 4 {
		return fmt.Errorf("text/%s.json: features.short needs the four filters' short words", lang)
	}
	d := FeaturesData{Lead: t.Lead, Filters: []Choice{{"all", t.All, t.Short[0]}}}
	for i, s := range []string{statusNow, statusTrying, statusPlanned} {
		d.Filters = append(d.Filters, Choice{s, marks[s].Label, t.Short[i+1]})
		d.Legend = append(d.Legend, marks[s])
	}
	for _, g := range b.featureList.Groups {
		d.Groups = append(d.Groups, b.featureGroup(lang, g, t, marks))
	}
	for _, r := range b.featureList.NotDoing {
		d.NotDoing = append(d.NotDoing, r.words(lang))
	}
	p.Data = d
	return b.write("features", p)
}

func (b *builder) statusMarks(t FeaturesText) map[string]StatusMark {
	return map[string]StatusMark{
		statusNow:     {Tone: "ok", Label: b.sub(t.Now), Detail: t.NowDetail},
		statusTrying:  {Tone: "warn", Label: t.Trying, Detail: t.TryingDetail},
		statusPlanned: {Tone: "idle", Label: t.Planned, Detail: t.PlannedDetail},
	}
}

func (b *builder) featureGroup(lang string, g FeatureGroup, t FeaturesText, marks map[string]StatusMark) FeatureGroupView {
	v := FeatureGroupView{Title: g.Chapter, Note: g.Note[lang]}
	for _, c := range b.text[lang].Chapters {
		if c.Key == g.Chapter {
			v.Title = c.Title
		}
	}
	for _, r := range g.Rows {
		w := r.words(lang)
		f := FeatureView{Status: r.Status, Mark: marks[r.Status], Name: w.Name, What: w.What, Card: "—", Note: w.What + "."}
		switch r.Card {
		case "works":
			f.Card, f.CardTone = t.Works, "ok"
		case "card":
			f.Card = t.NeedsCard
			f.Note += " " + t.NeedsCardNote
		}
		v.Rows = append(v.Rows, f)
	}
	return v
}

// checkFeatures holds site/features.json to its own rules: a known chapter and status per row, the card's
// column only on what is built, an article for what is in the version, a line of the plan for what is planned
// (board 202, D3, D4, D8).
func checkFeatures(l FeatureList, o userguide.Outline, written []string) error {
	chapters := map[string]bool{}
	for _, c := range o.Chapters {
		chapters[c.Key] = true
	}
	for _, r := range l.NotDoing {
		if r.Plan == "" || r.En.Name == "" || r.Cs.Name == "" || r.En.What == "" || r.Cs.What == "" {
			return fmt.Errorf("features.json: won't do %q: its words in both languages and the plan's line", r.En.Name)
		}
	}
	for _, g := range l.Groups {
		if !chapters[g.Chapter] {
			return fmt.Errorf("features.json: %q is not a chapter of the guide", g.Chapter)
		}
		for _, r := range g.Rows {
			if err := checkFeature(r, written); err != nil {
				return fmt.Errorf("features.json: %s, %q: %w", g.Chapter, r.En.Name, err)
			}
		}
	}
	return nil
}

func checkFeature(r FeatureRow, written []string) error {
	if r.En.Name == "" || r.En.What == "" || r.Cs.Name == "" || r.Cs.What == "" {
		return errors.New("words missing in a language")
	}
	if r.Article != "" && !slices.Contains(written, r.Article) {
		return fmt.Errorf("article %q is not written", r.Article)
	}
	if err := checkStatus(r); err != nil || r.Status == statusPlanned {
		return err
	}
	if r.Card != "works" && r.Card != "card" {
		return fmt.Errorf("card %q is not works or card", r.Card)
	}
	return nil
}

// checkStatus holds a row's status to what keeps it true: an article, the plan's line, or either.
func checkStatus(r FeatureRow) error {
	switch r.Status {
	case statusNow:
		if r.Article == "" {
			return errors.New("in the version, but no article describes it")
		}
	case statusTrying:
		if r.Article == "" && r.Plan == "" {
			return errors.New("experimental, but neither an article nor the plan names it")
		}
	case statusPlanned:
		if r.Plan == "" || r.Card != "" {
			return errors.New("planned rows name the plan's line and leave the card's column empty")
		}
	default:
		return fmt.Errorf("status %q is not now, trying or planned", r.Status)
	}
	return nil
}
