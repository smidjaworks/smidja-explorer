package site

// Config is site/site.json: what the site says of the app that is not a sentence in a language.
type Config struct {
	// Name is the app's name as the site writes it, in the Wordmark and the titles (board 143, D8).
	Name string `json:"name"`
	// Version is the version the site and the guide are written for.
	Version string `json:"version"`
	// Installer and Zip are the addresses of the release's files; empty until a release is published, when the
	// download page says so in place of the buttons.
	Installer string `json:"installer"`
	Zip       string `json:"zip"`
	// Sums is the release's SHA256SUMS, shown under the buttons.
	Sums string `json:"sums"`
}

// Released reports whether the download page offers files.
func (c Config) Released() bool { return c.Installer != "" }

// Text is site/text/<language>.json: every sentence of the site's own pages in one language. The guide's
// articles are in docs/guide; nothing here repeats them.
type Text struct {
	Lang     string        `json:"lang"`
	Nav      NavText       `json:"nav"`
	Home     HomeText      `json:"home"`
	Shots    ShotsText     `json:"shots"`
	Features FeaturesText  `json:"features"`
	Download DownloadText  `json:"download"`
	Guide    GuideText     `json:"guide"`
	Credits  CreditsText   `json:"credits"`
	Footer   FooterText    `json:"footer"`
	Chapters []ChapterText `json:"chapters"`
}

// NavText is the words of the header, the rails and the links between pages.
type NavText struct {
	Language      string `json:"language"`
	Pages         string `json:"pages"`
	Menu          string `json:"menu"`
	Home          string `json:"home"`
	Screenshots   string `json:"screenshots"`
	Features      string `json:"features"`
	Guide         string `json:"guide"`
	Download      string `json:"download"`
	Privacy       string `json:"privacy"`
	Credits       string `json:"credits"`
	Contents      string `json:"contents"`
	GuideContents string `json:"guideContents"`
	OnThisPage    string `json:"onThisPage"`
	Previous      string `json:"previous"`
	Next          string `json:"next"`
	OtherArticles string `json:"otherArticles"`
	Related       string `json:"related"`
	Close         string `json:"close"`
	Of            string `json:"of"`
	Skip          string `json:"skip"`
	ForVersion    string `json:"forVersion"`
	Minutes       Plural `json:"minutes"`
	Note          string `json:"note"`
	Tip           string `json:"tip"`
	Caution       string `json:"caution"`
	// Script is what a page's extension blocks say without script: their examples are drawn by it.
	Script string `json:"script"`
}

// Plural is a counted sentence in the forms of Intl.PluralRules, with {n} for the count.
type Plural struct {
	One   string `json:"one"`
	Few   string `json:"few,omitempty"`
	Many  string `json:"many,omitempty"`
	Other string `json:"other"`
}

// HomeText is the home page (board 143).
type HomeText struct {
	Title        string        `json:"title"`
	Kicker       string        `json:"kicker"`
	Heading      string        `json:"heading"`
	Lead         string        `json:"lead"`
	Points       []string      `json:"points"`
	ReadGuide    string        `json:"readGuide"`
	Why          string        `json:"why"`
	Cards        []CardText    `json:"cards"`
	Features     []FeatureText `json:"features"`
	PrivacyTitle string        `json:"privacyTitle"`
	PrivacyLead  string        `json:"privacyLead"`
	Facts        []FactText    `json:"facts"`
	PrivacyMore  string        `json:"privacyMore"`
	TryTitle     string        `json:"tryTitle"`
	TryLead      string        `json:"tryLead"`
	TryMore      string        `json:"tryMore"`
	// The v2's parts (boards 185 to 187): the showcase's screens, the credit under the wall, the story's name and
	// the search to try.
	ShowLabel       string     `json:"showLabel"`
	Show            []ShowText `json:"show"`
	PicturesCredit  string     `json:"picturesCredit"`
	StoryLabel      string     `json:"storyLabel"`
	DemoTitle       string     `json:"demoTitle"`
	DemoLead        string     `json:"demoLead"`
	DemoLabel       string     `json:"demoLabel"`
	DemoPlaceholder string     `json:"demoPlaceholder"`
	DemoSamples     string     `json:"demoSamples"`
	DemoCount       string     `json:"demoCount"`
	DemoAll         string     `json:"demoAll"`
	DemoEmpty       string     `json:"demoEmpty"`
	DemoCredit      string     `json:"demoCredit"`
	// Extensions is the band that says what extensions are (board 204).
	Extensions ExtensionsText `json:"extensions"`
}

// ExtensionsText is the home page's Extensions band (board 204): a FeatureBlock whose figure is an extension's
// panel as the app draws it, the dead-link checker's answer, on pictures of the demo library.
type ExtensionsText struct {
	Kicker string   `json:"kicker"`
	Title  string   `json:"title"`
	Text   string   `json:"text"`
	Points []string `json:"points"`
	More   string   `json:"more"`
	Alt    string   `json:"alt"`
	Panel  struct {
		Name   string `json:"name"`
		View   string `json:"view"`
		Status string `json:"status"`
		Rows   []struct {
			Picture int    `json:"picture"`
			Detail  string `json:"detail"`
		} `json:"rows"`
		Tag   string `json:"tag"`
		Close string `json:"close"`
		From  string `json:"from"`
	} `json:"panel"`
}

// ShowText is one screen of the hero's Showcase: its tab's word and icon, its screenshot and alt text.
type ShowText struct {
	Label string `json:"label"`
	Icon  string `json:"icon"`
	Shot  string `json:"shot"`
	Alt   string `json:"alt"`
}

// CardText is one level 2 Card: a title and its lead.
type CardText struct {
	Title string `json:"title"`
	Lead  string `json:"lead"`
}

// FeatureText is one FeatureBlock of the home page, its screenshot by file name in site/img/<language>/.
type FeatureText struct {
	Kicker string   `json:"kicker"`
	Title  string   `json:"title"`
	Text   string   `json:"text"`
	Points []string `json:"points"`
	Shot   string   `json:"shot"`
	Alt    string   `json:"alt"`
	// Mark is where on the screenshot the numbered mark points at what the words name, in percent across and
	// down (board 185, D4); none is no mark.
	Mark []int `json:"mark,omitempty"`
	// Spots are where on the screenshot each point is seen, in percent across and down, in the points' order; an
	// empty one is a point the screen does not show (board 203).
	Spots [][]int `json:"spots,omitempty"`
}

// FactText is one of the Facts: a label over its value, a note under it.
type FactText struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Note  string `json:"note"`
}

// ShotsText is the Screenshots page (board 164).
type ShotsText struct {
	Title   string     `json:"title"`
	Lead    string     `json:"lead"`
	Credits string     `json:"credits"`
	Items   []ShotText `json:"items"`
}

// ShotText is one screenshot: its file in site/img/<language>/, its alt text and caption.
type ShotText struct {
	File    string `json:"file"`
	Alt     string `json:"alt"`
	Caption string `json:"caption"`
}

// DownloadText is what the download block of the Download page says (board 145).
type DownloadText struct {
	Title           string `json:"title"`
	Installer       string `json:"installer"`
	InstallerDetail string `json:"installerDetail"`
	Zip             string `json:"zip"`
	ZipDetail       string `json:"zipDetail"`
	NotYet          string `json:"notYet"`
	NotYetBody      string `json:"notYetBody"`
	Sums            string `json:"sums"`
	Hero            string `json:"hero"`
	HeroDetail      string `json:"heroDetail"`
}

// GuideText is the guide's home and its search (board 165).
type GuideText struct {
	Title       string `json:"title"`
	Lead        string `json:"lead"`
	Search      string `json:"search"`
	Matches     Plural `json:"matches"`
	Nothing     string `json:"nothing"`
	NothingBody string `json:"nothingBody"`
}

// CreditsText is the Picture credits page.
type CreditsText struct {
	Title string `json:"title"`
	Lead  string `json:"lead"`
	Made  string `json:"made"`
	From  string `json:"from"`
	Maker string `json:"maker"`
}

// FooterText is the SiteFooter's words.
type FooterText struct {
	About        string `json:"about"`
	Note         string `json:"note"`
	Product      string `json:"product"`
	Guide        string `json:"guide"`
	Project      string `json:"project"`
	ReleaseNotes string `json:"releaseNotes"`
	Requirements string `json:"requirements"`
}

// ChapterText is a chapter of docs/guide/outline.md in one language: Key is its English name as the outline
// writes it.
type ChapterText struct {
	Key   string `json:"key"`
	Title string `json:"title"`
	Lead  string `json:"lead"`
}
