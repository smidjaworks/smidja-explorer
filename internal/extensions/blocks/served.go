package blocks

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
)

// An image's bytes never travel to the UI inside its view (ADR 0019): the
// app keeps the checked view with them, hands the UI a copy whose images
// name an address of the app's instead (Served), and answers that address
// from the view it keeps (Picture). An image is named by the sum of its
// data, so a patch that leaves a picture as it was leaves its address.

// sumLen is how much of the digest names an image, in bytes.
const sumLen = 16

// sumOf names an image's data.
func sumOf(data string) string {
	h := sha256.Sum256([]byte(data))
	return hex.EncodeToString(h[:sumLen])
}

// Sum names the image by its data: the same bytes, the same name.
func (b *Image) Sum() string {
	if b.sum != "" {
		return b.sum
	}
	return sumOf(b.Data)
}

// Served is v as the UI takes it: every image without its data, its Src the
// address src gives for its sum. The view kept is not changed; one without
// images is given back as it is.
func Served(v View, src func(sum string) string) View {
	v.Blocks = servedBlocks(v.Blocks, src)
	return v
}

// ServedBlock is one block as the UI takes it, as Served gives a view's.
func ServedBlock(b Block, src func(sum string) string) Block {
	if img, ok := b.(*Image); ok {
		out := *img
		out.Data, out.Src = "", src(img.Sum())
		return &out
	}
	from := innerOf(b)
	if inner := servedBlocks(from, src); !sameBlocks(inner, from) {
		return withInner(b, inner)
	}
	return b
}

// servedBlocks is bs with each block as the UI takes it: bs itself when it
// holds no image.
func servedBlocks(bs []Block, src func(sum string) string) []Block {
	var out []Block
	for i, b := range bs {
		s := ServedBlock(b, src)
		if s == b && out == nil {
			continue
		}
		if out == nil {
			out = append(make([]Block, 0, len(bs)), bs[:i]...)
		}
		out = append(out, s)
	}
	if out == nil {
		return bs
	}
	return out
}

// sameBlocks reports that served is the list it was made from.
func sameBlocks(served, from []Block) bool {
	return len(served) == 0 || len(from) > 0 && &served[0] == &from[0]
}

// Picture is the image of v named sum: its type, as sniffed by the check,
// and its bytes; false when the view holds none.
func Picture(v View, sum string) (mime string, data []byte, ok bool) {
	img := imageOf(v.Blocks, sum)
	if img == nil {
		return "", nil, false
	}
	data, err := base64.StdEncoding.DecodeString(img.Data)
	if err != nil {
		return "", nil, false
	}
	return img.Mime, data, true
}

// imageOf finds the image named sum.
func imageOf(bs []Block, sum string) *Image {
	for b := range Walk(bs) {
		if img, ok := b.(*Image); ok && img.Sum() == sum {
			return img
		}
	}
	return nil
}
