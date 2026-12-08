package windows

import (
	"encoding/binary"
	"slices"
	"testing"
	"unicode/utf16"
)

// names reads the paths of a DROPFILES block as the file manager does.
func names(t *testing.T, block []byte) []string {
	t.Helper()
	if binary.LittleEndian.Uint32(block) != dropFilesHeader || binary.LittleEndian.Uint32(block[16:]) != 1 {
		t.Fatalf("header %v: want the names at %d, in UTF-16", block[:dropFilesHeader], dropFilesHeader)
	}
	var out []string
	var name []uint16
	for i := dropFilesHeader; i+1 < len(block); i += 2 {
		u := binary.LittleEndian.Uint16(block[i:])
		if u != 0 {
			name = append(name, u)
			continue
		}
		if len(name) == 0 {
			return out
		}
		out = append(out, string(utf16.Decode(name)))
		name = nil
	}
	t.Fatal("the list has no end")
	return nil
}

func TestDropFilesListsEveryPath(t *testing.T) {
	paths := []string{`C:\pics\a.png`, `D:\Obrázky\žluťoučký kůň`, `C:\a folder`}
	if got := names(t, dropFiles(paths)); !slices.Equal(got, paths) {
		t.Fatalf("names %q, want %q", got, paths)
	}
}

func TestDropFilesEndsWithTwoZeros(t *testing.T) {
	block := dropFiles([]string{"x"})
	if len(block) != dropFilesHeader+2*3 {
		t.Fatalf("length %d, want the name, its zero and the list's", len(block))
	}
	if binary.LittleEndian.Uint32(block[len(block)-4:]) != 0 {
		t.Fatal("the block does not end with two zeros")
	}
}

func TestDropEffectSaysCutOrCopy(t *testing.T) {
	if !isMove(dropEffect(true)) {
		t.Fatal("a cut does not read as a move")
	}
	if isMove(dropEffect(false)) {
		t.Fatal("a copy reads as a move")
	}
	// Explorer's copy is copy and link, 5.
	if isMove([]byte{5, 0, 0, 0}) || !isMove([]byte{2, 0, 0, 0}) {
		t.Fatal("Explorer's effects read wrongly")
	}
	if isMove([]byte{2}) {
		t.Fatal("a short block reads as a move")
	}
}
