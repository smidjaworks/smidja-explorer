package search

import (
	"encoding/json"
	"strings"
	"testing"

	c "reflib/internal/contracts"
)

// The description model's description and its fields go in the caption
// column (ADR 0059); a payload that does not read, and other producers'
// captions, add nothing.
func TestTheDescriptionsAreInTheCaptionColumn(t *testing.T) {
	cp, err := json.Marshal(c.Caption{Text: "A knight at dusk", Fields: map[string]string{"setting": "a ruined castle", "style": "oil painting"}})
	if err != nil {
		t.Fatal(err)
	}
	d := Build(Input{File: c.File{Name: "x.png"}, Evidence: []c.Evidence{
		{Producer: c.ProducerCaptioner, Kind: c.EvidenceCaption, Payload: cp},
		{Producer: c.ProducerCaptioner, Kind: c.EvidenceCaption, Payload: json.RawMessage(`{"text":`)},
		{Producer: c.ProducerTagger, Kind: c.EvidenceCaption, Payload: cp},
	}})
	var got []string
	for _, p := range d {
		if p.Column == ColCaption {
			if p.Field != FieldDescribed {
				t.Errorf("field %q", p.Field)
			}
			got = append(got, p.Text)
		}
	}
	if strings.Join(got, "|") != "A knight at dusk|a ruined castle|oil painting" {
		t.Errorf("caption parts %q", got)
	}
	hit, ok := Where(d, Parse("castle").Words, Line)
	if !ok || hit.Field != FieldDescribed {
		t.Errorf("a word of a field is not found: %+v", hit)
	}
}

// The owner's own description stands in place of every model's in the
// caption column (board 96).
func TestTheOwnersDescriptionStandsInPlace(t *testing.T) {
	d := Build(Input{File: c.File{Name: "x.png"}, Evidence: []c.Evidence{
		{Producer: c.ProducerCaptioner, Kind: c.EvidenceCaption, Payload: json.RawMessage(`{"text":"A fox."}`)},
		{Producer: c.ProducerManual, Kind: c.EvidenceOwnCaption, Payload: json.RawMessage(`{"text":"My wolf."}`)},
	}})
	var got []string
	for _, p := range d {
		if p.Column == ColCaption {
			got = append(got, p.Text)
		}
	}
	if strings.Join(got, "|") != "My wolf." {
		t.Errorf("caption parts %q", got)
	}
}
