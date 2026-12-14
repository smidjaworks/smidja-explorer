package exchange

import (
	"bytes"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestLinesComeBackAsWritten(t *testing.T) {
	var buf bytes.Buffer
	w := NewWriter(&buf)
	h := Header{Format: Format, Version: Version, App: "0.3.0", ExportedAt: 1, Roots: []Root{{ID: 1, Path: `D:\Refs`, Library: true, Files: 1}}}
	file := File{
		Type: TypeFile, Root: 1, Path: "Clothing/Coats/coat_folds.jpg", Size: 1884210, MD5: "9b2f", Note: "Fold",
		Tags: []TagMark{{Tag: 12, State: "confirmed"}, {Tag: 77, State: "rejected"}}, Collections: [][2]int{{1, 0}}, Batch: 214,
		NotAlike:    []Anchor{{Root: 1, Path: "Clothing/Coats/medoid.jpg", MD5: "4c1d"}},
		Description: &Description{Text: "A coat on a stand.", By: "owner", At: 7},
		NotSequence: []Anchor{{Root: 1, Path: "Clothing/Coats/other.jpg", MD5: "77aa"}},
	}
	pin := Pin{Type: TypePin, Kind: "dir", Root: 1, Path: "Clothing", Label: "Coats", Icon: "star", Tint: "warm"}
	tag := Tag{Type: TypeTag, ID: 12, Kind: "general", Name: "coat", Aliases: []string{"coats"}, Picture: &TagPicture{
		From: PictureLibrary, Root: 1, Path: "Clothing/Coats/coat_folds.jpg", MD5: "9b2f", Box: Box{X: 0.25, Y: 0.1, W: 0.5, H: 0.4},
		Turn: 1, Cut: []byte("RIFF\x00WEBP"), SetAt: 5,
	}}
	rule := RoleRule{Type: TypeRoleRule, Role: "tagger:image:photo", Mode: "always", Root: 1, Path: "Cosplay"}
	seq := Sequence{Type: TypeSequence, UID: "5f0c", Name: "knight", State: "confirmed", Steps: []SequenceLineStep{
		{Root: 1, Path: "Armor/knight_01.png", MD5: "1a7c", Role: "sketch"}, {Root: 1, Path: "Armor/knight_02.png", MD5: "9b2f"},
	}}
	for _, v := range []any{h, tag, rule, seq, pin, file} {
		if err := w.Write(v); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `"tags":[[12,"confirmed"],[77,"rejected"]]`) {
		t.Errorf("a file's tags are not pairs: %s", buf.String())
	}
	got, r, err := NewReader(&buf)
	if err != nil || !reflect.DeepEqual(got, h) {
		t.Fatalf("header %+v, %v", got, err)
	}
	line, err := r.Next()
	if err != nil || line.Tag == nil || !reflect.DeepEqual(*line.Tag, tag) {
		t.Fatalf("tag %+v, %v", line, err)
	}
	line, err = r.Next()
	if err != nil || line.RoleRule == nil || !reflect.DeepEqual(*line.RoleRule, rule) {
		t.Fatalf("role rule %+v, %v", line, err)
	}
	line, err = r.Next()
	if err != nil || line.Sequence == nil || !reflect.DeepEqual(*line.Sequence, seq) {
		t.Fatalf("sequence %+v, %v", line.Sequence, err)
	}
	line, err = r.Next()
	if err != nil || line.Pin == nil || !reflect.DeepEqual(*line.Pin, pin) {
		t.Fatalf("pin %+v, %v", line.Pin, err)
	}
	line, err = r.Next()
	if err != nil || line.File == nil || !reflect.DeepEqual(*line.File, file) {
		t.Fatalf("file %+v, %v", line.File, err)
	}
	if _, err := r.Next(); !errors.Is(err, io.EOF) {
		t.Errorf("after the last line: %v", err)
	}
}

func TestANewerVersionIsRefused(t *testing.T) {
	_, _, err := NewReader(strings.NewReader(`{"format":"reflib-export","version":3}` + "\n"))
	var newer *NewerError
	if !errors.As(err, &newer) || newer.Version != 3 {
		t.Errorf("format 3: %v", err)
	}
}

func TestOtherFilesAreNotExports(t *testing.T) {
	for _, text := range []string{"", "hello\n", `{"format":"other","version":1}`, `[1,2]`} {
		if _, _, err := NewReader(strings.NewReader(text)); !errors.Is(err, ErrNotExport) {
			t.Errorf("%q: %v", text, err)
		}
	}
}

func TestUnknownLinesAndFieldsArePassedOver(t *testing.T) {
	text := "\uFEFF" + `{"format":"reflib-export","version":1,"later":true}` + "\n\n" +
		`{"type":"sticker","x":1}` + "\n" + `{"type":"ignored","key":"wip","ignored":true,"why":"later"}`
	_, r, err := NewReader(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	line, err := r.Next()
	if err != nil || line.Unknown != "sticker" {
		t.Errorf("unknown line %+v, %v", line, err)
	}
	line, err = r.Next()
	if err != nil || line.Ignored == nil || line.Ignored.Key != "wip" {
		t.Errorf("ignored %+v, %v", line, err)
	}
}

// A character's series is written as a list; version 1's one number under
// "series", and "parent", are read as a list of one.
func TestSeriesAreAListAndTheOldSingleIsRead(t *testing.T) {
	var buf bytes.Buffer
	w := NewWriter(&buf)
	if err := w.Write(Tag{Type: TypeTag, ID: 3, Kind: "character", Name: "Saber", Aliases: []string{}, Series: SeriesList{1, 2}}); err != nil {
		t.Fatal(err)
	}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `"series":[1,2]`) || strings.Contains(buf.String(), "parent") {
		t.Errorf("written: %s", buf.String())
	}
	for line, want := range map[string][]int{
		buf.String():                         {1, 2},
		`{"type":"tag","id":3,"series":7}`:   {7},
		`{"type":"tag","id":3,"parent":7}`:   {7},
		`{"type":"tag","id":3,"series":0}`:   nil,
		`{"type":"tag","id":3,"series":[7]}`: {7},
	} {
		_, r, err := NewReader(strings.NewReader(`{"format":"reflib-export","version":1}` + "\n" + line))
		if err != nil {
			t.Fatal(err)
		}
		got, err := r.Next()
		if err != nil || got.Tag == nil || !reflect.DeepEqual(got.Tag.AllSeries(), want) {
			t.Errorf("%s: %+v, %v; want %v", line, got.Tag, err, want)
		}
	}
}

// TestNoFaceIsInTheExport holds the export to what ADR 0065 and 0081 let
// out: a tag's switch, and no face's box, answer or vector. The one box
// allowed is the part cut for a tag's picture (ADR 0078).
func TestNoFaceIsInTheExport(t *testing.T) {
	seen := map[reflect.Type]bool{}
	var walk func(typ reflect.Type, path string)
	walk = func(typ reflect.Type, path string) {
		for typ.Kind() == reflect.Pointer || typ.Kind() == reflect.Slice || typ.Kind() == reflect.Map {
			typ = typ.Elem()
		}
		if typ.Kind() != reflect.Struct || seen[typ] {
			return
		}
		seen[typ] = true
		for i := range typ.NumField() {
			f := typ.Field(i)
			name := strings.ToLower(f.Name)
			picture := strings.HasSuffix(path, ".Picture") && name == "box"
			if name != "byface" && !picture && (strings.Contains(name, "face") || strings.Contains(name, "box") || strings.Contains(name, "vector")) {
				t.Errorf("%s.%s would carry a face out", path, f.Name)
			}
			walk(f.Type, path+"."+f.Name)
		}
	}
	walk(reflect.TypeFor[Line](), "Line")
	walk(reflect.TypeFor[Header](), "Header")
}
