package standin

import (
	"bufio"
	"context"
	"errors"
	"io"
)

// A bitmap's RLE8 and RLE4 pixels (bmp.go): pairs of bytes, a run of one
// index or a command (end of row, end of picture, a jump, a span of
// indices as they are), rows bottom up. Pixels a jump passes over, and
// rows after the picture ends early, are the palette's first colour. A
// stream cut short ends the picture there.

// rleRows is an RLE picture being read.
type rleRows struct {
	f    *bmpFile
	sh   *shrink
	r    *bufio.Reader
	four bool   // RLE4: two indices a byte
	idx  []byte // the row's indices
	dst  []byte // the row in NRGBA
	x, y int    // y counts the rows stored, from the bottom
}

// rle reads the pixels of an RLE bitmap into sh.
func (f *bmpFile) rle(ctx context.Context, sh *shrink) error {
	n := f.s.size - f.data
	if f.size > 0 && f.size < n {
		n = f.size
	}
	sec, ok := f.s.section(f.data, n)
	if !ok {
		return f.s.broken()
	}
	d := &rleRows{
		f: f, sh: sh, r: bufio.NewReaderSize(sec, 1<<16), four: f.comp == bmpRLE4,
		idx: make([]byte, f.w), dst: make([]byte, 4*f.w),
	}
	return d.decode(ctx)
}

// decode reads commands until the picture or the stream ends.
func (d *rleRows) decode(ctx context.Context) error {
	for d.y < d.f.h {
		if err := ctx.Err(); err != nil {
			return err
		}
		done, err := d.step()
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			break
		}
		if err != nil {
			return d.f.s.readError(err)
		}
		if done {
			break
		}
	}
	for d.y < d.f.h {
		d.endRow()
	}
	return nil
}

// step reads one pair and does it; done at the end of the picture.
func (d *rleRows) step() (done bool, err error) {
	var p [2]byte
	if _, err := io.ReadFull(d.r, p[:]); err != nil {
		return false, err
	}
	switch {
	case p[0] > 0:
		d.repeat(int(p[0]), p[1])
	case p[1] == 0:
		d.endRow()
	case p[1] == 1:
		return true, nil
	case p[1] == 2:
		return false, d.jump()
	default:
		return false, d.literal(int(p[1]))
	}
	return false, nil
}

// repeat is a run of n pixels of index v; RLE4 alternates its two.
func (d *rleRows) repeat(n int, v byte) {
	for i := range n {
		if d.four {
			d.set(v >> (4 * (1 - i%2)) & 0x0F)
		} else {
			d.set(v)
		}
	}
}

// literal is a span of n indices as they are, padded to 2 bytes.
func (d *rleRows) literal(n int) error {
	size := n
	if d.four {
		size = (n + 1) / 2
	}
	b := make([]byte, size+size%2)
	if _, err := io.ReadFull(d.r, b); err != nil {
		return err
	}
	for i := range n {
		if d.four {
			d.set(b[i/2] >> (4 * (1 - i%2)) & 0x0F)
		} else {
			d.set(b[i])
		}
	}
	return nil
}

// jump moves right and up; the rows it leaves are ended.
func (d *rleRows) jump() error {
	var p [2]byte
	if _, err := io.ReadFull(d.r, p[:]); err != nil {
		return err
	}
	x := d.x + int(p[0])
	for range int(p[1]) {
		d.endRow()
	}
	d.x = x
	return nil
}

func (d *rleRows) set(v byte) {
	if d.x < len(d.idx) {
		d.idx[d.x] = v
	}
	d.x++
}

// endRow adds the row to the picture and starts the next, blank.
func (d *rleRows) endRow() {
	if d.y >= d.f.h {
		return
	}
	for x, v := range d.idx {
		c := [4]byte{0, 0, 0, 255}
		if int(v) < len(d.f.palette) {
			c = d.f.palette[v]
		}
		copy(d.dst[4*x:], c[:])
		d.idx[x] = 0
	}
	d.sh.add(d.f.row(d.y), d.dst)
	d.x = 0
	d.y++
}
