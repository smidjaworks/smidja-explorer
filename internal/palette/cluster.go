package palette

import (
	"cmp"
	"image"
	"slices"
)

// The clustering: the sampled pixels cut into boxes at the median of
// their widest side (median cut), the boxes' means refined by a few rounds
// of k-means, and clusters nearer than mergeNear joined. No randomness:
// the same pixels always give the same clusters.

// samples is about how many pixels are read of an image: a thumbnail's
// worth, whatever its size.
const samples = 64 * 64

// rounds is how many rounds of k-means refine the boxes' means at most.
const rounds = 8

// mergeNear is how near, in OKLab, two clusters are joined: a plain image
// is one colour, not five nearly the same.
const mergeNear = 0.03

// opaque is the least alpha, of 0xffff, a pixel counts with.
const opaque = 0x8000

// pixels reads about samples pixels of the image on an even grid, in
// OKLab, leaving out the transparent ones.
func pixels(img image.Image) []lab {
	r := img.Bounds()
	step := 1
	for (r.Dx()/step)*(r.Dy()/step) > samples {
		step++
	}
	out := make([]lab, 0, samples)
	for y := r.Min.Y + step/2; y < r.Max.Y; y += step {
		for x := r.Min.X + step/2; x < r.Max.X; x += step {
			if p, ok := pixelAt(img, x, y); ok {
				out = append(out, p)
			}
		}
	}
	return out
}

// pixelAt is one pixel in OKLab; ok is false when it is transparent.
func pixelAt(img image.Image, x, y int) (lab, bool) {
	r, g, b, a := img.At(x, y).RGBA()
	if a < opaque {
		return lab{}, false
	}
	// RGBA is premultiplied: the colour itself, as 8 bits.
	byteOf := func(v uint32) uint8 { return uint8(min(v*0xffff/a, 0xffff) >> 8) }
	return fromLinear(linear[byteOf(r)], linear[byteOf(g)], linear[byteOf(b)]), true
}

// cluster is a group of pixels: their mean and how many they are.
type cluster struct {
	mean lab
	n    int
}

// clusters groups the pixels into at most k clusters, the largest first.
func clusters(px []lab, k int) []cluster {
	if len(px) == 0 {
		return nil
	}
	cs := refine(px, medianCut(px, k))
	cs = merged(cs)
	slices.SortStableFunc(cs, func(x, y cluster) int {
		return cmp.Or(cmp.Compare(y.n, x.n), cmp.Compare(x.mean.l, y.mean.l),
			cmp.Compare(x.mean.a, y.mean.a), cmp.Compare(x.mean.b, y.mean.b))
	})
	return cs
}

// axis reads one side of a colour: 0 L, 1 a, 2 b.
func axis(p lab, i int) float64 {
	switch i {
	case 0:
		return p.l
	case 1:
		return p.a
	}
	return p.b
}

// widest is a box's widest side and how wide it is.
func widest(box []lab) (side int, width float64) {
	for i := range 3 {
		lo, hi := axis(box[0], i), axis(box[0], i)
		for _, p := range box[1:] {
			lo, hi = min(lo, axis(p, i)), max(hi, axis(p, i))
		}
		if hi-lo > width {
			side, width = i, hi-lo
		}
	}
	return side, width
}

// medianCut cuts the pixels into at most k boxes, each time the box whose
// widest side is widest at its median, and gives their means. A box of
// one colour is never cut.
func medianCut(px []lab, k int) []lab {
	boxes := [][]lab{slices.Clone(px)}
	for len(boxes) < k {
		at, side, width := -1, 0, 0.0
		for i, box := range boxes {
			if s, w := widest(box); w > width {
				at, side, width = i, s, w
			}
		}
		if at < 0 {
			break
		}
		box := boxes[at]
		slices.SortStableFunc(box, func(x, y lab) int { return cmp.Compare(axis(x, side), axis(y, side)) })
		half := len(box) / 2
		boxes[at] = box[:half]
		boxes = append(boxes, box[half:])
	}
	means := make([]lab, len(boxes))
	for i, box := range boxes {
		means[i] = meanOf(box)
	}
	return means
}

func meanOf(px []lab) lab {
	var s lab
	for _, p := range px {
		s.l, s.a, s.b = s.l+p.l, s.a+p.a, s.b+p.b
	}
	n := float64(len(px))
	return lab{s.l / n, s.a / n, s.b / n}
}

func dist2(x, y lab) float64 {
	dl, da, db := x.l-y.l, x.a-y.a, x.b-y.b
	return dl*dl + da*da + db*db
}

// nearest is the index of the mean nearest p, the first of a tie.
func nearest(p lab, means []lab) int {
	best, bestD := 0, dist2(p, means[0])
	for i, m := range means[1:] {
		if d := dist2(p, m); d < bestD {
			best, bestD = i+1, d
		}
	}
	return best
}

// refine moves the means to the pixels nearest each, for a few rounds or
// until none moves; a mean no pixel is nearest goes.
func refine(px []lab, means []lab) []cluster {
	var cs []cluster
	for range rounds {
		sums := make([]lab, len(means))
		ns := make([]int, len(means))
		for _, p := range px {
			i := nearest(p, means)
			sums[i].l, sums[i].a, sums[i].b = sums[i].l+p.l, sums[i].a+p.a, sums[i].b+p.b
			ns[i]++
		}
		cs = cs[:0]
		for i, s := range sums {
			if ns[i] > 0 {
				n := float64(ns[i])
				cs = append(cs, cluster{mean: lab{s.l / n, s.a / n, s.b / n}, n: ns[i]})
			}
		}
		next := make([]lab, len(cs))
		for i, cl := range cs {
			next[i] = cl.mean
		}
		if slices.Equal(next, means) {
			break
		}
		means = next
	}
	return cs
}

// merged joins the two nearest clusters while they are nearer than
// mergeNear.
func merged(cs []cluster) []cluster {
	for {
		x, y, best := -1, -1, mergeNear*mergeNear
		for i := range cs {
			for j := i + 1; j < len(cs); j++ {
				if d := dist2(cs[i].mean, cs[j].mean); d < best {
					x, y, best = i, j, d
				}
			}
		}
		if x < 0 {
			return cs
		}
		cs[x] = join(cs[x], cs[y])
		cs = slices.Delete(cs, y, y+1)
	}
}

// join is two clusters as one, its mean weighted by their sizes.
func join(x, y cluster) cluster {
	n := float64(x.n + y.n)
	wx, wy := float64(x.n)/n, float64(y.n)/n
	return cluster{
		mean: lab{x.mean.l*wx + y.mean.l*wy, x.mean.a*wx + y.mean.a*wy, x.mean.b*wx + y.mean.b*wy},
		n:    x.n + y.n,
	}
}
