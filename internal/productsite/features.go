package productsite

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

// What a system has (board 252), beside planned: the app is made and tested on it, may work but was never
// tried, or is decided against; and what a part of the app still needs on Linux: a first try, or work of its own.
const (
	systemSupported = "supported"
	systemUntried   = "untried"
	systemNo        = "no"
	linuxShared     = "shared"
	linuxBuild      = "build"
)

// The tones of a Status on the site.
const (
	toneOK   = "ok"
	toneWarn = "warn"
	toneIdle = "idle"
)

// FeatureList is site/features.json: every feature in one table, grouped as the guide's chapters, the systems the
// app runs on and what Linux still needs (board 252), and what the app won't do (board 202). Both languages' words are in it, so a row cannot be in one language only.
type FeatureList struct {
	Groups   []FeatureGroup `json:"groups"`
	Systems  []FeatureRow   `json:"systems"`
	Linux    []FeatureRow   `json:"linux"`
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
	Runs          RunsText `json:"runs"`
}

// RunsText is the words of the two tables under the features: the systems, and what Linux still needs (board 252).
type RunsText struct {
	Title      string `json:"title"`
	Lead       string `json:"lead"`
	System     string `json:"system"`
	Means      string `json:"means"`
	Supported  string `json:"supported"`
	Untried    string `json:"untried"`
	No         string `json:"no"`
	LinuxTitle string `json:"linuxTitle"`
	LinuxLead  string `json:"linuxLead"`
	Part       string `json:"part"`
	OnLinux    string `json:"onLinux"`
	Why        string `json:"why"`
	Shared     string `json:"shared"`
	Build      string `json:"build"`
}

// FeaturesData is the Features page's part: the filter, the legend, the groups, the systems and what it won't do.
type FeaturesData struct {
	Lead     string
	Filters  []Choice
	Legend   []StatusMark
	Groups   []FeatureGroupView
	Systems  []StateTable
	NotDoing []FeatureWords
}

// StateTable is a table of what has which state and why (board 252): its anchor, its heading, its three columns and its rows.
type StateTable struct {
	ID      string
	Title   string
	Lead    string
	Columns [3]string
	Rows    []FeatureView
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
	d.Systems = b.systemTables(lang, t)
	for _, r := range b.featureList.NotDoing {
		d.NotDoing = append(d.NotDoing, r.words(lang))
	}
	p.Data = d
	return b.write("features", p)
}

// systemTables is where the app runs, then what Linux still needs.
func (b *builder) systemTables(lang string, t FeaturesText) []StateTable {
	r := t.Runs
	marks := map[string]StatusMark{
		systemSupported: {Tone: toneOK, Label: r.Supported},
		systemUntried:   {Tone: toneWarn, Label: r.Untried},
		statusPlanned:   {Tone: toneIdle, Label: t.Planned},
		systemNo:        {Tone: toneIdle, Label: r.No},
		linuxShared:     {Tone: toneWarn, Label: r.Shared},
		linuxBuild:      {Tone: toneIdle, Label: r.Build},
	}
	rows := func(list []FeatureRow) []FeatureView {
		var out []FeatureView
		for _, f := range list {
			w := f.words(lang)
			out = append(out, FeatureView{Mark: marks[f.Status], Name: w.Name, What: b.sub(w.What)})
		}
		return out
	}
	return []StateTable{
		{ID: "systems", Title: r.Title, Lead: r.Lead, Columns: [3]string{r.System, t.Status, r.Means}, Rows: rows(b.featureList.Systems)},
		{ID: "linux", Title: r.LinuxTitle, Lead: r.LinuxLead, Columns: [3]string{r.Part, r.OnLinux, r.Why}, Rows: rows(b.featureList.Linux)},
	}
}

func (b *builder) statusMarks(t FeaturesText) map[string]StatusMark {
	return map[string]StatusMark{
		statusNow:     {Tone: toneOK, Label: b.sub(t.Now), Detail: t.NowDetail},
		statusTrying:  {Tone: toneWarn, Label: t.Trying, Detail: t.TryingDetail},
		statusPlanned: {Tone: toneIdle, Label: t.Planned, Detail: t.PlannedDetail},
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
			f.Card, f.CardTone = t.Works, toneOK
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
	if err := checkSystems(l); err != nil {
		return err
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

// checkSystems holds the two tables of board 252 to their rules: a known state and words in both languages per
// row, and a line of the plan for every system not supported.
func checkSystems(l FeatureList) error {
	for _, r := range l.Systems {
		known := []string{systemSupported, systemUntried, statusPlanned, systemNo}
		if err := checkState(r, known); err != nil {
			return fmt.Errorf("features.json: system %q: %w", r.En.Name, err)
		}
		if r.Status != systemSupported && r.Plan == "" {
			return fmt.Errorf("features.json: system %q: not supported, but no line of the plan", r.En.Name)
		}
	}
	for _, r := range l.Linux {
		if err := checkState(r, []string{linuxShared, linuxBuild}); err != nil {
			return fmt.Errorf("features.json: on Linux, %q: %w", r.En.Name, err)
		}
	}
	return nil
}

func checkState(r FeatureRow, known []string) error {
	if r.En.Name == "" || r.En.What == "" || r.Cs.Name == "" || r.Cs.What == "" {
		return errors.New("words missing in a language")
	}
	if !slices.Contains(known, r.Status) {
		return fmt.Errorf("status %q is not one of %v", r.Status, known)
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
