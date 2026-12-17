package app

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"reflib/internal/api"

	c "reflib/internal/contracts"
)

func TestFileMetadataSaysWhatIsKnown(t *testing.T) {
	t.Parallel()
	ctx := tctx
	core, _, root := newCore(t)
	o := openRoot(t, core, root)
	png, text := c.FileID(o.rows[0].ID), o.rows[2].ID

	state := func(id int64) api.Metadata {
		t.Helper()
		m, err := o.lib.FileMetadata(id)
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	if m := state(text); m.State != api.MetadataNotImage || m.Parts == nil || m.Keywords == nil || m.Other == nil {
		t.Errorf("a text file: %+v", m)
	}
	if m := state(int64(png)); m.State != api.MetadataNotRead {
		t.Errorf("before the probe: %+v", m)
	}
	if err := core.Lib.SetProbe(ctx, png, c.ProbeInfo{Width: 10, Height: 10, MD5: "x"}); err != nil {
		t.Fatal(err)
	}
	if m := state(int64(png)); m.State != api.MetadataNone {
		t.Errorf("probed, nothing in it: %+v", m)
	}

	payload, _ := json.Marshal(map[string]string{
		"exif.DateTimeOriginal": "2024:09:03 14:22:05",
		"exif.OffsetTime":       "+02:00",
		"exif.ExposureTime":     "1/250",
		"png.parameters":        "a prompt",
	})
	err := core.Lib.PutEvidence(ctx, []c.Evidence{{
		File: png, View: c.ViewRef{Kind: c.ViewImage}, Producer: c.ProducerMetadata, Kind: c.EvidenceMetadata, Payload: payload,
	}})
	if err != nil {
		t.Fatal(err)
	}
	m := state(int64(png))
	if m.State != api.MetadataFound || len(m.Parts) != 2 || m.Parts[0].Code != "camera" || m.Parts[1].Code != "text" {
		t.Fatalf("with metadata: %+v", m)
	}
	taken := time.Date(2024, 9, 3, 14, 22, 5, 0, time.Local).UnixMilli()
	if f := m.Parts[0].Fields[0]; f.Code != "taken" || f.AtMs != taken {
		t.Errorf("taken: %+v", f)
	}
	if f := m.Parts[0].Fields[1]; f.Code != "exposure" || f.Exposure.Seconds != 0.004 {
		t.Errorf("exposure: %+v", f)
	}
	if len(m.Other) != 1 || m.Other[0].Name != "OffsetTime" || m.Keywords == nil {
		t.Errorf("other: %+v", m.Other)
	}

	if _, err := o.lib.FileMetadata(999); code(err) != api.APINotFound {
		t.Errorf("an unknown file: %v", err)
	}
}

// panelOf is a panel with no order and nothing hidden, as the UI first gets it.
func panelOf(p api.Panel) api.Panel {
	p.Order, p.Hidden, p.Extensions = []string{}, []string{}, []string{}
	return p
}

func TestThePanelIsRemembered(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	s := NewSettingsService(core)
	got, err := s.get()
	first := panelOf(api.Panel{File: true, Tags: true, Description: true, Navigator: true, Sequence: true, Location: true, Faces: true, Group: true})
	if err != nil || !reflect.DeepEqual(got.Panel, first) {
		t.Fatalf("the default: %+v, %v", got.Panel, err)
	}
	kept := api.Panel{
		View: true, Metadata: true, Source: true, Collections: true, Colours: true, Description: true,
		Why: true, Taggers: true, Note: true, Order: []string{"tags", "file"}, Hidden: []string{"view"},
		Extensions: []string{"dead-links/part", "lookup/source"},
	}
	if err := s.SavePanel(kept); err != nil {
		t.Fatal(err)
	}
	got.Panel = api.Panel{}
	if err := s.Set(got); err != nil {
		t.Fatal(err)
	}
	if got, _ = s.get(); !reflect.DeepEqual(got.Panel, kept) {
		t.Errorf("saved, and left alone by Set: %+v", got.Panel)
	}
}

// The extensions' parts open are kept once each, well formed, bounded.
func TestThePanelKeepsExtensionsPartsNormalised(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	s := NewSettingsService(core)
	many := []string{"a/b", "a/b", "", "nothing", "/place", "ext/", strings.Repeat("x", 300) + "/p", "c/d"}
	for i := range maxPartKeys + 10 {
		many = append(many, fmt.Sprintf("e%d/p", i))
	}
	if err := s.SavePanel(api.Panel{Extensions: many}); err != nil {
		t.Fatal(err)
	}
	got, err := s.get()
	if err != nil {
		t.Fatal(err)
	}
	keys := got.Panel.Extensions
	if len(keys) != maxPartKeys || keys[0] != "a/b" || keys[1] != "c/d" || keys[2] != "e0/p" {
		t.Errorf("kept %d keys, first %v", len(keys), keys[:3])
	}
}

// A record kept before board 102 has Source and Colours folded once, the
// rest of the owner's folds as they were; after that a fold is the owner's.
func TestThePanelFoldsSourceAndColoursOnce(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	s := NewSettingsService(core)
	if err := core.Lib.PutSetting(tctx, keyPanel, `{"file":true,"view":true,"tagsFolded":true}`); err != nil {
		t.Fatal(err)
	}
	got, err := s.get()
	if err != nil || !reflect.DeepEqual(got.Panel, panelOf(api.Panel{File: true, View: true, Description: true, Navigator: true, Sequence: true, Location: true, Faces: true, Group: true})) {
		t.Fatalf("after the step: %+v, %v", got.Panel, err)
	}
	if raw, _, _ := core.Lib.Setting(tctx, keyPanel); !strings.Contains(raw, `"version":2`) {
		t.Errorf("not marked done: %s", raw)
	}
	opened := got.Panel
	opened.Source = true
	if err := s.SavePanel(opened); err != nil {
		t.Fatal(err)
	}
	if got, _ = s.get(); !got.Panel.Source || got.Panel.Colours {
		t.Errorf("the owner's fold after the step: %+v", got.Panel)
	}
}

func TestTheSidebarOrderAndHiddenAreRemembered(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	s := NewSettingsService(core)
	got, err := s.get()
	if err != nil || got.SidebarOrder == nil || len(got.SidebarOrder) != 0 || got.SidebarHidden == nil || len(got.SidebarHidden) != 0 {
		t.Fatalf("the default: %v %v, %v", got.SidebarOrder, got.SidebarHidden, err)
	}
	if err := s.SaveSidebarOrder([]string{"library", "tags", "library"}); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveSidebarHidden([]string{"pc"}); err != nil {
		t.Fatal(err)
	}
	got, _ = s.get()
	got.SidebarOrder, got.SidebarHidden = nil, nil
	if err := s.Set(got); err != nil {
		t.Fatal(err)
	}
	got, _ = s.get()
	if !slices.Equal(got.SidebarOrder, []string{"library", "tags"}) || !slices.Equal(got.SidebarHidden, []string{"pc"}) {
		t.Errorf("saved once each, and left alone by Set: %v %v", got.SidebarOrder, got.SidebarHidden)
	}
	if err := s.SaveSidebarHidden(nil); err != nil {
		t.Fatal(err)
	}
	if got, _ = s.get(); got.SidebarHidden == nil || len(got.SidebarHidden) != 0 {
		t.Errorf("none hidden: %v", got.SidebarHidden)
	}
}

// The setting keeps its stored keys: a part open at first as folded, the
// navigator as hidden; a value stored before a part was kept reads as open.
func TestThePanelKeepsItsStoredKeys(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	s := NewSettingsService(core)
	if err := s.SavePanel(api.Panel{File: true, View: true, Source: true, Colours: true, Description: true, Sequence: true, Location: true, Faces: true, Group: true}); err != nil {
		t.Fatal(err)
	}
	raw, _, _ := core.Lib.Setting(tctx, keyPanel)
	want := `{"file":true,"view":true,"metadata":false,"sourceFolded":false,"tagsFolded":true,"collections":false,` +
		`"coloursFolded":false,"descriptionFolded":false,"navigatorOff":true,"why":false,"mergeHelp":false,"taggers":false,` +
		`"note":false,"version":2}`
	if raw != want {
		t.Errorf("stored %s, want %s", raw, want)
	}
	if err := core.Lib.PutSetting(tctx, keyPanel, `{"file":true,"tagsFolded":true,"version":2}`); err != nil {
		t.Fatal(err)
	}
	got, err := s.get()
	want2 := panelOf(api.Panel{File: true, Source: true, Colours: true, Description: true, Navigator: true, Sequence: true, Location: true, Faces: true, Group: true})
	if err != nil || !reflect.DeepEqual(got.Panel, want2) {
		t.Errorf("an older value: %+v, %v", got.Panel, err)
	}
}

// A file whose metadata gives a place says whether it is a photo, by the
// photo tagger's own test; a file without a place is not asked.
func TestAPlaceSaysWhetherTheFileIsAPhoto(t *testing.T) {
	t.Parallel()
	r, _, photo := photoRig(t)
	lib := &LibraryService{core: r.core}
	eiffel := map[string]string{
		"exif.GPSLatitude": "48/1 51/1 2990/100", "exif.GPSLatitudeRef": "N",
		"exif.GPSLongitude": "2/1 17/1 4020/100", "exif.GPSLongitudeRef": "E", "exif.GPSAltitude": "35/1",
	}
	put := func(file c.FileID, fields map[string]string) {
		t.Helper()
		payload, _ := json.Marshal(fields)
		must(t, r.lib.SetProbe(tctx, file, c.ProbeInfo{Width: 10, Height: 10, MD5: "x"}))
		must(t, r.lib.PutEvidence(tctx, []c.Evidence{{
			File: file, View: c.ViewRef{Kind: c.ViewImage}, Producer: c.ProducerMetadata, Kind: c.EvidenceMetadata, Payload: payload,
		}}))
	}
	put(r.files[0], eiffel)
	put(r.files[1], eiffel)
	put(r.files[2], map[string]string{"exif.Make": "Canon"})
	read := func(file c.FileID) api.Metadata {
		t.Helper()
		m, err := lib.FileMetadata(int64(file))
		must(t, err)
		return m
	}
	m := read(r.files[0])
	if p := m.Place; !m.Photo || !p.HasPosition || p.Lat < 48.85 || p.Lat > 48.86 || !p.HasAltitude || p.AltitudeM != 35 {
		t.Errorf("a photo with a place: %+v", m)
	}
	if m := read(r.files[1]); m.Photo || !m.Place.HasPosition {
		t.Errorf("a drawing with a place: %+v", m)
	}
	must(t, r.lib.SetState(tctx, 0, []c.FileID{r.files[1]}, photo, c.TagConfirmed))
	if m := read(r.files[1]); !m.Photo {
		t.Errorf("photo confirmed: %+v", m)
	}
	if m := read(r.files[2]); m.Photo || m.Place != (api.MetadataPlace{}) {
		t.Errorf("no place: %+v", m)
	}
}

// The part Faces is open at first and its boxes are off (board 147); a
// fold and Show on the picture are kept as the owner left them.
func TestThePanelKeepsTheFacesPart(t *testing.T) {
	t.Parallel()
	core := newBareCore(t)
	s := NewSettingsService(core)
	first, err := s.get()
	if err != nil || !first.Panel.Faces || first.Panel.FaceBoxes {
		t.Fatalf("at first: %+v, %v", first.Panel, err)
	}
	next := first.Panel
	next.Faces, next.FaceBoxes = false, true
	if err := s.SavePanel(next); err != nil {
		t.Fatal(err)
	}
	got, err := s.get()
	if err != nil || got.Panel.Faces || !got.Panel.FaceBoxes {
		t.Errorf("after a fold and Show on the picture: %+v, %v", got.Panel, err)
	}
}
