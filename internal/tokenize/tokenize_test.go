package tokenize

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The text length of SigLIP 2's text model; the goldens are made with it.
const sigLIP2Length = 64

// The SHA-256 of the pinned tokenizer.model (testdata/README.md).
const modelSHA256 = "61a7b147390c64585d6c3543dd6fc636906c9af3865a5548f27f31aee1d4c8e2"

// golden is one line of testdata/siglip2-gemma.jsonl.
type golden struct {
	Text    string  `json:"text"`
	IDs     []int32 `json:"ids"`
	Control bool    `json:"control"`
}

// modelPath is the committed copy of SigLIP 2's tokenizer.model, or the one
// in $REFLIB_TEST_MODELS/siglip2 when that is set.
func modelPath() string {
	if dir := os.Getenv("REFLIB_TEST_MODELS"); dir != "" {
		return filepath.Join(dir, "siglip2", "tokenizer.model")
	}
	return filepath.Join("testdata", "tokenizer.model")
}

func open(t *testing.T, length int) *Tokenizer {
	t.Helper()
	tok, err := Open(modelPath(), length)
	if err != nil {
		t.Fatal(err)
	}
	return tok
}

func readGoldens(t *testing.T) []golden {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", "siglip2-gemma.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var lines []golden
	scan := bufio.NewScanner(f)
	scan.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scan.Scan() {
		var g golden
		if err := json.Unmarshal(scan.Bytes(), &g); err != nil {
			t.Fatalf("line %d: %v", len(lines)+1, err)
		}
		lines = append(lines, g)
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	return lines
}

func TestModelIsThePinnedFile(t *testing.T) {
	data, err := os.ReadFile(modelPath())
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != modelSHA256 {
		t.Fatalf("tokenizer.model SHA-256 %s, want %s", got, modelSHA256)
	}
}

// Every golden line gives the reference processor's IDs, except the control
// strings, which are spelled out (TestControlStringsAreSpelledOut).
func TestGoldens(t *testing.T) {
	tok := open(t, sigLIP2Length)
	lines := readGoldens(t)
	if len(lines) != 301 {
		t.Fatalf("%d golden lines, want 301", len(lines))
	}
	for i, g := range lines {
		if g.Control {
			continue
		}
		if got := tok.Encode(g.Text); !slices.Equal(got, g.IDs) {
			t.Errorf("line %d %q:\n got  %v\n want %v", i+1, g.Text, got, g.IDs)
		}
	}
}

// `<pad>`, `<eos>`, `<bos>` and `<unk>` typed as text are characters: no
// control ID before the one EOS, and not the reference processor's IDs.
func TestControlStringsAreSpelledOut(t *testing.T) {
	tok := open(t, sigLIP2Length)
	seen := 0
	for _, g := range readGoldens(t) {
		if !g.Control {
			continue
		}
		seen++
		got := tok.Encode(g.Text)
		if slices.Equal(got, g.IDs) {
			t.Errorf("%q gives the control token's IDs %v", g.Text, got)
		}
		end := slices.Index(got, tok.eos)
		if end < 2 {
			t.Errorf("%q: EOS at %d, want it after the spelled-out pieces: %v", g.Text, end, got)
			continue
		}
		for _, id := range got[:end] {
			if id <= 3 {
				t.Errorf("%q: control ID %d before EOS: %v", g.Text, id, got)
			}
		}
	}
	if seen != 4 {
		t.Fatalf("%d control lines, want 4", seen)
	}
}

func TestCutKeepsEOSLast(t *testing.T) {
	text := strings.Repeat("a photo of a cat ", 40)
	for _, length := range []int{1, 2, 5, sigLIP2Length} {
		got := open(t, length).Encode(text)
		if len(got) != length || got[length-1] != 1 {
			t.Errorf("length %d: %v, want %d IDs ending in EOS", length, got, length)
		}
	}
}

func TestPadsWithPad(t *testing.T) {
	tok := open(t, 8)
	if tok.Length() != 8 {
		t.Fatalf("Length %d, want 8", tok.Length())
	}
	want := []int32{235250, 2686, 576, 476, 4401, 1, 0, 0}
	if got := tok.Encode("a photo of a cat"); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestFitsWhenThePiecesAndEOSAreRead(t *testing.T) {
	// "a photo of a cat" is five pieces, then EOS.
	if !open(t, 6).Fits("a photo of a cat") || open(t, 5).Fits("a photo of a cat") {
		t.Error("five pieces fit in six IDs, not in five")
	}
	if open(t, sigLIP2Length).Fits(strings.Repeat("a photo of a cat ", 40)) {
		t.Error("a long text fits")
	}
}

func TestOpenRefuses(t *testing.T) {
	if _, err := Open(modelPath(), 0); err == nil {
		t.Error("length 0 opened")
	}
	if _, err := Open(filepath.Join(t.TempDir(), "missing.model"), sigLIP2Length); err == nil {
		t.Error("a missing file opened")
	}
	bad := filepath.Join(t.TempDir(), "bad.model")
	if err := os.WriteFile(bad, []byte("not a protobuf"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(bad, sigLIP2Length); err == nil {
		t.Error("a file that is not a model opened")
	}
}
