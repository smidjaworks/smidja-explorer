package vectors

import (
	"encoding/binary"
	"fmt"

	c "reflib/internal/contracts"
)

// The stored form of a neighbour list (ADR 0047 §7): for each neighbour its
// file ID as an int64 and the similarity as a half, little endian, 10 bytes.
const neighbourBytes = 8 + BytesPerDim

// EncodeNeighbours returns the stored form of a neighbour list.
func EncodeNeighbours(list []c.Neighbour) []byte {
	out := make([]byte, len(list)*neighbourBytes)
	for i, n := range list {
		at := out[i*neighbourBytes:]
		binary.LittleEndian.PutUint64(at, uint64(n.File))
		binary.LittleEndian.PutUint16(at[8:], ToHalf(n.Similarity))
	}
	return out
}

// DecodeNeighbours returns the list a stored form holds.
func DecodeNeighbours(stored []byte) ([]c.Neighbour, error) {
	if len(stored)%neighbourBytes != 0 {
		return nil, fmt.Errorf("a stored neighbour list of %d bytes is not a whole number of entries", len(stored))
	}
	out := make([]c.Neighbour, len(stored)/neighbourBytes)
	for i := range out {
		at := stored[i*neighbourBytes:]
		out[i] = c.Neighbour{
			File:       c.FileID(binary.LittleEndian.Uint64(at)),
			Similarity: FromHalf(binary.LittleEndian.Uint16(at[8:])),
		}
	}
	return out, nil
}

// RoundedNeighbours returns the lists as they come back from a store: each
// similarity rounded to half precision, in slices of their own.
func RoundedNeighbours(n c.Neighbours) c.Neighbours {
	list := make([]c.Neighbour, len(n.List))
	for i, x := range n.List {
		list[i] = c.Neighbour{File: x.File, Similarity: FromHalf(ToHalf(x.Similarity))}
	}
	return c.Neighbours{File: n.File, Cell: n.Cell, List: list}
}
