package app

import (
	"encoding/json"
	"testing"

	c "reflib/internal/contracts"
	"reflib/internal/metadata"
	"reflib/internal/shape"
)

// An assistant is never told where a picture was taken; the owner's own
// commands are (ADR 0067).
func TestAnAssistantIsNotToldWhereAPictureWasTaken(t *testing.T) {
	t.Parallel()
	r, _, _ := photoRig(t)
	payload, _ := json.Marshal(map[string]string{
		"exif.Make": "Canon", "exif.Model": "EOS R5",
		"exif.GPSLatitude": "48/1 51/1 2990/100", "exif.GPSLatitudeRef": "N",
		"exif.GPSLongitude": "2/1 17/1 4020/100", "exif.GPSLongitudeRef": "E",
	})
	file := r.files[0]
	must(t, r.lib.SetProbe(tctx, file, c.ProbeInfo{Width: 10, Height: 10, MD5: "x"}))
	must(t, r.lib.PutEvidence(tctx, []c.Evidence{{
		File: file, View: c.ViewRef{Kind: c.ViewImage}, Producer: c.ProducerMetadata, Kind: c.EvidenceMetadata, Payload: payload,
	}}))
	a := &Assistant{k: r.core}
	for _, owner := range []bool{false, true} {
		parts, err := a.metadataOf(tctx, file, owner)
		must(t, err)
		if got := hasLocation(parts); got != owner {
			t.Errorf("owner %v: a position sent is %v, in %+v", owner, got, parts)
		}
		if len(parts) == 0 {
			t.Errorf("owner %v: the camera's other fields are gone", owner)
		}
	}
}

// hasLocation says whether any field of the parts is a position.
func hasLocation(parts []shape.MetadataPart) bool {
	for _, p := range parts {
		for _, f := range p.Fields {
			if f.Code == metadata.Location || f.Lat != 0 || f.Lon != 0 {
				return true
			}
		}
	}
	return false
}
