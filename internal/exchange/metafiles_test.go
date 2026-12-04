package exchange

import (
	"bytes"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"reflib/internal/shape"
)

// The golden files hold the metadata files byte for byte, one per format
// and version (testdata/<format>-v<version>.json). A test that fails here
// means a format changed: a new optional field keeps the version (run
// with -update); a field renamed, removed or meaning otherwise raises it,
// with a new golden and a line in ADR 0061 §5.3.
var update = flag.Bool("update", false, "write the golden files of the metadata files")

const writtenAt = 1796342400000

var sidecarSample = Sidecar{
	Head: Head{Format: FormatSidecar, Version: SidecarVersion, App: "0.4.0", WrittenAt: writtenAt},
	File: FileRef{
		Name: "knight_03.png", Size: 1884210, MD5: "9b2f6c0de1a24f7c8b9a0d1e2f3a4c41", Width: 2480, Height: 3508,
		Created: 1796256000000, Modified: 1796169600000,
	},
	Tags: []shape.FileTag{
		{Name: "rim light", Kind: "general", By: "hand"},
		{Name: "Shen He", Kind: "character", By: "accepted", Series: []string{"Genshin Impact"}},
	},
	Description: &Description{Text: "A knight lit from behind at dusk.", By: ByOwner},
	Note:        "Fold direction for the back panel.",
	Sources:     []Source{{Site: "pixiv", PostURL: "https://www.pixiv.net/artworks/123", Author: "painter"}},
	Origin:      &Origin{Zone: 3, HostURL: "https://i.pximg.net/img-original/123_p2.png", ReferrerURL: "https://www.pixiv.net/artworks/123"},
	Sequence: &SequencePlace{
		UID: "5f0c2a7e-1b3d-4c5e-8f9a-0b1c2d3e4f50", Name: "knight", State: "confirmed", Step: 3, Steps: 5, Role: "shading",
		Previous: "knight_02.png", Next: "knight_04.png",
	},
}

var sequenceSample = SequenceFile{
	Head: Head{Format: FormatSequence, Version: SequenceVersion, App: "0.4.0", WrittenAt: writtenAt},
	UID:  "5f0c2a7e-1b3d-4c5e-8f9a-0b1c2d3e4f50", Name: "knight", State: "confirmed",
	Steps: []SequenceStep{
		{FileRef: FileRef{Name: "knight_01.png", Size: 912003, MD5: "1a7c00000000000000000000000000aa", Width: 2480, Height: 3508, Created: 1796256000000, Modified: 1796169600000}, Role: "sketch"},
		{FileRef: FileRef{Name: "knight_02.png", Size: 1201554, MD5: "77e000000000000000000000000000bb", Width: 2480, Height: 3508, Created: 1796256000000, Modified: 1796169600000}, Role: "lines"},
		{FileRef: FileRef{Name: "knight_wip.png", Size: 1884210, MD5: "9b2f6c0de1a24f7c8b9a0d1e2f3a4c41", Width: 2480, Height: 3508, Created: 1796256000000, Modified: 1796169600000}},
	},
}

func golden(name string) string { return filepath.Join("testdata", name+".json") }

func TestTheMetadataFilesMatchTheirGoldens(t *testing.T) {
	for name, v := range map[string]any{"reflib-sidecar-v1": sidecarSample, "reflib-sequence-v1": sequenceSample} {
		got, err := MarshalMeta(v)
		if err != nil {
			t.Fatal(err)
		}
		if *update {
			if err := os.WriteFile(golden(name), got, 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(golden(name))
		if err != nil {
			t.Fatalf("%s: %v (run with -update to write it)", name, err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s changed:\n%s\nwant:\n%s", name, got, want)
		}
	}
}

func TestTheMetadataFilesReadBack(t *testing.T) {
	side, err := os.ReadFile(golden("reflib-sidecar-v1"))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := ReadSidecar(side); err != nil || !reflect.DeepEqual(got, sidecarSample) {
		t.Errorf("the sidecar read back: %+v, %v", got, err)
	}
	seq, err := os.ReadFile(golden("reflib-sequence-v1"))
	if err != nil {
		t.Fatal(err)
	}
	if got, err := ReadSequence(seq); err != nil || !reflect.DeepEqual(got, sequenceSample) {
		t.Errorf("the sequence's file read back: %+v, %v", got, err)
	}
}

func TestAMetadataFileOfANewerVersionIsRefusedByName(t *testing.T) {
	_, err := ReadSidecar([]byte(`{"format":"reflib-sidecar","version":2,"file":{"name":"a.png"}}`))
	var newer *NewerError
	if !errors.As(err, &newer) || newer.Format != FormatSidecar || newer.Version != 2 || newer.Supported != 1 {
		t.Errorf("version 2: %v", err)
	}
}

func TestAMetadataFileIgnoresFieldsItDoesNotKnow(t *testing.T) {
	got, err := ReadSidecar([]byte("\uFEFF" + `{"format":"reflib-sidecar","version":1,"file":{"name":"a.png","colour":"red"},"later":[1]}`))
	if err != nil || got.File.Name != "a.png" {
		t.Errorf("a field added later: %+v, %v", got, err)
	}
}

func TestOtherFilesAreNotMetadataFiles(t *testing.T) {
	for _, text := range []string{"", "hello", `{"format":"reflib-sequence","version":1}`, `{"format":"reflib-sidecar","version":0}`, `[1]`} {
		if _, err := ReadSidecar([]byte(text)); !errors.Is(err, ErrNotMetaFile) {
			t.Errorf("%q: %v", text, err)
		}
	}
	if _, err := ReadSequence([]byte(`{"format":"reflib-sidecar","version":1}`)); !errors.Is(err, ErrNotMetaFile) {
		t.Errorf("a sidecar read as a sequence's file: %v", err)
	}
}
