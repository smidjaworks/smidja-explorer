package productsite

import (
	"bytes"
	"fmt"
	"strings"
)

// FeaturesMarkdownPath is where the features' table is kept in the repository, beside the code, for readers of the
// repository rather than of the site.
const FeaturesMarkdownPath = "docs/features.md"

// guideFromDocs is the guide's English articles as a link from docs/features.md.
const guideFromDocs = "guide/en/"

// FeaturesMarkdown is the Features page in English as Markdown (docs/features.md): the same site/features.json and
// the same words as the page, so the two cannot differ. Each feature links its article in docs/guide.
func FeaturesMarkdown(src Sources) ([]byte, error) {
	b := &builder{src: src, text: map[string]*Text{}, out: Files{}}
	if err := b.load(); err != nil {
		return nil, err
	}
	lang := Langs[0]
	t := b.text[lang].Features
	var w bytes.Buffer
	fmt.Fprintf(&w, "<!-- Written by `wails3 task site:features` from site/features.json and site/text/en.json; edit those, not this file. -->\n\n")
	fmt.Fprintf(&w, "# %s\n\n%s\n\n", t.Title, b.sub(t.Lead))
	b.mdLegend(&w, t)
	b.mdPlanned(&w, lang, t)
	for _, g := range b.featureList.Groups {
		b.mdGroup(&w, lang, g, t)
	}
	for _, s := range b.systemTables(lang, t) {
		mdStateTable(&w, s)
	}
	fmt.Fprintf(&w, "## %s\n\n%s\n\n", t.NotDoing, t.NotDoingLead)
	for _, r := range b.featureList.NotDoing {
		fmt.Fprintf(&w, "- **%s.** %s\n", r.En.Name, r.En.What)
	}
	return w.Bytes(), nil
}

// mdLegend is what the three statuses mean, one line each.
func (b *builder) mdLegend(w *bytes.Buffer, t FeaturesText) {
	marks := b.statusMarks(t)
	for _, s := range []string{statusNow, statusTrying, statusPlanned} {
		fmt.Fprintf(w, "- **%s**: %s\n", marks[s].Label, marks[s].Detail)
	}
	w.WriteString("\n")
}

// mdPlanned is every planned feature in one table, under the legend, before the chapters.
func (b *builder) mdPlanned(w *bytes.Buffer, lang string, t FeaturesText) {
	fmt.Fprintf(w, "## %s\n\n%s.\n\n", t.Planned, capitalise(t.PlannedDetail))
	fmt.Fprintf(w, "| %s | %s |\n| --- | --- |\n", t.Feature, t.What)
	for _, g := range b.featureList.Groups {
		for _, r := range g.Rows {
			if r.Status == statusPlanned {
				fmt.Fprintf(w, "| %s | %s |\n", mdCell(r.words(lang).Name), mdCell(r.words(lang).What))
			}
		}
	}
	w.WriteString("\n")
}

// capitalise starts a sentence of the site's text, which a legend's detail does not.
func capitalise(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// mdGroup is one chapter's table, each feature's name linked to its article.
func (b *builder) mdGroup(w *bytes.Buffer, lang string, g FeatureGroup, t FeaturesText) {
	v := b.featureGroup(lang, g, t, b.statusMarks(t))
	fmt.Fprintf(w, "## %s\n\n", v.Title)
	if v.Note != "" {
		fmt.Fprintf(w, "%s\n\n", v.Note)
	}
	fmt.Fprintf(w, "| %s | %s | %s | %s |\n| --- | --- | --- | --- |\n", t.Feature, t.What, t.Status, t.Card)
	for i, f := range v.Rows {
		name := mdCell(f.Name)
		if a := g.Rows[i].Article; a != "" {
			name = "[" + name + "](" + guideFromDocs + a + ".md)"
		}
		fmt.Fprintf(w, "| %s | %s | %s | %s |\n", name, mdCell(f.What), f.Mark.Label, f.Card)
	}
	w.WriteString("\n")
}

// mdStateTable is a table of board 252: where the app runs, or what Linux still needs.
func mdStateTable(w *bytes.Buffer, s StateTable) {
	fmt.Fprintf(w, "## %s\n\n%s\n\n", s.Title, s.Lead)
	fmt.Fprintf(w, "| %s | %s | %s |\n| --- | --- | --- |\n", s.Columns[0], s.Columns[1], s.Columns[2])
	for _, r := range s.Rows {
		fmt.Fprintf(w, "| %s | %s | %s |\n", mdCell(r.Name), r.Mark.Label, mdCell(r.What))
	}
	w.WriteString("\n")
}

// mdCell keeps a table's cell in its column.
func mdCell(s string) string {
	return strings.ReplaceAll(s, "|", `\|`)
}
