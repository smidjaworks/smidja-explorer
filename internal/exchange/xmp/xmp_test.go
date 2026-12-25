package xmp

import (
	"bytes"
	"encoding/xml"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"reflib/internal/exchange/facts"
	"reflib/internal/testkit/golden"

	c "reflib/internal/contracts"
)

// The golden files hold the sidecar byte for byte: new.xmp written from
// nothing, merged.xmp written into theirs.xmp, digiKam's. Run with
// -update to write them again after a change that is meant (golden.Compare).

// knight is step 3 of 5 of a sequence, with tags, a description, a note
// and a post.
var knight = facts.File{
	ID: 7, Path: `D:\Refs\knight\knight_03.png`, Size: 1884210,
	Tags: []facts.Tag{
		{ID: 1, Name: "rim light", Kind: "general", State: c.TagConfirmed, By: facts.ByHand},
		{ID: 2, Name: "Shen He", Kind: "character", State: c.TagConfirmed, By: facts.ByAccepted, Series: []string{"Genshin Impact"}},
		{ID: 3, Name: "dog", Kind: "general", State: c.TagRejected},
	},
	Description: &facts.Description{Text: "A knight lit from behind at dusk.", By: facts.ByOwner},
	Note:        "Fold direction for the back panel.",
	Sources:     []c.Source{{Site: "pixiv", PostURL: "https://www.pixiv.net/artworks/123", PostedAt: time.UnixMilli(1)}},
	Sequence: &facts.Place{
		UID: "5f0c2c1e-0000-4000-8000-000000000001", Name: "knight", State: "confirmed", Step: 3, Steps: 5, Role: "shading",
		Names: []string{"knight_01.png", "knight_02.png", "knight_03.png", "knight_04.png", "knight_05.png"},
	},
}

func theirs(t *testing.T) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "theirs.xmp"))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestANewSidecarHoldsThePicturesFacts(t *testing.T) {
	got := New(Of(knight))
	golden.Compare(t, filepath.Join("testdata", "new.xmp"), got)
	read := readBack(t, got)
	if !slices.Equal(read[nsDC+"subject"], []string{"rim light", "Shen He"}) {
		t.Errorf("dc:subject: %q", read[nsDC+"subject"])
	}
	if !slices.Equal(read[nsLR+"hierarchicalSubject"], []string{"General|rim light", "Character|Shen He"}) {
		t.Errorf("lr:hierarchicalSubject: %q", read[nsLR+"hierarchicalSubject"])
	}
	if !slices.Equal(read[nsDC+"relation"], []string{"knight_01.png", "knight_02.png", "knight_04.png", "knight_05.png"}) {
		t.Errorf("dc:relation: %q", read[nsDC+"relation"])
	}
	for key, want := range map[string]string{
		nsDC + "description": "A knight lit from behind at dusk.", nsDC + "source": "https://www.pixiv.net/artworks/123",
		NS + "step": "3", NS + "steps": "5", NS + "role": "shading", NS + "sequenceName": "knight", NS + "note": knight.Note,
	} {
		if got := read[key]; len(got) != 1 || got[0] != want {
			t.Errorf("%s: %q, want %q", key, got, want)
		}
	}
}

func TestTheirsIsMergedNeverReplaced(t *testing.T) {
	got, err := Merge(theirs(t), Of(knight))
	if err != nil {
		t.Fatal(err)
	}
	golden.Compare(t, filepath.Join("testdata", "merged.xmp"), got)
	for _, kept := range []string{
		`xmp:Rating="4"`, `xmp:CreatorTool="digiKam-8.4.0"`, "<!-- written by digiKam -->", "<rdf:li>People/portrait</rdf:li>",
		`x:xmptk="XMP Core 4.4.0-Exiv2"`, "Their caption &amp; more",
	} {
		if !bytes.Contains(got, []byte(kept)) {
			t.Errorf("theirs lost %s", kept)
		}
	}
	read := readBack(t, got)
	if want := []string{"portrait", "rim light", "Shen He"}; !slices.Equal(read[nsDC+"subject"], want) {
		t.Errorf("dc:subject: %q, want %q", read[nsDC+"subject"], want)
	}
	if want := []string{"Their caption & more"}; !slices.Equal(read[nsDC+"description"], want) {
		t.Errorf("their description was written over: %q", read[nsDC+"description"])
	}
	if want := []string{"Shen He"}; !slices.Equal(read[NS+addedSubject], want) {
		t.Errorf("what the app added: %q, want %q (rim light was theirs)", read[NS+addedSubject], want)
	}
}

func TestWritingAgainGivesTheSameBytes(t *testing.T) {
	for _, start := range [][]byte{New(Of(knight)), theirs(t)} {
		once, err := Merge(start, Of(knight))
		if err != nil {
			t.Fatal(err)
		}
		twice, err := Merge(once, Of(knight))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(once, twice) {
			t.Errorf("written again:\n%s\nfirst:\n%s", twice, once)
		}
	}
}

func TestWritingAgainTakesBackOnlyWhatTheAppAdded(t *testing.T) {
	merged, err := Merge(theirs(t), Of(knight))
	if err != nil {
		t.Fatal(err)
	}
	less := knight
	less.Tags, less.Sequence, less.Description, less.Note, less.Sources = nil, nil, nil, "", nil
	got, err := Merge(merged, Of(less))
	if err != nil {
		t.Fatal(err)
	}
	read := readBack(t, got)
	if want := []string{"portrait", "rim light"}; !slices.Equal(read[nsDC+"subject"], want) {
		t.Errorf("dc:subject: %q, want theirs %q", read[nsDC+"subject"], want)
	}
	if read[nsDC+"relation"] != nil || read[nsDC+"source"] != nil || read[NS+"step"] != nil {
		t.Errorf("the app's values stayed: %v", read)
	}
	if want := []string{"Their caption & more"}; !slices.Equal(read[nsDC+"description"], want) {
		t.Errorf("their description: %q", read[nsDC+"description"])
	}
	if !bytes.Contains(got, []byte(`xmp:Rating="4"`)) {
		t.Error("theirs lost its rating")
	}
}

// noted is a text the app made as its list notes it, with its sum.
var noted = regexp.MustCompile(`(dc:(?:description|source)) [0-9a-f]{32}`)

// unsummed is a sidecar as an earlier version wrote it, the texts it made
// noted by name alone.
func unsummed(data []byte) []byte { return noted.ReplaceAll(data, []byte("$1")) }

// A description or a source the app wrote and another program changed since
// is theirs: writing the file again leaves it, with a description in the
// app or without one, also in a file of an earlier version, which noted only
// the property's name.
func TestATextOfTheAppsChangedSinceIsTheirs(t *testing.T) {
	written := New(Of(knight))
	for name, start := range map[string][]byte{"now": written, "an earlier version": unsummed(written)} {
		edited := bytes.Replace(start, []byte("A knight lit from behind at dusk."), []byte("Edited in digiKam."), 1)
		edited = bytes.Replace(edited, []byte("<dc:source>https://www.pixiv.net/artworks/123"), []byte("<dc:source>https://example.com/mine"), 1)
		without := knight
		without.Description, without.Sources = nil, nil
		for _, f := range []facts.File{knight, without} {
			got, err := Merge(edited, Of(f))
			if err != nil {
				t.Fatal(err)
			}
			read := readBack(t, got)
			if want := []string{"Edited in digiKam."}; !slices.Equal(read[nsDC+"description"], want) {
				t.Errorf("%s: dc:description %q, want theirs %q", name, read[nsDC+"description"], want)
			}
			if want := []string{"https://example.com/mine"}; !slices.Equal(read[nsDC+"source"], want) {
				t.Errorf("%s: dc:source %q, want theirs %q", name, read[nsDC+"source"], want)
			}
			if read[NS+"descriptionBy"] != nil {
				t.Errorf("%s: their description is said to be the app's: %q", name, read[NS+"descriptionBy"])
			}
		}
	}
}

// The app's own text, unchanged since, follows the library, also where
// another program wrote the property as an attribute or changed the rest of
// the file.
func TestATextOfTheAppsNotChangedFollowsTheLibrary(t *testing.T) {
	written := New(Of(knight))
	asAttribute := bytes.Replace(written, []byte("   <dc:source>https://www.pixiv.net/artworks/123</dc:source>\n"), nil, 1)
	asAttribute = bytes.Replace(asAttribute, []byte(`rdf:about=""`), []byte(`rdf:about="" dc:source="https://www.pixiv.net/artworks/123"`), 1)
	now := knight
	now.Description = &facts.Description{Text: "A knight at dawn.", By: facts.ByOwner}
	now.Sources = nil
	for name, start := range map[string][]byte{"as written": written, "an attribute": asAttribute} {
		got, err := Merge(start, Of(now))
		if err != nil {
			t.Fatal(err)
		}
		read := readBack(t, got)
		if want := []string{"A knight at dawn."}; !slices.Equal(read[nsDC+"description"], want) || read[nsDC+"source"] != nil {
			t.Errorf("%s: dc:description %q, dc:source %q", name, read[nsDC+"description"], read[nsDC+"source"])
		}
	}
}

// A file of the app's own of an earlier version, unchanged since, still
// follows the library, and one it wrote with a character XML does not allow
// is written again readable.
func TestAnOwnFileOfAnEarlierVersionIsWrittenAgain(t *testing.T) {
	old := unsummed(New(Of(knight)))
	old = bytes.Replace(old, []byte("Fold direction"), []byte("Fold\vdirection"), 1)
	now := knight
	now.Description = &facts.Description{Text: "A knight at dawn.", By: facts.ByOwner}
	got, err := MergeOwn(old, Of(now))
	if err != nil {
		t.Fatal(err)
	}
	if want := New(Of(now)); !bytes.Equal(got, want) {
		t.Errorf("written again:\n%s\nwant\n%s", got, want)
	}
}

// A character XML does not allow, as a note pasted from an office program
// may hold, is a space in the file, which every reader then takes.
func TestACharacterXMLDoesNotAllowIsASpace(t *testing.T) {
	f := knight
	f.Note, f.Description = "Fold\vhere\x00", &facts.Description{Text: "A\fknight.", By: facts.ByOwner}
	once := New(Of(f))
	read := readBack(t, once)
	if want := []string{"Fold here"}; !slices.Equal(read[NS+"note"], want) {
		t.Errorf("the note: %q, want %q", read[NS+"note"], want)
	}
	if want := []string{"A knight."}; !slices.Equal(read[nsDC+"description"], want) {
		t.Errorf("the description: %q, want %q", read[nsDC+"description"], want)
	}
	if twice, err := Merge(once, Of(f)); err != nil || !bytes.Equal(once, twice) {
		t.Errorf("written again: %v\n%s", err, twice)
	}
}

func TestWhatIsNotXMPIsRefused(t *testing.T) {
	for _, data := range []string{"", "not xml", "<a><b></a>", "<x:xmpmeta xmlns:x=\"adobe:ns:meta/\"/>", strings.Repeat(" ", maxPacket+1)} {
		if _, err := Merge([]byte(data), Of(knight)); !errors.Is(err, ErrNotXMP) {
			t.Errorf("%.20q: %v, want ErrNotXMP", data, err)
		}
	}
}

func TestATakenPrefixIsNotReused(t *testing.T) {
	data := `<x:xmpmeta xmlns:x="adobe:ns:meta/"><rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">` +
		`<rdf:Description rdf:about="" xmlns:dc="http://example.com/other/"/></rdf:RDF></x:xmpmeta>`
	got, err := Merge([]byte(data), Of(knight))
	if err != nil {
		t.Fatal(err)
	}
	if read := readBack(t, got); !slices.Equal(read[nsDC+"subject"], []string{"rim light", "Shen He"}) {
		t.Errorf("dc:subject under another prefix: %q\n%s", read[nsDC+"subject"], got)
	}
}

// readBack reads the properties of the packet's descriptions by their
// full names, resolving the namespaces as any reader does: each list's
// items, a simple property's value.
func readBack(t *testing.T, data []byte) map[string][]string {
	t.Helper()
	d := xml.NewDecoder(bytes.NewReader(data))
	out := map[string][]string{}
	var path []xml.Name
	for {
		tok, err := d.Token()
		if err != nil {
			break
		}
		switch e := tok.(type) {
		case xml.StartElement:
			path = append(path, e.Name)
			if len(path) == 3 && e.Name.Local == "Description" {
				for _, a := range e.Attr {
					if a.Name.Space != "xmlns" && a.Name.Space != "" && a.Name.Space != nsRDF {
						out[a.Name.Space+a.Name.Local] = append(out[a.Name.Space+a.Name.Local], a.Value)
					}
				}
			}
		case xml.EndElement:
			path = path[:len(path)-1]
		case xml.CharData:
			if text := strings.TrimSpace(string(e)); text != "" && len(path) >= 4 {
				prop := path[3]
				out[prop.Space+prop.Local] = append(out[prop.Space+prop.Local], text)
			}
		}
	}
	return out
}

// FuzzMerge: whatever the bytes, Merge never panics, and what it gives
// reads again and merges to the same bytes.
func FuzzMerge(f *testing.F) {
	f.Add(New(Of(knight)))
	f.Add([]byte(`<rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#"><rdf:Description/></rdf:RDF>`))
	f.Fuzz(func(t *testing.T, data []byte) {
		out, err := Merge(data, Of(knight))
		if err != nil {
			return
		}
		again, err := Merge(out, Of(knight))
		if err != nil {
			t.Fatalf("the merged bytes do not read: %v\n%s", err, out)
		}
		if !bytes.Equal(out, again) {
			t.Fatalf("merged again differs:\n%s\n%s", out, again)
		}
	})
}

// FuzzPacket: whatever the texts of a picture, its sidecar reads again and
// merges to the same bytes.
func FuzzPacket(f *testing.F) {
	f.Add("rim light", "A knight.", "https://example.com/1", "a note")
	f.Add("a\vb", "\x00", " \f", "]]>&<\r\n\ufffe\xff")
	f.Fuzz(func(t *testing.T, tag, description, source, note string) {
		p := Packet{Subjects: []string{tag}, Description: description, Source: source, Own: []Field{{"note", note}}}
		out := New(p)
		again, err := Merge(out, p)
		if err != nil {
			t.Fatalf("the sidecar does not read: %v\n%s", err, out)
		}
		if !bytes.Equal(out, again) {
			t.Fatalf("merged again differs:\n%s\n%s", out, again)
		}
	})
}
