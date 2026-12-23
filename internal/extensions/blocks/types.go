package blocks

import "encoding/json"

// Block is one checked block of a view: a pointer to one of the structs
// below, its JSON the schema's block (type and fields) with the few fields
// the app adds, each named so.
type Block interface {
	base() *Base
}

// Base is what every block has: its type and its optional id.
type Base struct {
	Type string `json:"type"`
	ID   string `json:"id,omitempty"`

	wire wireSize // of the block as the tool sent it, with those inside it
}

func (b *Base) base() *Base { return b }

// Confirm is an action's dialog before it is sent; a plain text on the wire
// is read as Text.
type Confirm struct {
	Text         string `json:"text"`
	Title        string `json:"title,omitempty"`
	ConfirmLabel string `json:"confirmLabel,omitempty"`
}

// UnmarshalJSON reads the text alone or the object.
func (c *Confirm) UnmarshalJSON(b []byte) error {
	if len(b) > 0 && b[0] == '"' {
		return json.Unmarshal(b, &c.Text)
	}
	type plain Confirm
	return json.Unmarshal(b, (*plain)(c))
}

// Action is an action item: a button of actions, a row's action, a form's
// submit, a card's foot.
type Action struct {
	ID       string   `json:"id"`
	Label    string   `json:"label"`
	Variant  string   `json:"variant,omitempty"`
	Icon     string   `json:"icon,omitempty"`
	IconOnly bool     `json:"iconOnly,omitempty"`
	Disabled bool     `json:"disabled,omitempty"`
	Why      string   `json:"why,omitempty"`
	Confirm  *Confirm `json:"confirm,omitempty"`
	Keys     string   `json:"keys,omitempty"`
}

// StatusValue is a state in a word: a list row's, a table cell's.
type StatusValue struct {
	Tone string `json:"tone,omitempty"`
	Text string `json:"text"`
}

// Heading is a title over the blocks that follow.
type Heading struct {
	Base
	Text  string `json:"text"`
	Level int    `json:"level,omitempty"`
	Count string `json:"count,omitempty"`
}

// Text is words; with Markdown, Tree is the subset parsed (the app's).
type Text struct {
	Base
	Text     string `json:"text"`
	Markdown bool   `json:"markdown,omitempty"`
	Muted    bool   `json:"muted,omitempty"`
	Tree     []Node `json:"tree,omitempty"`
}

// Snippet is text to copy as it is.
type Snippet struct {
	Base
	Text  string `json:"text"`
	Label string `json:"label,omitempty"`
}

// Field is a row of Fields.
type Field struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Copy  bool   `json:"copy,omitempty"`
	Mono  bool   `json:"mono,omitempty"`
	Link  string `json:"link,omitempty"`
}

// Fields is labels and their values.
type Fields struct {
	Base
	Items []Field `json:"items"`
}

// Fact is a box of Facts.
type Fact struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Note  string `json:"note,omitempty"`
	Tone  string `json:"tone,omitempty"`
}

// Facts is a few numbers side by side.
type Facts struct {
	Base
	Items   []Fact `json:"items"`
	Columns int    `json:"columns,omitempty"`
}

// Status is one state in words.
type Status struct {
	Base
	Tone   string  `json:"tone,omitempty"`
	Text   string  `json:"text"`
	Detail string  `json:"detail,omitempty"`
	Action *Action `json:"action,omitempty"`
}

// Notice is a message that stays. The app's own notices carry Code (one of
// the Code constants) and About, the block type it stands for, and no text of
// the tool's; More is how many notices past the view's three it stands for.
type Notice struct {
	Base
	Tone   string  `json:"tone,omitempty"`
	Text   string  `json:"text,omitempty"`
	Action *Action `json:"action,omitempty"`
	Code   string  `json:"code,omitempty"`
	About  string  `json:"about,omitempty"`
	More   int     `json:"more,omitempty"`
}

// Progress is how far something is; Value nil is going, length unknown.
type Progress struct {
	Base
	Value  *float64 `json:"value"`
	Text   string   `json:"text,omitempty"`
	Tone   string   `json:"tone,omitempty"`
	Cancel *Action  `json:"cancel,omitempty"`
}

// Empty is what a view shows when it has nothing.
type Empty struct {
	Base
	Title  string  `json:"title"`
	Text   string  `json:"text,omitempty"`
	Icon   string  `json:"icon,omitempty"`
	Action *Action `json:"action,omitempty"`
}

// ListItem is a row of List.
type ListItem struct {
	ID      string       `json:"id"`
	Title   string       `json:"title"`
	Detail  string       `json:"detail,omitempty"`
	Ref     *int64       `json:"ref,omitempty"`
	Icon    string       `json:"icon,omitempty"`
	Status  *StatusValue `json:"status,omitempty"`
	Actions []Action     `json:"actions,omitempty"`
}

// List is rows of one thing each.
type List struct {
	Base
	Items  []ListItem `json:"items"`
	Choose string     `json:"choose,omitempty"`
}

// Column is a column of Table.
type Column struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Kind  string `json:"kind,omitempty"`
	Align string `json:"align,omitempty"`
	Sort  *bool  `json:"sort,omitempty"`
	Width string `json:"width,omitempty"`
}

// Row is a row of Table; a cell's value by its column's kind.
type Row struct {
	ID      string                     `json:"id"`
	Cells   map[string]json.RawMessage `json:"cells"`
	Actions []Action                   `json:"actions,omitempty"`
}

// SortBy is a table's starting sort.
type SortBy struct {
	Column     string `json:"column"`
	Descending bool   `json:"descending,omitempty"`
}

// Table is rows with columns.
type Table struct {
	Base
	Columns []Column `json:"columns"`
	Rows    []Row    `json:"rows"`
	SortBy  *SortBy  `json:"sortBy,omitempty"`
	Choose  string   `json:"choose,omitempty"`
	Select  string   `json:"select,omitempty"`
	Menu    []Action `json:"menu,omitempty"`
}

// Option is a choice of a select or segmented field.
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// FormField is a field of Form; Value by its kind.
type FormField struct {
	Name        string          `json:"name"`
	Kind        string          `json:"kind"`
	Label       string          `json:"label"`
	Hint        string          `json:"hint,omitempty"`
	Value       json.RawMessage `json:"value,omitempty"`
	Required    bool            `json:"required,omitempty"`
	Disabled    bool            `json:"disabled,omitempty"`
	Placeholder string          `json:"placeholder,omitempty"`
	MaxLength   int             `json:"maxLength,omitempty"`
	Pattern     string          `json:"pattern,omitempty"`
	Rows        int             `json:"rows,omitempty"`
	Min         *float64        `json:"min,omitempty"`
	Max         *float64        `json:"max,omitempty"`
	Step        *float64        `json:"step,omitempty"`
	Unit        string          `json:"unit,omitempty"`
	Options     []Option        `json:"options,omitempty"`
	Sends       bool            `json:"sends,omitempty"`
	Create      bool            `json:"create,omitempty"`
}

// Form is fields and one submit.
type Form struct {
	Base
	Fields []FormField `json:"fields"`
	Submit *Action     `json:"submit,omitempty"`
	Cancel *Action     `json:"cancel,omitempty"`
}

// Actions is a row of buttons.
type Actions struct {
	Base
	Items []Action `json:"items"`
	Align string   `json:"align,omitempty"`
}

// Section is a group that folds.
type Section struct {
	Base
	Title  string  `json:"title"`
	Count  string  `json:"count,omitempty"`
	Open   *bool   `json:"open,omitempty"`
	Blocks []Block `json:"blocks"`
}

// Card is a raised box of one thing.
type Card struct {
	Base
	Title   string   `json:"title,omitempty"`
	Note    string   `json:"note,omitempty"`
	Blocks  []Block  `json:"blocks"`
	Actions []Action `json:"actions,omitempty"`
}

// Hotspot is a place on an Image that does something. Spot (the app's) is
// its place in the tool's list, sent as a press's values.spot; written only
// when the check left a hotspot before it out, so its place among those
// drawn is another.
type Hotspot struct {
	Shape  string    `json:"shape"`
	Coords []float64 `json:"coords"`
	Label  string    `json:"label"`
	Action string    `json:"action,omitempty"`
	Ref    *int64    `json:"ref,omitempty"`
	Spot   *int      `json:"spot,omitempty"`
}

// Image is a picture the tool made; Data is base64. Src (the app's) is the
// address the app serves its bytes from, in the view handed to the UI, which
// carries no Data (Served).
type Image struct {
	Base
	Mime      string    `json:"mime"`
	Data      string    `json:"data,omitempty"`
	Src       string    `json:"src,omitempty"`
	Width     int       `json:"width"`
	Height    int       `json:"height"`
	Alt       string    `json:"alt"`
	Caption   string    `json:"caption,omitempty"`
	Hotspots  []Hotspot `json:"hotspots,omitempty"`
	Clickable string    `json:"clickable,omitempty"`
	Zoom      bool      `json:"zoom,omitempty"`

	sum string // Sum, worked out once by the check
}

// Axis is a chart's axis.
type Axis struct {
	Label string `json:"label,omitempty"`
	Type  string `json:"type,omitempty"`
}

// Point is a point of a series; X a number or a category.
type Point struct {
	X      json.RawMessage `json:"x"`
	Y      float64         `json:"y"`
	Action string          `json:"action,omitempty"`
	Ref    *int64          `json:"ref,omitempty"`
}

// Series is a named line of points.
type Series struct {
	Name   string  `json:"name"`
	Points []Point `json:"points"`
}

// Chart is numbers drawn.
type Chart struct {
	Base
	Kind    string   `json:"kind"`
	Title   string   `json:"title,omitempty"`
	X       *Axis    `json:"x,omitempty"`
	Y       *Axis    `json:"y,omitempty"`
	Stacked bool     `json:"stacked,omitempty"`
	Series  []Series `json:"series"`
}

// Canvas is the extension's own component in a closed frame. Src (the
// app's, never the tool's: the check empties it) is where the app serves
// it from, set by the place that keeps the view (canvases.go).
type Canvas struct {
	Base
	Component string          `json:"component,omitempty"`
	HTML      string          `json:"html,omitempty"`
	Height    int             `json:"height,omitempty"`
	Data      json.RawMessage `json:"data,omitempty"`
	Src       string          `json:"src,omitempty"`
}

// Files is files of the library as tiles; Hidden (the app's) is how many
// refs were left out, drawn as "N files are not shown".
type Files struct {
	Base
	Refs   []int64 `json:"refs"`
	Size   string  `json:"size,omitempty"`
	Select string  `json:"select,omitempty"`
	Open   *bool   `json:"open,omitempty"`
	Hidden int     `json:"hidden,omitempty"`
}

// Tags is tag names as chips; which the library has is the view's KnownTags.
type Tags struct {
	Base
	Names      []string  `json:"names"`
	Action     string    `json:"action,omitempty"`
	Confidence []float64 `json:"confidence,omitempty"`
}

// Colour is a swatch of Swatches.
type Colour struct {
	Hex   string   `json:"hex"`
	Share *float64 `json:"share,omitempty"`
	Label string   `json:"label,omitempty"`
}

// Swatches is colours.
type Swatches struct {
	Base
	Colours []Colour `json:"colours"`
	Size    string   `json:"size,omitempty"`
	Strip   bool     `json:"strip,omitempty"`
	Action  string   `json:"action,omitempty"`
}
