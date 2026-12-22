package app

import (
	"encoding/json"
	"testing"

	"reflib/internal/extensions"

	c "reflib/internal/contracts"
)

// The place a picture was taken is given to an extension apart from the
// other metadata, never among its fields.
func TestThePlaceIsGivenApartFromTheMetadata(t *testing.T) {
	t.Parallel()
	r, _, _ := photoRig(t)
	payload, err := json.Marshal(map[string]string{
		"exif.Make": "Canon", "exif.Model": "EOS R5",
		"exif.GPSLatitude": "48/1 51/1 2990/100", "exif.GPSLatitudeRef": "N",
		"exif.GPSLongitude": "2/1 17/1 4020/100", "exif.GPSLongitudeRef": "E",
	})
	must(t, err)
	file := r.files[0]
	must(t, r.lib.SetProbe(tctx, file, c.ProbeInfo{Width: 10, Height: 10, MD5: "x"}))
	must(t, r.lib.PutEvidence(tctx, []c.Evidence{{
		File: file, View: c.ViewRef{Kind: c.ViewImage}, Producer: c.ProducerMetadata, Kind: c.EvidenceMetadata, Payload: payload,
	}}))
	var out extensions.GivenFile
	(&giving{k: r.core}).metadataOf(tctx, &out, c.File{ID: file})
	if out.Location == nil || out.Location.Lat < 48.8 || out.Location.Lat > 48.9 || out.Location.Lon < 2.2 || out.Location.Lon > 2.3 {
		t.Errorf("the place: %+v, want 48.86, 2.29", out.Location)
	}
	fields := 0
	for _, part := range out.Metadata {
		for _, f := range part.Fields {
			fields++
			if f.Value == "" {
				t.Errorf("%s has an empty field %q", part.Part, f.Label)
			}
		}
	}
	if fields == 0 {
		t.Error("the camera's fields are not given")
	}
}
