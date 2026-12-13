package api

// The user guide in the Guide tab (boards 138 to 142, ADR 0064): built into
// the app, in English and Czech, the articles of docs/guide drawn by the
// design system's components from the blocks below.

// RouteGuidePicture serves an article's picture: /guidepicture/<lang>/<file>,
// from the guide built into the app; nothing else.
const RouteGuidePicture = "/guidepicture/"

// The kinds of GuideBlock.
const (
	GuideParagraph = "paragraph"
	GuideHeading   = "heading" // Level 2 (a section, with its ID) or 3
	GuideRelated   = "related" // the heading of the Related links, named in the UI's language
	GuideList      = "list"    // Items, Ordered
	GuideCallout   = "callout" // Tone (note, tip, caution), Title, Blocks
	GuideFigure    = "figure"  // Src, Width, Height, Text the caption
	GuideKeys      = "keys"    // Rows: Keys and Value
	GuideProps     = "props"   // Rows: Label, Value, Mono
	GuideFacts     = "facts"   // Rows: Label, Value, Note
	GuideCode      = "code"    // Text, to copy
	GuideWeb       = "web"     // a part drawn only by the guide on the web (the extensions' blocks)
)

// GuideSpan is a match of the search in a run's text, in UTF-16 units.
type GuideSpan struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// GuideRun is a piece of a paragraph's text and how it is set: bold (words
// on screen), italic, code, a key (a key Badge), or a link to another article
// by its ID and section, or to the web.
type GuideRun struct {
	Text    string      `json:"text"`
	Strong  bool        `json:"strong,omitempty"`
	Em      bool        `json:"em,omitempty"`
	Code    bool        `json:"code,omitempty"`
	Key     bool        `json:"key,omitempty"`
	Article string      `json:"article,omitempty"`
	Section string      `json:"section,omitempty"`
	Href    string      `json:"href,omitempty"`
	Marks   []GuideSpan `json:"marks"`
}

// GuideRow is a row of a keys block, a property list or facts.
type GuideRow struct {
	Keys  []string `json:"keys"`
	Label string   `json:"label"`
	Value string   `json:"value"`
	Note  string   `json:"note"`
	Mono  bool     `json:"mono"`
}

// GuideItem is an item of a list: its blocks.
type GuideItem struct {
	Blocks []GuideBlock `json:"blocks"`
}

// GuideBlock is one block of an article; Kind says which fields it uses.
type GuideBlock struct {
	Kind    string       `json:"kind"`
	Level   int          `json:"level,omitempty"`
	ID      string       `json:"id,omitempty"`
	Runs    []GuideRun   `json:"runs"`
	Ordered bool         `json:"ordered,omitempty"`
	Items   []GuideItem  `json:"items"`
	Tone    string       `json:"tone,omitempty"`
	Title   string       `json:"title,omitempty"`
	Blocks  []GuideBlock `json:"blocks"`
	Src     string       `json:"src,omitempty"`
	Width   int          `json:"width,omitempty"`
	Height  int          `json:"height,omitempty"`
	Text    string       `json:"text,omitempty"`
	Rows    []GuideRow   `json:"rows"`
}

// GuideEntry names an article in the contents, a PageNav or a link.
type GuideEntry struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// GuideChapter is a chapter of the contents, in the outline's order.
type GuideChapter struct {
	Title    string       `json:"title"`
	Articles []GuideEntry `json:"articles"`
}

// GuideContents is the guide in one language: its chapters, and the version
// of the app it was written for.
type GuideContents struct {
	Version  string         `json:"version"`
	Chapters []GuideChapter `json:"chapters"`
}

// GuideSection is an h2 of an article, for On this page.
type GuideSection struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// GuideArticle is one article, with the words searched for marked: Matches
// counts the marks, in the title, the lead and the blocks.
type GuideArticle struct {
	ID         string         `json:"id"`
	Chapter    string         `json:"chapter"`
	Title      string         `json:"title"`
	TitleMarks []GuideSpan    `json:"titleMarks"`
	Lead       string         `json:"lead"`
	LeadMarks  []GuideSpan    `json:"leadMarks"`
	Version    string         `json:"version"`
	Minutes    int            `json:"minutes"`
	Blocks     []GuideBlock   `json:"blocks"`
	Sections   []GuideSection `json:"sections"`
	Prev       GuideEntry     `json:"prev"` // ID empty at the first article
	Next       GuideEntry     `json:"next"` // ID empty at the last
	Matches    int            `json:"matches"`
}

// GuideHit is an article the search found: the section that matched most
// (none when only the title or lead did) and how many matches it holds.
type GuideHit struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Section      string `json:"section"`
	SectionTitle string `json:"sectionTitle"`
	Matches      int    `json:"matches"`
}

// GuideAPI is the guide's calls. lang is "en" or "cs"; any other is English.
type GuideAPI interface {
	// Contents is the guide's chapters and articles.
	Contents(lang string) GuideContents
	// Article is an article by its ID ("guide.views"), the words of query
	// marked; not_found for an ID the guide does not have.
	Article(lang, id, query string) (GuideArticle, error)
	// Search finds the articles that hold every word of query, the best
	// first: a match in the title over one in the lead over one in the text.
	Search(lang, query string) []GuideHit
}
