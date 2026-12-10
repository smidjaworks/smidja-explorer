package app

import (
	"context"
	"encoding/json"
	"time"

	"reflib/internal/api"
	"reflib/internal/conv"
	"reflib/internal/metadata"

	c "reflib/internal/contracts"
)

// FileMetadata reads the embedded metadata the probe stored as evidence
// (design board 31).
func (s *LibraryService) FileMetadata(id int64) (api.Metadata, error) {
	return s.core.fileMetadata(context.Background(), c.FileID(id))
}

// fileMetadata is the file's embedded metadata as the viewer shows it.
func (k *Core) fileMetadata(ctx context.Context, id c.FileID) (api.Metadata, error) {
	f, err := k.File(ctx, id)
	if err != nil {
		return api.Metadata{}, err
	}
	switch {
	case f.Kind != c.KindImage:
		return noMetadata(api.MetadataNotImage), nil
	case !f.Probed:
		return noMetadata(api.MetadataNotRead), nil
	}
	raw, err := k.storedMetadata(ctx, f.ID)
	if err != nil {
		return api.Metadata{}, err
	}
	m := metadata.Read(raw, time.Local)
	if m.Empty() {
		return noMetadata(api.MetadataNone), nil
	}
	out := metadataDTO(m)
	if !m.Place.Empty() {
		out.Photo, err = k.isPhoto(ctx, f.ID)
	}
	return out, err
}

// isPhoto says whether a picture is a photo, by the one test the photo
// tagger's role has (ADR 0047 §3, FilesMatching): photo confirmed on it,
// or not rejected and its folder's rule says always, or its medium's score
// for photo at the role's least or more.
func (k *Core) isPhoto(ctx context.Context, file c.FileID) (bool, error) {
	when := photoWhen
	if role, ok := k.activeRoles()[c.RoleTaggerImagePhoto]; ok && role.When != nil {
		when = *role.When
	}
	model, err := k.Embedder(ctx)
	if err != nil {
		return false, storeError(err, errNotBuilt())
	}
	answers, err := k.Lib.FilesMatching(ctx, []c.FileID{file}, c.RoleTaggerImagePhoto, roleCondition(&when, model))
	if err != nil {
		return false, storeError(err, errFileUnknown())
	}
	return answers[file] == c.MatchYes, nil
}

// storedMetadata is the probe's map; empty when the file carries none.
func (k *Core) storedMetadata(ctx context.Context, file c.FileID) (map[string]string, error) {
	rows, err := k.Lib.EvidenceFor(ctx, file)
	if err != nil {
		return nil, storeError(err, errFileUnknown())
	}
	out := map[string]string{}
	for _, e := range rows {
		if e.Producer != c.ProducerMetadata || e.Kind != c.EvidenceMetadata {
			continue
		}
		if err := json.Unmarshal(e.Payload, &out); err != nil {
			return nil, storeError(err, errFileUnknown())
		}
	}
	return out, nil
}

func noMetadata(state string) api.Metadata {
	return api.Metadata{State: state, Parts: []api.MetadataPart{}, Keywords: []string{}, Other: []api.MetadataField{}}
}

func metadataDTO(m metadata.Metadata) api.Metadata {
	return api.Metadata{
		State: api.MetadataFound,
		Parts: conv.Map(m.Parts, func(p metadata.Part) api.MetadataPart {
			return api.MetadataPart{Code: p.Code, Fields: conv.Map(p.Fields, metadataField)}
		}),

		Keywords: orEmpty(m.Keywords),
		Other:    conv.Map(m.Other, metadataField),
		Place:    metadataPlace(m.Place),
	}
}

func metadataPlace(p metadata.Place) api.MetadataPlace {
	return api.MetadataPlace{
		HasPosition: p.HasPosition, Lat: p.Lat, Lon: p.Lon, HasAltitude: p.HasAltitude, AltitudeM: p.Altitude,
		Sublocation: p.Sublocation, City: p.City, State: p.State, Country: p.Country,
	}
}

func metadataField(f metadata.Field) api.MetadataField {
	e := f.Exposure
	return api.MetadataField{
		Code: f.Code, Origin: f.Origin, Name: f.Name, Text: f.Text, AtMs: ms(f.At),
		Exposure: api.MetadataExposure{Seconds: e.Seconds, FNumber: e.FNumber, ISO: e.ISO, FocalMm: e.FocalMm},
		Lat:      f.Lat, Lon: f.Lon,
	}
}

func orEmpty(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}
