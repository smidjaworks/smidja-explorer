package app

import (
	"context"
	"encoding/json"
	"time"

	"reflib/internal/api"
	"reflib/internal/metadata"

	c "reflib/internal/contracts"
)

// FileMetadata reads the embedded metadata the probe stored as evidence
// (design board 31).
func (s *LibraryService) FileMetadata(id int64) (api.MetadataDTO, error) {
	ctx := context.Background()
	files, err := s.core.Lib.Files(ctx, []c.FileID{c.FileID(id)})
	if err != nil {
		return api.MetadataDTO{}, storeError(err, errFileUnknown())
	}
	if len(files) == 0 {
		return api.MetadataDTO{}, errFileUnknown()
	}
	f := files[0]
	switch {
	case f.Kind != c.KindImage:
		return noMetadata(api.MetadataNotImage), nil
	case !f.Probed:
		return noMetadata(api.MetadataNotRead), nil
	}
	raw, err := s.storedMetadata(ctx, f.ID)
	if err != nil {
		return api.MetadataDTO{}, err
	}
	m := metadata.Read(raw, time.Local)
	if m.Empty() {
		return noMetadata(api.MetadataNone), nil
	}
	return metadataDTO(m), nil
}

// storedMetadata is the probe's map; empty when the file carries none.
func (s *LibraryService) storedMetadata(ctx context.Context, file c.FileID) (map[string]string, error) {
	rows, err := s.core.Lib.EvidenceFor(ctx, file)
	if err != nil {
		return nil, storeError(err, errFileUnknown())
	}
	out := map[string]string{}
	for _, e := range rows {
		if e.Producer != c.ProducerMetadata || e.Kind != c.EvidenceMetadata {
			continue
		}
		if err := json.Unmarshal(e.Payload, &out); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func noMetadata(state string) api.MetadataDTO {
	return api.MetadataDTO{State: state, Parts: []api.MetadataPart{}, Keywords: []string{}, Other: []api.MetadataField{}}
}

func metadataDTO(m metadata.Metadata) api.MetadataDTO {
	return api.MetadataDTO{
		State: api.MetadataFound,
		Parts: mapSlice(m.Parts, func(p metadata.Part) api.MetadataPart {
			return api.MetadataPart{Code: p.Code, Fields: mapSlice(p.Fields, metadataField)}
		}),
		Keywords: m.Keywords,
		Other:    mapSlice(m.Other, metadataField),
	}
}

func metadataField(f metadata.Field) api.MetadataField {
	e := f.Exposure
	return api.MetadataField{
		Code: f.Code, Origin: f.Origin, Name: f.Name, Text: f.Text, Ms: ms(f.At),
		Exposure: api.MetadataExposure{Seconds: e.Seconds, FNumber: e.FNumber, ISO: e.ISO, FocalMm: e.FocalMm},
		Lat:      f.Lat, Lon: f.Lon,
	}
}
