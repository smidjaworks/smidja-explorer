package standin

import "image"

// shrink box-samples a picture given one full-width NRGBA row at a time
// down to drawnSize, in any order of rows as long as the rows of one
// stand-in row come together (top down or bottom up), so the full-size
// picture is never held: memory is a row of sums and the stand-in.
type shrink struct {
	h      int
	col    []int32  // the stand-in column of each source column
	counts []uint64 // the source columns of each stand-in column
	sums   []uint64 // 4 per stand-in column
	at     int      // the stand-in row being summed; -1 before the first
	rows   uint64   // the source rows summed into it
	out    *image.NRGBA
}

// newShrink is the sampler of a w by h picture.
func newShrink(w, h int) *shrink {
	ow, oh := drawnSize(w, h)
	s := &shrink{
		h: h, col: make([]int32, w), counts: make([]uint64, ow), sums: make([]uint64, 4*ow), at: -1,
		out: image.NewNRGBA(image.Rect(0, 0, ow, oh)),
	}
	for x := range w {
		ox := x * ow / w
		s.col[x] = int32(ox)
		s.counts[ox]++
	}
	return s
}

// add sums source row y, its pixels NRGBA.
func (s *shrink) add(y int, row []byte) {
	oy := y * s.out.Rect.Dy() / s.h
	if oy != s.at {
		s.flush()
		s.at = oy
	}
	for x, ox := range s.col {
		p, sum := row[4*x:4*x+4], s.sums[4*ox:4*ox+4]
		sum[0] += uint64(p[0])
		sum[1] += uint64(p[1])
		sum[2] += uint64(p[2])
		sum[3] += uint64(p[3])
	}
	s.rows++
}

// flush writes the stand-in row summed so far, and clears the sums.
func (s *shrink) flush() {
	if s.rows == 0 {
		return
	}
	pix := s.out.Pix[s.at*s.out.Stride:]
	for ox, c := range s.counts {
		n := c * s.rows
		for i := range 4 {
			pix[4*ox+i] = uint8((s.sums[4*ox+i] + n/2) / n)
			s.sums[4*ox+i] = 0
		}
	}
	s.rows = 0
}

// picture is the stand-in, once every row was added.
func (s *shrink) picture() *image.NRGBA {
	s.flush()
	return s.out
}
