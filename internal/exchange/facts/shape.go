package facts

import (
	"time"

	"reflib/internal/shape"

	c "reflib/internal/contracts"
)

// The view of the public JSON shape (ADR 0062): what smidja --json and the
// MCP tools say of a file's facts. The JSON sidecar carries its tags in
// the same shape (internal/exchange).

// ShapeTags are the confirmed tags as the shape gives them, keeping those
// shown says to, among a character's series too (an assistant never sees a
// never-send tag's name); nil shown keeps all.
func ShapeTags(f File, shown func(c.TagID) bool) []shape.FileTag {
	var out []shape.FileTag
	for _, t := range f.Confirmed() {
		if shown != nil {
			if !shown(t.ID) {
				continue
			}
			t.Series = t.seriesShown(shown)
		}
		out = append(out, ShapeTag(t))
	}
	return out
}

// seriesShown are the names of the series shown says to name; one whose
// tag is not known is not named.
func (t Tag) seriesShown(shown func(c.TagID) bool) []string {
	var out []string
	for i, name := range t.Series {
		if i < len(t.SeriesIDs) && shown(t.SeriesIDs[i]) {
			out = append(out, name)
		}
	}
	return out
}

// ShapeTag is one tag as the shape gives it.
func ShapeTag(t Tag) shape.FileTag {
	return shape.FileTag{Name: t.Name, Kind: t.Kind, By: t.By, Series: t.Series}
}

// ShapeSequence is the picture's place in its sequence, naming the other
// steps shown says to, and counting only them (an assistant never learns of a
// file it may not see); nil shown names all; nil for no sequence.
func ShapeSequence(f File, shown func(c.FileID) bool) *shape.Sequence {
	p := f.Sequence
	if p == nil {
		return nil
	}
	out := &shape.Sequence{Name: p.Name, Step: p.Step, Of: p.Steps, Role: p.Role}
	for i, name := range p.Names {
		if i == p.Step-1 {
			continue
		}
		if shown != nil && i < len(p.Files) && !shown(p.Files[i]) {
			out.Of--
			if i < p.Step-1 {
				out.Step--
			}
			continue
		}
		out.Others = append(out.Others, name)
	}
	return out
}

// ShapeSources are where the file came from: the address the system
// recorded, the posts it is linked to, and its batch by label.
func ShapeSources(f File, batch string) *shape.Sources {
	out := &shape.Sources{Posts: []shape.Post{}, Batch: batch}
	if f.Origin != nil {
		out.Origin = f.Origin.HostURL
	}
	for _, s := range f.Sources {
		out.Posts = append(out.Posts, shape.Post{
			Site: s.Site, Artist: s.Author, URL: s.PostURL, Caption: s.Caption, Posted: shapeTime(s.PostedAt),
		})
	}
	return out
}

// shapeTime is a time as the shape gives it; "" for none.
func shapeTime(at time.Time) string {
	if at.IsZero() {
		return ""
	}
	return at.UTC().Format(time.RFC3339)
}
