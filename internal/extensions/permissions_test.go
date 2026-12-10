package extensions

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// TestTheTableIsTheSchemasPermissions holds the table to the schema's
// permission names, each once.
func TestTheTableIsTheSchemasPermissions(t *testing.T) {
	var schema struct {
		Defs map[string]struct {
			Enum []string `json:"enum"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(schemaJSON, &schema); err != nil {
		t.Fatal(err)
	}
	want := slices.Sorted(slices.Values(schema.Defs["permission"].Enum))
	var got []string
	for _, p := range Permissions() {
		got = append(got, p.Name)
	}
	if slices.Sort(got); !slices.Equal(got, want) {
		t.Errorf("the table has\n %v\nthe schema\n %v", got, want)
	}
}

// TestTheTableSendsEveryFieldOnce holds the table's Sends to the given
// file's JSON names: each field sent by one permission.
func TestTheTableSendsEveryFieldOnce(t *testing.T) {
	sent := map[string]string{}
	for _, p := range Permissions() {
		for _, f := range p.Sends {
			if by, twice := sent[f]; twice {
				t.Errorf("%s is sent by %s and %s", f, by, p.Name)
			}
			sent[f] = p.Name
		}
	}
	var fields []string
	ty := reflect.TypeFor[GivenFile]()
	for i := range ty.NumField() {
		name, _, _ := strings.Cut(ty.Field(i).Tag.Get("json"), ",")
		fields = append(fields, name)
	}
	if got := slices.Sorted(maps.Keys(sent)); !slices.Equal(got, slices.Sorted(slices.Values(fields))) {
		t.Errorf("the table sends\n %v\nthe given file has\n %v", got, fields)
	}
}

// full is a given file with every field set.
func full() GivenFile {
	pic := &Picture{MIME: "image/jpeg", Width: 1, Height: 1, Data: []byte{1}}
	return GivenFile{
		Ref: 1, Path: "a/b.jpg", Name: "b.jpg", Folder: "A", Kind: "image", Size: 3,
		Added: time.Unix(1, 0).UTC(), Modified: time.Unix(2, 0).UTC(), Width: 4, Height: 5, Tags: []string{"t"}, Held: true,
		MD5: "00", Origin: &Origin{Host: "h"}, Sources: json.RawMessage(`{}`), Sidecars: []Sidecar{{Name: "s"}},
		Metadata: []MetadataPart{{Part: "exif"}}, Location: &Location{Lat: 1}, Description: &Description{Text: "d"},
		Note: "n", Thumbnail: pic, Preview: pic, FullPath: `C:\a\b.jpg`, FileURL: "file:///C:/a/b.jpg",
	}
}

// keys are the JSON names f has.
func keys(t *testing.T, f GivenFile) []string {
	t.Helper()
	b, err := json.Marshal(f)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return slices.Sorted(maps.Keys(m))
}

// TestGiveSendsWhatEachPermissionGrants grants all but one permission at a
// time and expects exactly its fields gone.
func TestGiveSendsWhatEachPermissionGrants(t *testing.T) {
	var all Grant
	for _, p := range Permissions() {
		all = append(all, p.Name)
	}
	everything := keys(t, Give(full(), all))
	if want := keys(t, full()); !slices.Equal(everything, want) {
		t.Fatalf("all granted gives %v, want %v", everything, want)
	}
	for _, p := range Permissions() {
		if len(p.Sends) == 0 || p.Name == PermFacts {
			continue
		}
		g := slices.DeleteFunc(slices.Clone(all), func(n string) bool { return n == p.Name })
		got := keys(t, Give(full(), g))
		want := slices.DeleteFunc(slices.Clone(everything), func(k string) bool { return slices.Contains(p.Sends, k) })
		if !slices.Equal(got, want) {
			t.Errorf("without %s: %v, want %v", p.Name, got, want)
		}
	}
	if got := keys(t, Give(full(), nil)); !slices.Equal(got, []string{"held", "kind", "ref", "size"}) {
		t.Errorf("nothing granted gives %v", got)
	}
}

func TestTheGrantFollowsTheDefaults(t *testing.T) {
	asked := []string{"file.facts", "file.md5", "file.path", "file.bytes", "files.create", "ui.command", "no.such"}
	if got := DefaultGrant(asked); !slices.Equal(got, Grant{"file.facts", "file.md5", "ui.command"}) {
		t.Errorf("default grant %v", got)
	}
	got := NewGrant(asked, []string{"file.path", "files.create", "library.read", "no.such"})
	if !slices.Equal(got, Grant{"file.facts", "file.path"}) {
		t.Errorf("grant %v: the always given and the ticked asked, nothing later or unknown", got)
	}
	if !Allowed(got, "file.path") || Allowed(got, "file.md5") {
		t.Errorf("allowed is not the grant")
	}
}

func TestAsksMoreIsWhatTheOtherDoesNotAsk(t *testing.T) {
	if got := AsksMore([]string{"a", "b", "c"}, []string{"b"}); !slices.Equal(got, []string{"a", "c"}) {
		t.Errorf("asks more %v", got)
	}
	if got := AsksMore([]string{"a"}, []string{"a", "b"}); got != nil {
		t.Errorf("asks more %v", got)
	}
}
