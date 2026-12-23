package exchange

import (
	"bytes"
	"os"
	"testing"
	"time"

	"reflib/internal/exchange/facts"
	"reflib/internal/testkit"

	c "reflib/internal/contracts"
)

// knightFacts are the facts the golden sidecar was written from.
var knightFacts = facts.File{
	ID: 7, Path: `D:\Refs\knight\knight_03.png`, Size: 1884210, MD5: "9b2f6c0de1a24f7c8b9a0d1e2f3a4c41", Width: 2480, Height: 3508,
	Created: time.UnixMilli(1796256000000), Modified: time.UnixMilli(1796169600000),
	Tags: []facts.Tag{
		{ID: 2, Name: "Shen He", Kind: "character", State: c.TagConfirmed, By: facts.ByAccepted, Series: []string{"Genshin Impact"}},
		{ID: 1, Name: "rim light", Kind: "general", State: c.TagConfirmed, By: facts.ByHand},
		{ID: 3, Name: "dog", Kind: "general", State: c.TagRejected},
	},
	Description: &facts.Description{Text: "A knight lit from behind at dusk.", By: facts.ByOwner},
	Note:        "Fold direction for the back panel.",
	Sources:     []c.Source{{Site: "pixiv", PostURL: "https://www.pixiv.net/artworks/123", Author: "painter"}},
	Origin:      &c.Origin{Zone: 3, HostURL: "https://i.pximg.net/img-original/123_p2.png", ReferrerURL: "https://www.pixiv.net/artworks/123"},
	Sequence: &facts.Place{
		UID: "5f0c2a7e-1b3d-4c5e-8f9a-0b1c2d3e4f50", Name: "knight", State: "confirmed", Step: 3, Steps: 5, Role: "shading",
		Names: []string{"knight_01.png", "knight_02.png", "knight_03.png", "knight_04.png", "knight_05.png"},
	},
}

// The sidecar is a view of the facts: the golden file's bytes, confirmed
// tags only, in the order of their names (ADR 0066).
func TestTheSidecarIsAViewOfTheFacts(t *testing.T) {
	testkit.Windows(t)
	head := Head{Format: FormatSidecar, Version: SidecarVersion, App: "0.4.0", WrittenAt: writtenAt}
	got, err := MarshalMeta(SidecarOf(head, knightFacts))
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(goldenFile("reflib-sidecar-v1"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("the sidecar of the facts:\n%s", got)
	}
}

// The export's line is a view of the same facts: tags by ID with the
// owner's answer, rejected ones too.
func TestTheExportLineIsAViewOfTheFacts(t *testing.T) {
	line := FileLineOf(knightFacts)
	if len(line.Tags) != 3 || line.Tags[2] != (TagMark{Tag: 3, State: string(c.TagRejected)}) {
		t.Errorf("tags: %+v", line.Tags)
	}
	if line.Note != knightFacts.Note || line.MD5 != knightFacts.MD5 || line.Created != 1796256000000 || line.Origin.Zone != 3 ||
		len(line.Sources) != 1 || line.Sources[0].Author != "painter" {
		t.Errorf("the line: %+v", line)
	}
}
