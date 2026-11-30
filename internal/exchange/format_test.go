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
		NotAlike: []Anchor{{Root: 1, Path: "Clothing/Coats/medoid.jpg", MD5: "4c1d"}},
	}
	tag := Tag{Type: TypeTag, ID: 12, Kind: "general", Name: "coat", Aliases: []string{"coats"}}
	rule := RoleRule{Type: TypeRoleRule, Role: "tagger:image:photo", Mode: "always", Root: 1, Path: "Cosplay"}
	for _, v := range []any{h, tag, rule, file} {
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
	if err != nil || line.File == nil || !reflect.DeepEqual(*line.File, file) {
		t.Fatalf("file %+v, %v", line.File, err)
	}
	if _, err := r.Next(); !errors.Is(err, io.EOF) {
		t.Errorf("after the last line: %v", err)
	}
}

func TestANewerVersionIsRefused(t *testing.T) {
	_, _, err := NewReader(strings.NewReader(`{"format":"reflib-export","version":2}` + "\n"))
	var newer *NewerError
	if !errors.As(err, &newer) || newer.Version != 2 {
		t.Errorf("format 2: %v", err)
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
