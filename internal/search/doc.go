package search

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	"reflib/internal/metadata"

	c "reflib/internal/contracts"
)

// The columns of the index (ADR 0045).
const (
	ColName    = "name"
	ColNote    = "note"
	ColTags    = "tags"
	ColSource  = "source"
	ColMeta    = "meta"
	ColSidecar = "sidecar"
	ColCaption = "caption"
)

// The fields a match is shown under: where in a column the text came
// from. The UI names them.
const (
	FieldName          = "name"
	FieldNote          = "note"
	FieldTag           = "tag"     // a confirmed tag's name or one of its aliases
	FieldCaption       = "caption" // a post's caption
	FieldAuthor        = "author"
	FieldHashtag       = "hashtag"
	FieldSiteTag       = "site_tag"
	FieldTitle         = "title"
	FieldDescription   = "description"
	FieldKeyword       = "keyword"
	FieldCreator       = "creator"
	FieldComment       = "comment"
	FieldPrompt        = "prompt" // an AI image's prompt, without its negative part
	FieldSidecarTag    = "sidecar_tag"
	FieldSidecarArtist = "sidecar_artist"
	FieldDescribed     = "described" // the description model's description of the picture, or one of its fields
)

// Part is one piece of a file's text, as written, with its column and field.
type Part struct {
	Column string
	Field  string
	Text   string
}

// Document is the text of one file, part by part, in the order the
// columns are shown in when a match is looked for.
type Document []Part

// Input is what a file's document is made from.
type Input struct {
	File     c.File
	Tags     []c.Tag              // the confirmed tags
	Aliases  map[c.TagID][]string // the aliases of those tags
	Sources  []c.Source
	Evidence []c.Evidence
}

// Build makes a file's document.
func Build(in Input) Document {
	d := Document{{Column: ColName, Field: FieldName, Text: in.File.Name}}
	d = d.add(ColNote, FieldNote, in.File.Note)
	for _, t := range in.Tags {
		d = d.add(ColTags, FieldTag, t.Name)
		for _, a := range in.Aliases[t.ID] {
			d = d.add(ColTags, FieldTag, a)
		}
		for _, other := range OtherNames(t) {
			d = d.add(ColTags, FieldTag, other)
		}
	}
	d = append(d, metaParts(in.Evidence)...)
	d = append(d, sidecarParts(in.Evidence)...)
	d = append(d, captionParts(in.Evidence)...)
	for _, s := range in.Sources {
		d = append(d, sourceParts(s)...)
	}
	return d
}

// add appends a part when its text holds something.
func (d Document) add(column, field, text string) Document {
	if strings.TrimSpace(text) == "" {
		return d
	}
	return append(d, Part{Column: column, Field: field, Text: text})
}

// Doc is the document as the index stores it: the parts of each column
// folded, in the index's form (runs of CJK characters as their pieces,
// IndexForm) and joined by line ends. The name is split at case
// changes too.
func (d Document) Doc(file c.FileID) c.SearchDoc {
	by := map[string][]string{}
	for _, p := range d {
		text := p.Text
		if p.Column == ColName {
			text = splitCase(text)
		}
		by[p.Column] = append(by[p.Column], IndexForm(Fold(text)))
	}
	col := func(name string) string { return strings.Join(by[name], "\n") }
	return c.SearchDoc{
		File: file, Name: col(ColName), Note: col(ColNote), Tags: col(ColTags), Source: col(ColSource),
		Meta: col(ColMeta), Sidecar: col(ColSidecar), Caption: col(ColCaption),
	}
}

// splitCase puts a space where a lower-case letter is followed by an
// upper-case one: "goldenArmor" is "golden Armor".
func splitCase(name string) string {
	var b strings.Builder
	prev := rune(0)
	for _, r := range name {
		if unicode.IsLower(prev) && unicode.IsUpper(r) {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
		prev = r
	}
	return b.String()
}

// sourceParts is what a post says: its caption, author, hashtags and the
// site's tags (phase 5 fetches posts; a source read from a name has an
// author at most).
func sourceParts(s c.Source) Document {
	d := Document{}.add(ColSource, FieldCaption, s.Caption)
	d = d.add(ColSource, FieldAuthor, s.Author)
	if s.AuthorHandle != s.Author {
		d = d.add(ColSource, FieldAuthor, s.AuthorHandle)
	}
	for _, h := range s.Hashtags {
		d = d.add(ColSource, FieldHashtag, h)
	}
	for _, t := range s.SiteTags {
		d = d.add(ColSource, FieldSiteTag, t.Text)
	}
	return d
}

// captionParts is what the description model wrote of the picture (ADR
// 0008, 0059): the description and its fields, in the caption column.
// Every model's description counts while its evidence is kept; the
// owner's own description (board 96) stands alone in place of them.
func captionParts(evidence []c.Evidence) Document {
	if own, ok := ownCaption(evidence); ok {
		return Document{}.add(ColCaption, FieldDescribed, own.Text)
	}
	d := Document{}
	for _, e := range evidence {
		if e.Producer != c.ProducerCaptioner || e.Kind != c.EvidenceCaption {
			continue
		}
		cp, ok := c.ReadCaption(e.Payload)
		if !ok {
			continue
		}
		d = d.add(ColCaption, FieldDescribed, cp.Text)
		names := make([]string, 0, len(cp.Fields))
		for name := range cp.Fields {
			names = append(names, name)
		}
		slices.Sort(names)
		for _, name := range names {
			d = d.add(ColCaption, FieldDescribed, cp.Fields[name])
		}
	}
	return d
}

// ownCaption is the owner's description of the file, if it has one.
func ownCaption(evidence []c.Evidence) (c.Caption, bool) {
	for _, e := range evidence {
		if e.Producer != c.ProducerManual || e.Kind != c.EvidenceOwnCaption {
			continue
		}
		if cp, ok := c.ReadCaption(e.Payload); ok && cp.Text != "" {
			return cp, true
		}
	}
	return c.Caption{}, false
}

// sidecarParts is what the sidecar files say: their raw tags and the
// artist a sidecar names.
func sidecarParts(evidence []c.Evidence) Document {
	d := Document{}
	for _, e := range evidence {
		if e.Producer != c.ProducerSidecar {
			continue
		}
		switch e.Kind {
		case c.EvidenceRawTags:
			var tags []c.RawTag
			_ = json.Unmarshal(e.Payload, &tags) // a payload that does not parse gives nothing
			for _, t := range tags {
				d = d.add(ColSidecar, FieldSidecarTag, t.Text)
			}
		case c.EvidenceSource:
			var claim c.SourceClaim
			_ = json.Unmarshal(e.Payload, &claim)
			d = d.add(ColSidecar, FieldSidecarArtist, claim.Artist)
		}
	}
	return d
}

// metaFields are the well-known fields of the embedded metadata the index
// holds, with the field each is shown under.
var metaFields = map[string]string{
	metadata.Title: FieldTitle, metadata.Description: FieldDescription, metadata.Creator: FieldCreator,
}

// metaParts is what the probe read inside the file: title, description,
// keywords and creator from XMP, IPTC and EXIF; the PNG text, a prompt
// without its negative part.
func metaParts(evidence []c.Evidence) Document {
	d := Document{}
	for _, e := range evidence {
		if e.Producer != c.ProducerMetadata || e.Kind != c.EvidenceMetadata {
			continue
		}
		var raw map[string]string
		if json.Unmarshal(e.Payload, &raw) != nil {
			continue
		}
		d = append(d, readMeta(metadata.Read(raw, time.UTC))...)
	}
	return d
}

// readMeta picks the indexed fields of read metadata.
func readMeta(m metadata.Metadata) Document {
	d := Document{}
	var fields []metadata.Field
	for _, p := range m.Parts {
		fields = append(fields, p.Fields...)
	}
	fields = append(fields, m.Other...)
	for _, f := range fields {
		d = append(d, metaField(f)...)
	}
	for _, k := range m.Keywords {
		d = d.add(ColMeta, FieldKeyword, k)
	}
	return d
}

// metaField is one field of the metadata as parts, or none.
func metaField(f metadata.Field) Document {
	if field, ok := metaFields[f.Code]; ok {
		return Document{}.add(ColMeta, field, f.Text)
	}
	if f.Origin != metadata.FromPNG {
		return nil
	}
	switch {
	case f.Code == metadata.Comment:
		return Document{}.add(ColMeta, FieldComment, f.Text)
	case f.Name == "parameters":
		return Document{}.add(ColMeta, FieldPrompt, PositivePrompt(f.Text))
	case f.Name == "prompt":
		return Document{}.add(ColMeta, FieldPrompt, graphPrompt(f.Text))
	}
	return nil
}

// PositivePrompt is the prompt of an A1111 `parameters` text: what comes
// before "Negative prompt:", or before the settings line when there is no
// negative part.
func PositivePrompt(parameters string) string {
	if at := strings.Index(parameters, "Negative prompt:"); at >= 0 {
		return strings.TrimSpace(parameters[:at])
	}
	if at := strings.Index(parameters, "\nSteps:"); at >= 0 {
		return strings.TrimSpace(parameters[:at])
	}
	return strings.TrimSpace(parameters)
}

// graphNode is one node of a ComfyUI graph, by what the index reads of it.
type graphNode struct {
	Inputs map[string]json.RawMessage `json:"inputs"`
}

// textInputs are the inputs of a node that hold a prompt: that of the
// usual text nodes, and the two of the SDXL encoder.
var textInputs = []string{"text", "text_g", "text_l"}

// graphPrompt is the text of a ComfyUI `prompt`, a graph of nodes: the
// text inputs of its nodes, without the nodes some node takes as its
// "negative". Text that is no graph is taken as it is; a graph that cannot
// be read, such as one the worker cut at its limit, gives none, as its
// negative part cannot be told.
func graphPrompt(prompt string) string {
	var nodes map[string]graphNode
	if json.Unmarshal([]byte(prompt), &nodes) != nil && json.Unmarshal([]byte(withoutNaN(prompt)), &nodes) != nil {
		if strings.HasPrefix(strings.TrimSpace(prompt), "{") {
			return ""
		}
		return prompt
	}
	negative := map[string]bool{}
	for _, n := range nodes {
		var link []any
		if json.Unmarshal(n.Inputs["negative"], &link) == nil && len(link) > 0 {
			if id, ok := link[0].(string); ok {
				negative[id] = true
			}
		}
	}
	return strings.Join(nodeTexts(nodes, negative), "\n")
}

// notNumbers are JSON strings, which stay, and the names Python's json
// writes for what is no number, which JSON does not know.
var notNumbers = regexp.MustCompile(`"(?:[^"\\]|\\.)*"|-?Infinity|NaN`)

// withoutNaN is a graph with those names outside its strings as null.
func withoutNaN(graph string) string {
	return notNumbers.ReplaceAllStringFunc(graph, func(m string) string {
		if m[0] == '"' {
			return m
		}
		return "null"
	})
}

// nodeTexts is the text inputs of the nodes not negative, in the order of
// their IDs, each text of a node once.
func nodeTexts(nodes map[string]graphNode, negative map[string]bool) []string {
	ids := make([]string, 0, len(nodes))
	for id := range nodes {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	var out []string
	for _, id := range ids {
		if !negative[id] {
			out = append(out, nodes[id].texts()...)
		}
	}
	return out
}

// texts is the prompts written in a node.
func (n graphNode) texts() []string {
	var out []string
	for _, input := range textInputs {
		var text string
		if json.Unmarshal(n.Inputs[input], &text) == nil && strings.TrimSpace(text) != "" && !slices.Contains(out, text) {
			out = append(out, text)
		}
	}
	return out
}
