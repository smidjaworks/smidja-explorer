package windows

import (
	"encoding/binary"
	"unicode/utf16"
)

// Files on the clipboard as Explorer puts them there: a DROPFILES block
// (CF_HDROP), the paths in UTF-16, each ended by a zero and the list by
// another, and the effect the paste should have ("Preferred DropEffect"),
// a move for files cut. Plain Go on every system, so its tests run
// anywhere; the clipboard's calls are in clipfiles_windows.go.

// dropFilesHeader is the size of DROPFILES: where the names start, a
// point, and two flags, the second saying the names are UTF-16.
const dropFilesHeader = 20

// The effects a paste may have, as "Preferred DropEffect" names them.
const (
	effectCopy = 1
	effectMove = 2
)

// dropFiles is a DROPFILES block of paths in UTF-16.
func dropFiles(paths []string) []byte {
	var names []uint16
	for _, p := range paths {
		names = append(names, utf16.Encode([]rune(p))...)
		names = append(names, 0)
	}
	names = append(names, 0)
	block := make([]byte, dropFilesHeader+2*len(names))
	binary.LittleEndian.PutUint32(block[0:], dropFilesHeader)
	binary.LittleEndian.PutUint32(block[16:], 1)
	for i, u := range names {
		binary.LittleEndian.PutUint16(block[dropFilesHeader+2*i:], u)
	}
	return block
}

// dropEffect is the four bytes of "Preferred DropEffect": a move when cut.
func dropEffect(cut bool) []byte {
	effect := uint32(effectCopy)
	if cut {
		effect = effectMove
	}
	return binary.LittleEndian.AppendUint32(nil, effect)
}

// isMove reads "Preferred DropEffect": whether the files were cut. A
// block too short says nothing, a copy.
func isMove(block []byte) bool {
	if len(block) < 4 {
		return false
	}
	return binary.LittleEndian.Uint32(block)&effectMove != 0
}
