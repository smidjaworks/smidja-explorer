package app

import (
	"slices"
	"strings"
	"time"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/shape"

	c "reflib/internal/contracts"
)

// The public shape (ADR 0062) made from the DTOs the window gets: the one
// place the two meet, so what the command line and an assistant read is
// what the window shows.

// shapeTime is a time in Unix milliseconds as the shape gives it; "" for
// none.
func shapeTime(atMs int64) string {
	if atMs == 0 {
		return ""
	}
	return time.UnixMilli(atMs).UTC().Format(time.RFC3339)
}

// shapeFields are a description's fields.
func shapeFields(fields []api.DescriptionField) []shape.DescriptionField {
	return conv.Map(fields, func(f api.DescriptionField) shape.DescriptionField {
		return shape.DescriptionField{Name: f.Name, Value: f.Value}
	})
}

// shapePosts are the posts a file is linked to.
func shapePosts(sources []api.Source) []shape.Post {
	return conv.Map(sources, func(s api.Source) shape.Post {
		return shape.Post{Site: s.Site, Artist: s.Artist, URL: s.PostURL, Caption: s.Caption, Posted: shapeTime(s.PostedMs)}
	})
}

// shapeMetadata is the metadata panel's parts.
func shapeMetadata(parts []api.MetadataPart) []shape.MetadataPart {
	return conv.Map(parts, func(p api.MetadataPart) shape.MetadataPart {
		return shape.MetadataPart{Code: p.Code, Fields: conv.Map(p.Fields, shapeMetadataField)}
	})
}

// shapeMetadataField is one value of the metadata panel.
func shapeMetadataField(f api.MetadataField) shape.MetadataField {
	out := shape.MetadataField{Code: f.Code, Origin: f.Origin, Name: f.Name, Text: f.Text, At: shapeTime(f.AtMs), Lat: f.Lat, Lon: f.Lon}
	if e := f.Exposure; e != (api.MetadataExposure{}) {
		out.Exposure = &shape.Exposure{Seconds: e.Seconds, FNumber: e.FNumber, ISO: e.ISO, FocalMm: e.FocalMm}
	}
	return out
}

// shapeStatus is the background work as the Queue shows it.
func shapeStatus(lib shape.Library, bg api.BackgroundState, jobs []api.JobStatus) shape.Status {
	out := shape.Status{
		Library: lib, Light: bg.Light, Heavy: bg.Heavy, Reason: bg.Reason, HeavyReason: bg.HeavyReason,
		Until: shapeTime(bg.UntilMs), PausedKinds: bg.PausedKinds, Jobs: conv.Map(jobs, shapeJob),
	}
	if out.PausedKinds == nil {
		out.PausedKinds = []string{}
	}
	return out
}

// shapeJob is one line of the Queue.
func shapeJob(j api.JobStatus) shape.Job {
	return shape.Job{
		Kind: j.Kind, Model: j.Model, State: j.State, Reason: j.Reason,
		Done: j.Done, Total: j.Total, Pending: j.Pending, Failed: j.Failed, Paused: j.Paused,
	}
}

// fileTag is a confirmed tag as the shape gives it, and as the metadata
// files beside the pictures carry it (ADR 0061 §5.3): its name, kind, how
// it was put on, and a character's series by name.
func fileTag(vocab map[c.TagID]c.Tag, t c.Tag, producers []string) shape.FileTag {
	out := shape.FileTag{Name: t.Name, Kind: string(t.Type), By: byOf(producers)}
	for _, id := range t.Series {
		if s, ok := vocab[id]; ok {
			out.Series = append(out.Series, s.Name)
		}
	}
	return out
}

// fileTags are a file's confirmed tags in the shape, by name.
func fileTags(vocab map[c.TagID]c.Tag, as []c.TagAssignment) []shape.FileTag {
	var out []shape.FileTag
	for _, a := range as {
		if t, ok := vocab[a.Tag]; ok && a.State == c.TagConfirmed {
			out = append(out, fileTag(vocab, t, a.Producers))
		}
	}
	slices.SortFunc(out, func(a, b shape.FileTag) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out
}
