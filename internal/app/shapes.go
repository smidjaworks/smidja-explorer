package app

import (
	"time"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/shape"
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
